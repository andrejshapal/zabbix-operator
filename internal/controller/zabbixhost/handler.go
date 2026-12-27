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

package zabbixhost

import (
	"cmp"
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixexport"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixmacro"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixsync"
)

// Zabbix values of host encryption properties.
const (
	encryptionNone    = 1
	encryptionPSK     = 2
	encryptionCert    = 4
	fieldHostID       = "hostid"
	fieldTLSConnect   = "tls_connect"
	fieldTLSAccept    = "tls_accept"
	fieldTLSIssuer    = "tls_issuer"
	fieldTLSSubject   = "tls_subject"
	fieldPSKIdentity  = "tls_psk_identity"
	fieldPSK          = "tls_psk"
	maxPSKIdentityLen = 128
)

var pskPattern = regexp.MustCompile(`^[0-9a-fA-F]{32,512}$`)

var encryptionValues = map[zabbixv1.ZabbixProxyEncryption]int{
	zabbixv1.ZabbixProxyNoEncryption: encryptionNone,
	zabbixv1.ZabbixProxyPSK:          encryptionPSK,
	zabbixv1.ZabbixProxyCertificate:  encryptionCert,
}

// hostHandler imports hosts with configuration.import and identifies them by ID, falling back to
// the technical name, by which configuration.import matches hosts.
type hostHandler struct {
	api API
	// reader reads the referenced resources and Secrets.
	reader            client.Reader
	instance          *zabbixv1.ZabbixInstance
	operatorNamespace string
	// checksumKey keys the checksums of the imported document and the PSK, which contain secrets.
	checksumKey string
}

// pskValue is a PSK identity and PSK read from Secrets.
type pskValue struct {
	identity, key, checksum string
}

// Ensure imports the host when it is missing, its document changed or its export changed since
// the last import, and then updates its encryption, which is not part of exports. Zabbix does
// not export secret macro values, so their changes are detected by the checksum of the imported
// document.
func (h *hostHandler) Ensure(
	ctx context.Context,
	obj *zabbixv1.ZabbixHost,
	target zabbixv1.ZabbixHostTargetStatus,
) (zabbixv1.ZabbixHostTargetStatus, error) {
	refs, err := h.references(ctx, obj)
	if err != nil {
		return target, err
	}
	spec := obj.Spec.DeepCopy()
	if ref := spec.IPMIPasswordFrom; ref != nil {
		if spec.IPMIPassword, err = h.secretValue(ctx, ref.SecretKeyRef); err != nil {
			return target, err
		}
	}
	psk, err := h.psk(ctx, spec)
	if err != nil {
		return target, err
	}
	resolve := func(macro *zabbixv1.ZabbixMacro) (string, error) {
		desired, err := zabbixmacro.Resolve(ctx, h.reader, h.operatorNamespace, h.checksumKey, macro)
		if err != nil {
			return "", err
		}
		return desired.Value, nil
	}
	source, err := BuildExport(spec, refs, resolve)
	if err != nil {
		return target, err
	}
	filter, err := ExportFilter(spec)
	if err != nil {
		return target, err
	}
	documentChecksum := zabbixmacro.Checksum(h.checksumKey, string(source))

	host, err := h.find(ctx, spec.Host, target.HostID)
	if err != nil {
		return target, fmt.Errorf("get host: %w", err)
	}
	return h.syncHost(ctx, obj, target, host, psk, source, documentChecksum, filter)
}

func (h *hostHandler) syncHost(
	ctx context.Context, obj *zabbixv1.ZabbixHost, target zabbixv1.ZabbixHostTargetStatus,
	host *Host, psk *pskValue, source []byte, documentChecksum string, filter func(map[string]any),
) (zabbixv1.ZabbixHostTargetStatus, error) {
	spec := &obj.Spec
	logger := log.FromContext(ctx)
	unchanged := documentChecksum == target.DocumentChecksum && target.ExportChecksum != ""
	sameIdentity := host != nil && target.HostID != "" && host.HostID == target.HostID && host.Host == spec.Host
	encryptionChanged := host != nil && len(encryptionChanges(host, desiredEncryption(spec))) != 0
	if unchanged && sameIdentity && !encryptionChanged && psk.sum() == target.TLSPSKChecksum &&
		zabbixexport.CanSkipExport(ctx, spec.FullDriftCheckPeriod, target.ZabbixTargetStatus, obj.Generation) {
		return target, nil
	}
	if host != nil && host.Host != spec.Host {
		// configuration.import matches hosts by technical name, so renamed hosts are renamed first.
		if err := h.api.Update(ctx, map[string]any{fieldHostID: host.HostID, keyHost: spec.Host}); err != nil {
			return target, fmt.Errorf("rename host %q to %q: %w", host.Host, spec.Host, err)
		}
		logger.Info("Renamed Zabbix host", "from", host.Host, "host", spec.Host, "hostID", host.HostID)
		target.ExportChecksum = ""
	}
	drifted, err := zabbixexport.Drifted(host != nil, documentChecksum, target.DocumentChecksum, target.ExportChecksum,
		func() (string, error) { return h.exportChecksum(ctx, host.HostID, filter) })
	if err != nil {
		return target, fmt.Errorf("export host %q: %w", spec.Host, err)
	}
	if unchanged && target.HostID != "" && (drifted || !sameIdentity ||
		(encryptionChanged && target.ObservedGeneration == obj.Generation)) {
		zabbixsync.RecordDrift(ctx)
	}
	if drifted {
		if err := h.api.Import(ctx, source); err != nil {
			return target, fmt.Errorf("import host %q: %w", spec.Host, err)
		}
		if host, err = h.find(ctx, spec.Host, ""); err != nil {
			return target, fmt.Errorf("verify imported host %q: %w", spec.Host, err)
		}
		if host == nil {
			return target, fmt.Errorf("imported host %q could not be confirmed", spec.Host)
		}
		action := "Updated"
		if target.HostID == "" {
			action = "Imported"
		}
		logger.Info(action+" Zabbix host", "host", spec.Host, "hostID", host.HostID)
		target.HostID = host.HostID
		if !sameIdentity {
			target.TLSPSKChecksum = ""
		}
		exportChecksum, err := h.exportChecksum(ctx, host.HostID, filter)
		if err != nil {
			return target, fmt.Errorf("export imported host %q: %w", spec.Host, err)
		}
		target.DocumentChecksum = documentChecksum
		target.ExportChecksum = exportChecksum
	}
	target.HostID = host.HostID
	if !sameIdentity {
		target.TLSPSKChecksum = ""
	}
	pskChecksum, err := h.ensureEncryption(ctx, spec, host, psk, target.TLSPSKChecksum)
	if err != nil {
		return target, err
	}
	target.TLSPSKChecksum = pskChecksum
	zabbixexport.MarkChecked(spec.FullDriftCheckPeriod, &target.ZabbixTargetStatus)
	return target, nil
}

func (psk *pskValue) sum() string {
	if psk == nil {
		return ""
	}
	return psk.checksum
}

func encryptionChanges(host *Host, want map[string]string) []string {
	observed := map[string]string{
		fieldTLSConnect: host.TLSConnect, fieldTLSAccept: host.TLSAccept,
		fieldTLSIssuer: host.TLSIssuer, fieldTLSSubject: host.TLSSubject,
	}
	var changed []string
	for _, field := range []string{fieldTLSConnect, fieldTLSAccept, fieldTLSIssuer, fieldTLSSubject} {
		if observed[field] != want[field] {
			changed = append(changed, field)
		}
	}
	return changed
}

// ensureEncryption updates the encryption properties of the host when they differ from the spec.
// Zabbix does not return PSKs, so they are written when the Secrets change, when PSK encryption
// is not enabled in Zabbix or when other encryption properties change. It returns the checksum
// of the PSK written to Zabbix.
func (h *hostHandler) ensureEncryption(
	ctx context.Context, spec *zabbixv1.ZabbixHostSpec, host *Host, psk *pskValue, lastPSKChecksum string,
) (string, error) {
	want := desiredEncryption(spec)
	changed := encryptionChanges(host, want)
	pskChecksum := psk.sum()
	writePSK := psk != nil && (len(changed) > 0 || pskChecksum != lastPSKChecksum || !usesPSK(host))
	if len(changed) == 0 && !writePSK {
		return pskChecksum, nil
	}
	params := map[string]any{fieldHostID: host.HostID}
	for field, value := range want {
		params[field] = value
	}
	if writePSK {
		params[fieldPSKIdentity], params[fieldPSK] = psk.identity, psk.key
		changed = append(changed, fieldPSKIdentity, fieldPSK)
	}
	if err := h.api.Update(ctx, params); err != nil {
		return lastPSKChecksum, fmt.Errorf("update encryption of host %q: %w", host.HostID, err)
	}
	log.FromContext(ctx).Info("Updated Zabbix host encryption", "host", spec.Host, "hostID", host.HostID, "fields", changed)
	return pskChecksum, nil
}

// desiredEncryption returns the encryption properties requested by the spec. The certificate
// issuer and subject are cleared when certificates are not used.
func desiredEncryption(spec *zabbixv1.ZabbixHostSpec) map[string]string {
	accept := 0
	for _, encryption := range spec.TLSAccept {
		accept |= encryptionValues[encryption]
	}
	want := map[string]string{
		fieldTLSConnect: strconv.Itoa(encryptionValues[cmp.Or(spec.TLSConnect, zabbixv1.ZabbixProxyNoEncryption)]),
		fieldTLSAccept:  strconv.Itoa(cmp.Or(accept, encryptionNone)),
		fieldTLSIssuer:  "",
		fieldTLSSubject: "",
	}
	if spec.UsesEncryption(zabbixv1.ZabbixProxyCertificate) {
		want[fieldTLSIssuer] = spec.TLSIssuer
		want[fieldTLSSubject] = spec.TLSSubject
	}
	return want
}

// usesPSK reports whether the host in Zabbix uses PSK encryption.
func usesPSK(host *Host) bool {
	accept, _ := strconv.Atoi(host.TLSAccept)
	return host.TLSConnect == strconv.Itoa(encryptionPSK) || accept&encryptionPSK != 0
}

// exportChecksum returns the checksum of the current export of the host.
func (h *hostHandler) exportChecksum(ctx context.Context, hostID string, filter func(map[string]any)) (string, error) {
	export, err := h.api.Export(ctx, hostID)
	if err != nil {
		return "", err
	}
	return zabbixexport.Checksum(export, filter)
}

// Delete deletes the host and confirms that it is gone.
func (h *hostHandler) Delete(ctx context.Context, obj *zabbixv1.ZabbixHost, target zabbixv1.ZabbixHostTargetStatus) error {
	host, err := h.find(ctx, obj.Spec.Host, target.HostID)
	if err != nil {
		return fmt.Errorf("get host before delete: %w", err)
	}
	if host == nil {
		return nil
	}
	if err := h.api.Delete(ctx, host.HostID); err != nil {
		return fmt.Errorf("delete host %q: %w", host.HostID, err)
	}
	log.FromContext(ctx).Info("Deleted Zabbix host", "host", host.Host, "hostID", host.HostID)
	remaining, err := h.api.Get(ctx, host.HostID)
	if err != nil {
		return fmt.Errorf("confirm deletion of host %q: %w", host.HostID, err)
	}
	if remaining != nil {
		return fmt.Errorf("host %q still exists after delete", host.HostID)
	}
	return nil
}

// find looks the host up by its last known ID and falls back to the technical name, which Zabbix
// keeps unique.
func (h *hostHandler) find(ctx context.Context, name, hostID string) (*Host, error) {
	if hostID != "" {
		if host, err := h.api.Get(ctx, hostID); err != nil || host != nil {
			return host, err
		}
	}
	return h.api.GetByHost(ctx, name)
}

// psk reads the PSK identity and PSK from Secrets in the operator namespace when PSK encryption
// is used. Errors never include the values.
func (h *hostHandler) psk(ctx context.Context, spec *zabbixv1.ZabbixHostSpec) (*pskValue, error) {
	if !spec.UsesEncryption(zabbixv1.ZabbixProxyPSK) {
		return nil, nil
	}
	if spec.TLSPSKIdentity == nil || spec.TLSPSK == nil {
		return nil, zabbixsync.NewDependencyError("tlsPSKIdentity and tlsPSK are required when PSK encryption is used")
	}
	identity, err := h.secretValue(ctx, spec.TLSPSKIdentity.SecretKeyRef)
	if err != nil {
		return nil, err
	}
	key, err := h.secretValue(ctx, spec.TLSPSK.SecretKeyRef)
	if err != nil {
		return nil, err
	}
	// Hexadecimal PSKs cannot contain whitespace; trim the trailing newline of Secrets created from files.
	key = strings.TrimSpace(key)
	if identity == "" || len(identity) > maxPSKIdentityLen {
		return nil, zabbixsync.NewDependencyError("PSK identity in Secret %s/%s key %q must have 1-%d characters",
			h.operatorNamespace, spec.TLSPSKIdentity.SecretKeyRef.Name, spec.TLSPSKIdentity.SecretKeyRef.Key, maxPSKIdentityLen)
	}
	if !pskPattern.MatchString(key) {
		return nil, zabbixsync.NewDependencyError("PSK in Secret %s/%s key %q must have 32-512 hexadecimal digits",
			h.operatorNamespace, spec.TLSPSK.SecretKeyRef.Name, spec.TLSPSK.SecretKeyRef.Key)
	}
	return &pskValue{identity: identity, key: key, checksum: zabbixmacro.Checksum(h.checksumKey, identity+"\x00"+key)}, nil
}

func (h *hostHandler) secretValue(ctx context.Context, selector zabbixv1.ZabbixSecretKeySelector) (string, error) {
	return zabbixsync.ReadSecretValue(ctx, h.reader, h.operatorNamespace, selector)
}

// references resolves the names of the Zabbix objects of all resources referenced by the host.
func (h *hostHandler) references(ctx context.Context, obj *zabbixv1.ZabbixHost) (*zabbixexport.References, error) {
	refs := zabbixexport.NewReferences()
	for _, name := range HostGroupRefNames(&obj.Spec) {
		if err := resolveGroup(ctx, h, &zabbixv1.ZabbixHostGroup{}, "ZabbixHostGroup", name, refs.HostGroups,
			func(g *zabbixv1.ZabbixHostGroup) string { return g.Spec.Name }); err != nil {
			return nil, err
		}
	}
	for _, name := range TemplateRefNames(&obj.Spec) {
		if err := h.resolveTemplate(ctx, name, refs.Templates); err != nil {
			return nil, err
		}
	}
	if ref := obj.Spec.ProxyRef; ref != nil {
		if err := h.resolveProxy(ctx, ref.Name, refs.Proxies); err != nil {
			return nil, err
		}
	}
	if ref := obj.Spec.ProxyGroupRef; ref != nil {
		if err := resolveGroup(ctx, h, &zabbixv1.ZabbixProxyGroup{}, "ZabbixProxyGroup", ref.Name, refs.ProxyGroups,
			func(g *zabbixv1.ZabbixProxyGroup) string { return g.Spec.Name }); err != nil {
			return nil, err
		}
	}
	return refs, nil
}

type group interface {
	client.Object
	GetSyncStatus() *zabbixv1.ZabbixSyncStatus
	GetTargets() *[]zabbixv1.ZabbixGroupTargetStatus
}

// resolveGroup records the Zabbix name of a group that is ready in the instance of the handler.
func resolveGroup[G group](
	ctx context.Context, h *hostHandler, obj G, kind, name string, names map[string]string, zabbixName func(G) string,
) error {
	if _, ok := names[name]; ok {
		return nil
	}
	if err := h.get(ctx, obj, kind, name); err != nil {
		return err
	}
	for _, target := range *obj.GetTargets() {
		if h.ready(obj, target.ZabbixTargetStatus) && target.GroupID != "" {
			names[name] = zabbixName(obj)
			return nil
		}
	}
	return h.notReady(kind, name)
}

// resolveTemplate records the technical name of a template that is ready in the instance of the handler.
func (h *hostHandler) resolveTemplate(ctx context.Context, name string, names map[string]string) error {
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

// resolveProxy records the name of a proxy that is ready in the instance of the handler.
func (h *hostHandler) resolveProxy(ctx context.Context, name string, names map[string]string) error {
	const kind = "ZabbixProxy"
	proxy := &zabbixv1.ZabbixProxy{}
	if err := h.get(ctx, proxy, kind, name); err != nil {
		return err
	}
	for _, target := range proxy.Status.Targets {
		if h.ready(proxy, target.ZabbixTargetStatus) && target.ProxyID != "" {
			names[name] = proxy.Spec.Name
			return nil
		}
	}
	return h.notReady(kind, name)
}

func (h *hostHandler) get(ctx context.Context, obj client.Object, kind, name string) error {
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
func (h *hostHandler) ready(obj client.Object, target zabbixv1.ZabbixTargetStatus) bool {
	return target.ReadyFor(h.instance, obj.GetGeneration())
}

func (h *hostHandler) notReady(kind, name string) error {
	return zabbixsync.NewDependencyError("%s %q is not ready in ZabbixInstance %s/%s",
		kind, name, h.instance.Namespace, h.instance.Name)
}

// TemplateRefNames returns the names of the ZabbixTemplates referenced by the host, its host
// prototypes and its discovery rule overrides.
func TemplateRefNames(spec *zabbixv1.ZabbixHostSpec) []string {
	names := zabbixexport.AppendTemplateRefNames(nil, spec.TemplateRefs)
	return zabbixexport.Unique(append(names, zabbixexport.DiscoveryRuleTemplateRefNames(spec.DiscoveryRules)...))
}

// HostGroupRefNames returns the names of the ZabbixHostGroups referenced by the host and its host prototypes.
func HostGroupRefNames(spec *zabbixv1.ZabbixHostSpec) []string {
	names := make([]string, 0, len(spec.HostGroupRefs))
	for _, ref := range spec.HostGroupRefs {
		names = append(names, ref.Name)
	}
	return zabbixexport.Unique(append(names, zabbixexport.DiscoveryRuleHostGroupRefNames(spec.DiscoveryRules)...))
}

// ProxyRefNames returns the name of the ZabbixProxy referenced by the host.
func ProxyRefNames(spec *zabbixv1.ZabbixHostSpec) []string {
	if spec.ProxyRef == nil {
		return nil
	}
	return []string{spec.ProxyRef.Name}
}

// ProxyGroupRefNames returns the name of the ZabbixProxyGroup referenced by the host.
func ProxyGroupRefNames(spec *zabbixv1.ZabbixHostSpec) []string {
	if spec.ProxyGroupRef == nil {
		return nil
	}
	return []string{spec.ProxyGroupRef.Name}
}

// SecretNames returns the names of the Secrets that macro values, the IPMI password and the PSK
// are read from.
func SecretNames(spec *zabbixv1.ZabbixHostSpec) []string {
	var names []string
	for i := range spec.Macros {
		names = zabbixexport.AppendMacroSecretName(names, &spec.Macros[i])
	}
	for _, source := range []*zabbixv1.ZabbixSecretValueSource{spec.IPMIPasswordFrom, spec.TLSPSKIdentity, spec.TLSPSK} {
		if source != nil {
			names = append(names, source.SecretKeyRef.Name)
		}
	}
	return zabbixexport.Unique(append(names, zabbixexport.DiscoveryRuleMacroSecretNames(spec.DiscoveryRules)...))
}
