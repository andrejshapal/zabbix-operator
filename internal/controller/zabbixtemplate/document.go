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
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixexport"
)

// Operator fields of the spec that are not part of a Zabbix export template.
var operatorFields = []string{
	"resyncPeriod", "zabbixInstanceSelector", "templateGroupRefs", "templateRefs", "triggers", "graphs", "macros",
}

// DeriveUUID returns a stable UUID (version 4 format) derived from the given parts.
func DeriveUUID(parts ...string) string {
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	b := sum[:16]
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return hex.EncodeToString(b)
}

// TemplateUUID returns the UUID of the template: the UUID of the spec, or one derived from the
// resource name.
func TemplateUUID(template *zabbixv1.ZabbixTemplate) string {
	if template.Spec.UUID != "" {
		return template.Spec.UUID
	}
	return DeriveUUID("zabbixtemplate", template.Name)
}

// BuildExport returns the Zabbix JSON export document of the template. Referenced resources are
// replaced by the names of their Zabbix objects, and missing UUIDs are derived from the template
// UUID and the identity of each object, so that the document is stable. Macro values, including
// secret ones, are resolved with resolve.
func BuildExport(
	spec *zabbixv1.ZabbixTemplateSpec, templateUUID string, refs *zabbixexport.References, resolve zabbixexport.ValueResolver,
) ([]byte, error) {
	if err := Validate(spec); err != nil {
		return nil, err
	}
	spec = spec.DeepCopy()
	assignUUIDs(spec, templateUUID)
	template, err := zabbixexport.ToMap(spec)
	if err != nil {
		return nil, err
	}
	for _, field := range operatorFields {
		delete(template, field)
	}
	template["uuid"] = templateUUID
	if template["groups"], err = zabbixexport.NameList(spec.TemplateGroupRefs, refs.TemplateGroups, "ZabbixTemplateGroup",
		func(r zabbixv1.ZabbixTemplateGroupReference) string { return r.Name }); err != nil {
		return nil, err
	}
	if len(spec.TemplateRefs) > 0 {
		if template["templates"], err = zabbixexport.TemplateList(spec.TemplateRefs, refs); err != nil {
			return nil, err
		}
	}
	if len(spec.Macros) > 0 {
		macros := make([]map[string]any, 0, len(spec.Macros))
		for i := range spec.Macros {
			macro, err := zabbixexport.Macro(&spec.Macros[i].ZabbixMacro, resolve)
			if err != nil {
				return nil, err
			}
			if config := spec.Macros[i].Config; config != nil {
				macro["config"] = config
			}
			macros = append(macros, macro)
		}
		template["macros"] = macros
	}
	if err := zabbixexport.PatchDiscoveryRules(
		spec.DiscoveryRules, zabbixexport.Objects(template, "discovery_rules"), refs, resolve,
	); err != nil {
		return nil, err
	}
	export := map[string]any{"version": zabbixexport.Version, keyTemplates: []any{template}}
	if len(spec.Triggers) > 0 {
		export["triggers"] = spec.Triggers
	}
	if len(spec.Graphs) > 0 {
		export["graphs"] = spec.Graphs
	}
	return json.Marshal(map[string]any{"zabbix_export": export})
}

// Validate rejects host interface references, which templates do not have.
func Validate(spec *zabbixv1.ZabbixTemplateSpec) error {
	for i := range spec.Items {
		if spec.Items[i].InterfaceRef != "" {
			return fmt.Errorf("items[%d].interface_ref is not supported in templates", i)
		}
	}
	for i := range spec.DiscoveryRules {
		rule := &spec.DiscoveryRules[i]
		if rule.InterfaceRef != "" {
			return fmt.Errorf("discovery_rules[%d].interface_ref is not supported in templates", i)
		}
		for j := range rule.ItemPrototypes {
			if rule.ItemPrototypes[j].InterfaceRef != "" {
				return fmt.Errorf(
					"discovery_rules[%d].item_prototypes[%d].interface_ref is not supported in templates", i, j)
			}
		}
	}
	return nil
}

// assignUUIDs derives the missing UUIDs of the entities of the template. Entities are identified
// as Zabbix matches them on import: items, item prototypes and discovery rules by key, triggers by
// name and expressions, host prototypes by host and other entities by name.
func assignUUIDs(spec *zabbixv1.ZabbixTemplateSpec, templateUUID string) {
	set := func(uuid *string, parts ...string) {
		if *uuid == "" {
			*uuid = DeriveUUID(append([]string{templateUUID}, parts...)...)
		}
	}
	trigger := func(kind string, t *zabbixv1.ZabbixTrigger) {
		set(&t.UUID, kind, t.Name, t.Expression, t.RecoveryExpression)
	}
	for i := range spec.Items {
		item := &spec.Items[i]
		set(&item.UUID, "item", item.Key)
		for j := range item.Triggers {
			trigger("trigger", &item.Triggers[j])
		}
	}
	for i := range spec.Triggers {
		trigger("trigger", &spec.Triggers[i])
	}
	for i := range spec.Graphs {
		set(&spec.Graphs[i].UUID, "graph", spec.Graphs[i].Name)
	}
	for i := range spec.DiscoveryRules {
		rule := &spec.DiscoveryRules[i]
		set(&rule.UUID, "discovery_rule", rule.Key)
		for j := range rule.ItemPrototypes {
			prototype := &rule.ItemPrototypes[j]
			set(&prototype.UUID, "item_prototype", prototype.Key)
			for k := range prototype.TriggerPrototypes {
				trigger("trigger_prototype", &prototype.TriggerPrototypes[k].ZabbixTrigger)
			}
		}
		for j := range rule.TriggerPrototypes {
			trigger("trigger_prototype", &rule.TriggerPrototypes[j].ZabbixTrigger)
		}
		for j := range rule.GraphPrototypes {
			set(&rule.GraphPrototypes[j].UUID, "graph_prototype", rule.GraphPrototypes[j].Name)
		}
		for j := range rule.HostPrototypes {
			set(&rule.HostPrototypes[j].UUID, "host_prototype", rule.HostPrototypes[j].Host)
		}
	}
	for i := range spec.HTTPTests {
		set(&spec.HTTPTests[i].UUID, "httptest", spec.HTTPTests[i].Name)
	}
	for i := range spec.Dashboards {
		set(&spec.Dashboards[i].UUID, "dashboard", spec.Dashboards[i].Name)
	}
	for i := range spec.ValueMaps {
		set(&spec.ValueMaps[i].UUID, "valuemap", spec.ValueMaps[i].Name)
	}
}
