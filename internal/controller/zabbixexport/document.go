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

// Package zabbixexport builds Zabbix export documents shared by templates and hosts and detects
// drift of imported objects by checksums of their exports.
package zabbixexport

import (
	"encoding/json"
	"fmt"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
)

// Version is the Zabbix export format version of the documents built by the operator.
const Version = "7.0"

// References maps the names of referenced resources to the names of the Zabbix objects.
type References struct {
	// TemplateGroups maps ZabbixTemplateGroup names to template group names.
	TemplateGroups map[string]string
	// HostGroups maps ZabbixHostGroup names to host group names.
	HostGroups map[string]string
	// Templates maps ZabbixTemplate names to the technical names of the templates.
	Templates map[string]string
	// Proxies maps ZabbixProxy names to proxy names.
	Proxies map[string]string
	// ProxyGroups maps ZabbixProxyGroup names to proxy group names.
	ProxyGroups map[string]string
}

// NewReferences returns empty references.
func NewReferences() *References {
	return &References{
		TemplateGroups: map[string]string{},
		HostGroups:     map[string]string{},
		Templates:      map[string]string{},
		Proxies:        map[string]string{},
		ProxyGroups:    map[string]string{},
	}
}

// ValueResolver returns the value of a macro, reading valueFrom when it is set.
type ValueResolver func(macro *zabbixv1.ZabbixMacro) (string, error)

// InlineValue resolves the inline value of a macro.
func InlineValue(macro *zabbixv1.ZabbixMacro) (string, error) { return macro.Value, nil }

// Macro returns a macro as in Zabbix exports, with its value resolved.
func Macro(macro *zabbixv1.ZabbixMacro, resolve ValueResolver) (map[string]any, error) {
	out := map[string]any{"macro": macro.Macro}
	if macro.Type != "" {
		out["type"] = macro.Type
	}
	value, err := resolve(macro)
	if err != nil {
		return nil, err
	}
	out["value"] = value
	if macro.Description != "" {
		out["description"] = macro.Description
	}
	return out, nil
}

// Macros returns the macros as in Zabbix exports.
func Macros(macros []zabbixv1.ZabbixMacro, resolve ValueResolver) ([]map[string]any, error) {
	out := make([]map[string]any, 0, len(macros))
	for i := range macros {
		macro, err := Macro(&macros[i], resolve)
		if err != nil {
			return nil, err
		}
		out = append(out, macro)
	}
	return out, nil
}

// TemplateList returns the {name} references of the templates of ZabbixTemplate references.
func TemplateList(templateRefs []zabbixv1.ZabbixTemplateReference, refs *References) ([]map[string]string, error) {
	return NameList(templateRefs, refs.Templates, "ZabbixTemplate",
		func(r zabbixv1.ZabbixTemplateReference) string { return r.Name })
}

// HostGroupList returns the {name} references of the host groups of ZabbixHostGroup references.
func HostGroupList(groupRefs []zabbixv1.ZabbixHostGroupReference, refs *References) ([]map[string]string, error) {
	return NameList(groupRefs, refs.HostGroups, "ZabbixHostGroup",
		func(r zabbixv1.ZabbixHostGroupReference) string { return r.Name })
}

// NameList returns the {name} references of the Zabbix objects of the referenced resources.
func NameList[R any](refs []R, names map[string]string, kind string, refName func(R) string) ([]map[string]string, error) {
	list := make([]map[string]string, 0, len(refs))
	for _, ref := range refs {
		name, ok := names[refName(ref)]
		if !ok {
			return nil, fmt.Errorf("%s %q is not resolved", kind, refName(ref))
		}
		list = append(list, map[string]string{"name": name})
	}
	return list, nil
}

// PatchDiscoveryRules replaces the references of host prototypes and override operations in the
// exported discovery rules with the names of the Zabbix objects and resolves the values of host
// prototype macros. out holds the discovery rules of rules marshaled as JSON objects.
func PatchDiscoveryRules(
	rules []zabbixv1.ZabbixDiscoveryRule, out []map[string]any, refs *References, resolve ValueResolver,
) error {
	for i := range rules {
		rule := &rules[i]
		prototypes := Objects(out[i], "host_prototypes")
		for j := range rule.HostPrototypes {
			prototype, prototypeOut := &rule.HostPrototypes[j], prototypes[j]
			delete(prototypeOut, "hostGroupRefs")
			delete(prototypeOut, "templateRefs")
			groups, err := HostGroupList(prototype.HostGroupRefs, refs)
			if err != nil {
				return err
			}
			links := make([]map[string]any, 0, len(groups))
			for _, group := range groups {
				links = append(links, map[string]any{"group": group})
			}
			prototypeOut["group_links"] = links
			if len(prototype.TemplateRefs) > 0 {
				if prototypeOut["templates"], err = TemplateList(prototype.TemplateRefs, refs); err != nil {
					return err
				}
			}
			if len(prototype.Macros) > 0 {
				if prototypeOut["macros"], err = Macros(prototype.Macros, resolve); err != nil {
					return err
				}
			}
		}
		overrides := Objects(out[i], "overrides")
		for j := range rule.Overrides {
			operations := Objects(overrides[j], "operations")
			for k := range rule.Overrides[j].Operations {
				operation := &rule.Overrides[j].Operations[k]
				delete(operations[k], "templateRefs")
				if len(operation.TemplateRefs) > 0 {
					templates, err := TemplateList(operation.TemplateRefs, refs)
					if err != nil {
						return err
					}
					operations[k]["templates"] = templates
				}
			}
		}
	}
	return nil
}

// DiscoveryRuleTemplateRefNames returns the names of the ZabbixTemplates referenced by the host
// prototypes and override operations of discovery rules.
func DiscoveryRuleTemplateRefNames(rules []zabbixv1.ZabbixDiscoveryRule) []string {
	var names []string
	for i := range rules {
		for j := range rules[i].HostPrototypes {
			names = AppendTemplateRefNames(names, rules[i].HostPrototypes[j].TemplateRefs)
		}
		for j := range rules[i].Overrides {
			for k := range rules[i].Overrides[j].Operations {
				names = AppendTemplateRefNames(names, rules[i].Overrides[j].Operations[k].TemplateRefs)
			}
		}
	}
	return names
}

// DiscoveryRuleHostGroupRefNames returns the names of the ZabbixHostGroups referenced by the host
// prototypes of discovery rules.
func DiscoveryRuleHostGroupRefNames(rules []zabbixv1.ZabbixDiscoveryRule) []string {
	var names []string
	for i := range rules {
		for j := range rules[i].HostPrototypes {
			for _, ref := range rules[i].HostPrototypes[j].HostGroupRefs {
				names = append(names, ref.Name)
			}
		}
	}
	return names
}

// DiscoveryRuleMacroSecretNames returns the names of the Secrets that the values of host
// prototype macros of discovery rules are read from.
func DiscoveryRuleMacroSecretNames(rules []zabbixv1.ZabbixDiscoveryRule) []string {
	var names []string
	for i := range rules {
		for j := range rules[i].HostPrototypes {
			for k := range rules[i].HostPrototypes[j].Macros {
				names = AppendMacroSecretName(names, &rules[i].HostPrototypes[j].Macros[k])
			}
		}
	}
	return names
}

// AppendMacroSecretName appends the name of the Secret that the value of a macro is read from.
func AppendMacroSecretName(names []string, macro *zabbixv1.ZabbixMacro) []string {
	if macro.ValueFrom != nil {
		names = append(names, macro.ValueFrom.SecretKeyRef.Name)
	}
	return names
}

// AppendTemplateRefNames appends the names of ZabbixTemplate references.
func AppendTemplateRefNames(names []string, refs []zabbixv1.ZabbixTemplateReference) []string {
	for _, ref := range refs {
		names = append(names, ref.Name)
	}
	return names
}

// Unique removes duplicate names, keeping the first occurrence.
func Unique(names []string) []string {
	seen := make(map[string]bool, len(names))
	out := names[:0]
	for _, name := range names {
		if !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	return out
}

// ToMap marshals value as a JSON object.
func ToMap(value any) (map[string]any, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Objects returns the list of objects stored under key, or nil.
func Objects(parent map[string]any, key string) []map[string]any {
	list, _ := parent[key].([]any)
	out := make([]map[string]any, 0, len(list))
	for _, element := range list {
		object, _ := element.(map[string]any)
		out = append(out, object)
	}
	return out
}
