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
	"encoding/json"
	"fmt"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixexport"
)

// Operator fields of the spec that are not part of a Zabbix export host.
var operatorFields = []string{
	"resyncPeriod", "zabbixInstanceSelector", "proxyRef", "proxyGroupRef", "ipmiPasswordFrom", "hostGroupRefs",
	"templateRefs", "macros", "triggers", "graphs",
	"tlsConnect", "tlsAccept", "tlsIssuer", "tlsSubject", "tlsPSKIdentity", "tlsPSK",
}

// BuildExport returns the Zabbix JSON export document of the host. Referenced resources are
// replaced by the names of their Zabbix objects and UUIDs are removed, because host entities
// have none. Macro values, including secret ones, are resolved with resolve. The IPMI password
// must already be resolved into spec.IPMIPassword.
func BuildExport(spec *zabbixv1.ZabbixHostSpec, refs *zabbixexport.References, resolve zabbixexport.ValueResolver) ([]byte, error) {
	if err := Validate(spec); err != nil {
		return nil, err
	}
	host, err := zabbixexport.ToMap(spec)
	if err != nil {
		return nil, err
	}
	for _, field := range operatorFields {
		delete(host, field)
	}
	if host["groups"], err = zabbixexport.HostGroupList(spec.HostGroupRefs, refs); err != nil {
		return nil, err
	}
	if len(spec.TemplateRefs) > 0 {
		if host["templates"], err = zabbixexport.TemplateList(spec.TemplateRefs, refs); err != nil {
			return nil, err
		}
	}
	if ref := spec.ProxyRef; ref != nil {
		name, ok := refs.Proxies[ref.Name]
		if !ok {
			return nil, fmt.Errorf("ZabbixProxy %q is not resolved", ref.Name)
		}
		host["proxy"] = map[string]string{"name": name}
	}
	if ref := spec.ProxyGroupRef; ref != nil {
		name, ok := refs.ProxyGroups[ref.Name]
		if !ok {
			return nil, fmt.Errorf("ZabbixProxyGroup %q is not resolved", ref.Name)
		}
		host["proxy_group"] = map[string]string{"name": name}
	}
	if len(spec.Macros) > 0 {
		if host["macros"], err = zabbixexport.Macros(spec.Macros, resolve); err != nil {
			return nil, err
		}
	}
	if !inventoryEnabled(spec) {
		delete(host, "inventory")
	}
	if err := zabbixexport.PatchDiscoveryRules(
		spec.DiscoveryRules, zabbixexport.Objects(host, "discovery_rules"), refs, resolve,
	); err != nil {
		return nil, err
	}
	export := map[string]any{"version": zabbixexport.Version, keyHosts: []any{host}}
	if len(spec.Triggers) > 0 {
		export["triggers"] = spec.Triggers
	}
	if len(spec.Graphs) > 0 {
		export["graphs"] = spec.Graphs
	}
	document, err := zabbixexport.ToMap(map[string]any{"zabbix_export": export})
	if err != nil {
		return nil, err
	}
	removeUUIDs(document)
	return json.Marshal(document)
}

// inventoryEnabled reports whether the host inventory is populated.
func inventoryEnabled(spec *zabbixv1.ZabbixHostSpec) bool {
	return spec.InventoryMode != "" && spec.InventoryMode != zabbixv1.ZabbixInventoryModeDisabled
}

// removeUUIDs removes the uuid properties from a document, so that entities copied from
// template exports can be used in hosts.
func removeUUIDs(value any) {
	switch v := value.(type) {
	case map[string]any:
		delete(v, "uuid")
		for _, child := range v {
			removeUUIDs(child)
		}
	case []any:
		for _, child := range v {
			removeUUIDs(child)
		}
	}
}

// Validate checks that the interface references of items, discovery rules and item prototypes
// refer to interfaces of the host, and that interface references are unique.
func Validate(spec *zabbixv1.ZabbixHostSpec) error {
	interfaces := map[string]bool{}
	for i := range spec.Interfaces {
		ref := spec.Interfaces[i].InterfaceRef
		if interfaces[ref] {
			return fmt.Errorf("interfaces[%d].interface_ref %q is not unique", i, ref)
		}
		interfaces[ref] = true
	}
	check := func(path, ref string) error {
		if ref != "" && !interfaces[ref] {
			return fmt.Errorf("%s.interface_ref %q does not refer to an interface of the host", path, ref)
		}
		return nil
	}
	for i := range spec.Items {
		if err := check(fmt.Sprintf("items[%d]", i), spec.Items[i].InterfaceRef); err != nil {
			return err
		}
	}
	for i := range spec.DiscoveryRules {
		rule := &spec.DiscoveryRules[i]
		if err := check(fmt.Sprintf("discovery_rules[%d]", i), rule.InterfaceRef); err != nil {
			return err
		}
		for j := range rule.ItemPrototypes {
			path := fmt.Sprintf("discovery_rules[%d].item_prototypes[%d]", i, j)
			if err := check(path, rule.ItemPrototypes[j].InterfaceRef); err != nil {
				return err
			}
		}
	}
	return nil
}

// ExportFilter returns a filter of the exports of the host that removes the inventory fields
// populated automatically by items, which are not managed by the operator.
func ExportFilter(spec *zabbixv1.ZabbixHostSpec) (func(document map[string]any), error) {
	if spec.InventoryMode != zabbixv1.ZabbixInventoryModeAutomatic {
		return nil, nil
	}
	managed := map[string]any{}
	if spec.Inventory != nil {
		var err error
		if managed, err = zabbixexport.ToMap(spec.Inventory); err != nil {
			return nil, err
		}
	}
	return func(document map[string]any) {
		export, _ := document["zabbix_export"].(map[string]any)
		for _, host := range zabbixexport.Objects(export, keyHosts) {
			inventory, ok := host["inventory"].(map[string]any)
			if !ok {
				continue
			}
			for field := range inventory {
				if _, ok := managed[field]; !ok {
					delete(inventory, field)
				}
			}
			if len(inventory) == 0 {
				delete(host, "inventory")
			}
		}
	}, nil
}
