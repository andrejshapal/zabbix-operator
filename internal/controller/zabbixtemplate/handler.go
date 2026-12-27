/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package zabbixtemplate

import (
	"context"
	"fmt"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixexport"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixmacro"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixsync"
)

// templateHandler imports templates with configuration.import and identifies them by ID, falling
// back to the UUID and the technical name.
type templateHandler struct {
	api API
	// reader reads the referenced resources and macro Secrets.
	reader            client.Reader
	instance          *zabbixv1.ZabbixInstance
	operatorNamespace string
	// checksumKey keys the checksum of the imported document, which contains secret macro values.
	checksumKey string
}

// Ensure imports the template when it is missing, its document changed or its export changed
// since the last import. Zabbix does not export secret macro values, so their changes are
// detected by the checksum of the imported document.
func (h *templateHandler) Ensure(
	ctx context.Context,
	obj *zabbixv1.ZabbixTemplate,
	target zabbixv1.ZabbixTemplateTargetStatus,
) (zabbixv1.ZabbixTemplateTargetStatus, error) {
	refs, err := h.references(ctx, obj)
	if err != nil {
		return target, err
	}
	templateUUID := TemplateUUID(obj)
	resolve := func(macro *zabbixv1.ZabbixMacro) (string, error) {
		desired, err := zabbixmacro.Resolve(ctx, h.reader, h.operatorNamespace, h.checksumKey, macro)
		if err != nil {
			return "", err
		}
		return desired.Value, nil
	}
	source, err := BuildExport(&obj.Spec, templateUUID, refs, resolve)
	if err != nil {
		return target, err
	}
	documentChecksum := zabbixmacro.Checksum(h.checksumKey, string(source))

	template, err := h.find(ctx, obj, target.TemplateID, templateUUID)
	if err != nil {
		return target, fmt.Errorf("get template: %w", err)
	}
	period := obj.Spec.FullDriftCheckPeriod
	unchanged := documentChecksum == target.DocumentChecksum && target.ExportChecksum != ""
	sameIdentity := template != nil && target.TemplateID != "" && template.TemplateID == target.TemplateID &&
		template.Host == obj.Spec.Template && template.UUID == templateUUID
	if unchanged && sameIdentity && zabbixexport.CanSkipExport(ctx, period, target.ZabbixTargetStatus, obj.Generation) {
		return target, nil
	}
	drifted, err := zabbixexport.Drifted(template != nil, documentChecksum, target.DocumentChecksum, target.ExportChecksum,
		func() (string, error) { return h.exportChecksum(ctx, template.TemplateID) })
	if err != nil {
		return target, fmt.Errorf("export template %q: %w", obj.Spec.Template, err)
	}
	if unchanged && target.TemplateID != "" && (drifted || !sameIdentity) {
		zabbixsync.RecordDrift(ctx)
	}
	if !drifted {
		target.TemplateID = template.TemplateID
		zabbixexport.MarkChecked(period, &target.ZabbixTargetStatus)
		return target, nil
	}
	if err := h.api.Import(ctx, source); err != nil {
		return target, fmt.Errorf("import template %q: %w", obj.Spec.Template, err)
	}
	if template, err = h.find(ctx, obj, "", templateUUID); err != nil {
		return target, fmt.Errorf("verify imported template %q: %w", obj.Spec.Template, err)
	}
	if template == nil {
		return target, fmt.Errorf("imported template %q could not be confirmed", obj.Spec.Template)
	}
	action := "Updated"
	if target.TemplateID == "" {
		action = "Imported"
	}
	log.FromContext(ctx).Info(action+" Zabbix template", "template", obj.Spec.Template, "templateID", template.TemplateID)
	target.TemplateID = template.TemplateID
	exportChecksum, err := h.exportChecksum(ctx, template.TemplateID)
	if err != nil {
		return target, fmt.Errorf("export imported template %q: %w", obj.Spec.Template, err)
	}
	target.DocumentChecksum = documentChecksum
	target.ExportChecksum = exportChecksum
	zabbixexport.MarkChecked(period, &target.ZabbixTargetStatus)
	return target, nil
}

// exportChecksum returns the checksum of the current export of the template.
func (h *templateHandler) exportChecksum(ctx context.Context, templateID string) (string, error) {
	export, err := h.api.Export(ctx, templateID)
	if err != nil {
		return "", err
	}
	return zabbixexport.Checksum(export, nil)
}

// Delete deletes the template and confirms that it is gone.
func (h *templateHandler) Delete(
	ctx context.Context, obj *zabbixv1.ZabbixTemplate, target zabbixv1.ZabbixTemplateTargetStatus,
) error {
	template, err := h.find(ctx, obj, target.TemplateID, TemplateUUID(obj))
	if err != nil {
		return fmt.Errorf("get template before delete: %w", err)
	}
	if template == nil {
		return nil
	}
	if err := h.api.Delete(ctx, template.TemplateID); err != nil {
		return fmt.Errorf("delete template %q: %w", template.TemplateID, err)
	}
	log.FromContext(ctx).Info("Deleted Zabbix template", "template", template.Host, "templateID", template.TemplateID)
	remaining, err := h.api.Get(ctx, template.TemplateID)
	if err != nil {
		return fmt.Errorf("confirm deletion of template %q: %w", template.TemplateID, err)
	}
	if remaining != nil {
		return fmt.Errorf("template %q still exists after delete", template.TemplateID)
	}
	return nil
}

// find looks the template up by its last known ID, its UUID and its technical name, in the order
// in which configuration.import matches templates.
func (h *templateHandler) find(
	ctx context.Context, obj *zabbixv1.ZabbixTemplate, templateID, templateUUID string,
) (*Template, error) {
	if templateID != "" {
		if template, err := h.api.Get(ctx, templateID); err != nil || template != nil {
			return template, err
		}
	}
	if template, err := h.api.GetByUUID(ctx, templateUUID); err != nil || template != nil {
		return template, err
	}
	return h.api.GetByHost(ctx, obj.Spec.Template)
}

// references resolves the names of the Zabbix objects of all resources referenced by the template.
func (h *templateHandler) references(ctx context.Context, obj *zabbixv1.ZabbixTemplate) (*zabbixexport.References, error) {
	refs := zabbixexport.NewReferences()
	for _, ref := range obj.Spec.TemplateGroupRefs {
		if err := h.resolveGroup(ctx, &zabbixv1.ZabbixTemplateGroup{}, "ZabbixTemplateGroup", ref.Name, refs.TemplateGroups); err != nil {
			return nil, err
		}
	}
	for _, name := range TemplateRefNames(&obj.Spec) {
		if name == obj.Name {
			return nil, zabbixsync.NewDependencyError("ZabbixTemplate %q cannot reference itself", name)
		}
		if err := h.resolveTemplate(ctx, name, refs.Templates); err != nil {
			return nil, err
		}
	}
	for _, name := range HostGroupRefNames(&obj.Spec) {
		if err := h.resolveGroup(ctx, &zabbixv1.ZabbixHostGroup{}, "ZabbixHostGroup", name, refs.HostGroups); err != nil {
			return nil, err
		}
	}
	return refs, nil
}

type group interface {
	client.Object
	GetGroupSpec() *zabbixv1.ZabbixGroupSpec
	GetSyncStatus() *zabbixv1.ZabbixSyncStatus
	GetTargets() *[]zabbixv1.ZabbixGroupTargetStatus
}

// resolveGroup records the Zabbix name of a group that is ready in the instance of the handler.
func (h *templateHandler) resolveGroup(ctx context.Context, obj group, kind, name string, names map[string]string) error {
	if _, ok := names[name]; ok {
		return nil
	}
	if err := h.get(ctx, obj, kind, name); err != nil {
		return err
	}
	for _, target := range *obj.GetTargets() {
		if h.ready(obj, target.ZabbixTargetStatus) && target.GroupID != "" {
			names[name] = obj.GetGroupSpec().Name
			return nil
		}
	}
	return h.notReady(kind, name)
}

// resolveTemplate records the technical name of a template that is ready in the instance of the handler.
func (h *templateHandler) resolveTemplate(ctx context.Context, name string, names map[string]string) error {
	if _, ok := names[name]; ok {
		return nil
	}
	const kind = "ZabbixTemplate"
	template := &zabbixv1.ZabbixTemplate{}
	if err := h.get(ctx, template, kind, name); err != nil {
		return err
	}
	for _, target := range template.Status.Targets {
		if h.ready(template, target.ZabbixTargetStatus) && target.TemplateID != "" {
			names[name] = template.Spec.Template
			return nil
		}
	}
	return h.notReady(kind, name)
}

func (h *templateHandler) get(ctx context.Context, obj client.Object, kind, name string) error {
	if err := h.reader.Get(ctx, client.ObjectKey{Name: name}, obj); err != nil {
		if apierrors.IsNotFound(err) {
			return zabbixsync.NewDependencyError("%s %q does not exist", kind, name)
		}
		return fmt.Errorf("get %s %q: %w", kind, name, err)
	}
	if !obj.GetDeletionTimestamp().IsZero() {
		return zabbixsync.NewDependencyError("%s %q is being deleted", kind, name)
	}
	return nil
}

// ready reports whether a referenced resource has synchronized its current spec to the instance
// of the handler, so that the name in its spec is the name in Zabbix.
func (h *templateHandler) ready(obj client.Object, target zabbixv1.ZabbixTargetStatus) bool {
	return target.ReadyFor(h.instance, obj.GetGeneration())
}

func (h *templateHandler) notReady(kind, name string) error {
	return zabbixsync.NewDependencyError("%s %q is not ready in ZabbixInstance %s/%s",
		kind, name, h.instance.Namespace, h.instance.Name)
}

// TemplateRefNames returns the names of the ZabbixTemplates referenced by the template, its host
// prototypes and its discovery rule overrides.
func TemplateRefNames(spec *zabbixv1.ZabbixTemplateSpec) []string {
	names := zabbixexport.AppendTemplateRefNames(nil, spec.TemplateRefs)
	return zabbixexport.Unique(append(names, zabbixexport.DiscoveryRuleTemplateRefNames(spec.DiscoveryRules)...))
}

// HostGroupRefNames returns the names of the ZabbixHostGroups referenced by host prototypes.
func HostGroupRefNames(spec *zabbixv1.ZabbixTemplateSpec) []string {
	return zabbixexport.Unique(zabbixexport.DiscoveryRuleHostGroupRefNames(spec.DiscoveryRules))
}

// MacroSecretNames returns the names of the Secrets that macro values are read from.
func MacroSecretNames(spec *zabbixv1.ZabbixTemplateSpec) []string {
	var names []string
	for i := range spec.Macros {
		names = zabbixexport.AppendMacroSecretName(names, &spec.Macros[i].ZabbixMacro)
	}
	return zabbixexport.Unique(append(names, zabbixexport.DiscoveryRuleMacroSecretNames(spec.DiscoveryRules)...))
}
