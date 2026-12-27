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

package zabbixrole

import (
	"context"
	"fmt"
	"maps"
	"slices"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixobject"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixsync"
)

const (
	rulesField    = "rules"
	statusField   = "status"
	nameField     = "name"
	moduleIDField = "moduleid"
)

var kind = zabbixobject.Kind{
	Method:      "role",
	Description: "role",
	IDField:     "roleid",
	NameField:   nameField,
	GetParams:   map[string]any{"selectRules": "extend"},
}

var userTypes = map[zabbixv1.ZabbixUserType]int{
	zabbixv1.ZabbixUserTypeUser:       1,
	zabbixv1.ZabbixUserTypeAdmin:      2,
	zabbixv1.ZabbixUserTypeSuperAdmin: 3,
}

// listRule describes a rule that lists UI elements, modules or actions with their status.
// Elements that are not listed get the default access.
type listRule struct {
	key           string
	nameKey       string
	defaultAccess string
}

var listRules = []listRule{
	{key: "ui", nameKey: nameField, defaultAccess: "ui.default_access"},
	{key: "modules", nameKey: moduleIDField, defaultAccess: "modules.default_access"},
	{key: "actions", nameKey: nameField, defaultAccess: "actions.default_access"},
}

func desired(ctx context.Context, c *zabbixobject.Context, role *zabbixv1.ZabbixRole) (*zabbixobject.Desired, error) {
	spec := &role.Spec
	enabled := zabbixv1.ZabbixAccessEnabled
	rules := zabbixobject.Object{
		"ui":                     ruleList(spec.UI, enabled),
		"ui.default_access":      zabbixobject.Access(spec.UIDefaultAccess, enabled),
		"modules.default_access": zabbixobject.Access(spec.ModulesDefaultAccess, enabled),
		"actions":                ruleList(spec.Actions, enabled),
		"actions.default_access": zabbixobject.Access(spec.ActionsDefaultAccess, enabled),
		"api.access":             zabbixobject.Access(spec.APIAccess, enabled),
	}
	serviceRules(rules, "services.read", spec.ServicesRead, zabbixv1.ZabbixRoleServicesAll)
	serviceRules(rules, "services.write", spec.ServicesWrite, zabbixv1.ZabbixRoleServicesTagged)
	if rules["api.access"] == 1 {
		rules["api.mode"] = zabbixobject.Flag(spec.APIMode == zabbixv1.ZabbixRoleAPIAllowList)
		if len(spec.APIMethods) > 0 {
			rules["api"] = slices.Sorted(slices.Values(spec.APIMethods))
		} else {
			rules["api"] = []string{}
		}
	}
	modules, err := moduleRules(ctx, c, spec.Modules)
	if err != nil {
		return nil, err
	}
	rules["modules"] = modules
	return &zabbixobject.Desired{
		Name: spec.Name,
		Params: zabbixobject.Object{
			nameField:  spec.Name,
			"type":     userTypes[zabbixobject.Or(spec.Type, zabbixv1.ZabbixUserTypeUser)],
			rulesField: rules,
		},
		Compare: compare,
	}, nil
}

func ruleList(rules []zabbixv1.ZabbixRoleRule, fallback zabbixv1.ZabbixAccess) []any {
	list := make([]any, 0, len(rules))
	for _, rule := range rules {
		list = append(list, zabbixobject.Object{nameField: rule.Name, statusField: zabbixobject.Access(rule.Access, fallback)})
	}
	return list
}

func serviceRules(rules zabbixobject.Object, prefix string, access *zabbixv1.ZabbixRoleServiceAccess, fallback zabbixv1.ZabbixRoleServiceMode) {
	mode := fallback
	if access != nil {
		mode = access.Mode
	}
	rules[prefix+".mode"] = zabbixobject.Flag(mode == zabbixv1.ZabbixRoleServicesAll)
	if mode != zabbixv1.ZabbixRoleServicesTagged {
		return
	}
	// Individually selected services are not supported and removed.
	rules[prefix+".list"] = []any{}
	tag := zabbixobject.Object{"tag": "", "value": ""}
	if access != nil && access.Tag != nil {
		tag = zabbixobject.Object{"tag": access.Tag.Tag, "value": access.Tag.Value}
	}
	rules[prefix+".tag"] = tag
}

// moduleRules resolves the Zabbix IDs of the modules, which must be installed in the instance.
func moduleRules(ctx context.Context, c *zabbixobject.Context, modules []zabbixv1.ZabbixRoleModule) ([]any, error) {
	list := make([]any, 0, len(modules))
	if len(modules) == 0 {
		return list, nil
	}
	ids := make([]string, 0, len(modules))
	for _, module := range modules {
		ids = append(ids, module.ID)
	}
	var found []struct {
		ModuleID string `json:"moduleid"`
		ID       string `json:"id"`
	}
	params := map[string]any{"output": []string{moduleIDField, "id"}, "filter": map[string]any{"id": ids}}
	if err := c.Caller.Call(ctx, "module.get", params, &found); err != nil {
		return nil, fmt.Errorf("get modules: %w", err)
	}
	moduleIDs := make(map[string]string, len(found))
	for _, module := range found {
		moduleIDs[module.ID] = module.ModuleID
	}
	for _, module := range modules {
		moduleID, ok := moduleIDs[module.ID]
		if !ok {
			return nil, zabbixsync.NewDependencyError("module %q is not installed in ZabbixInstance %s/%s",
				module.ID, c.Resolver.Instance.Namespace, c.Resolver.Instance.Name)
		}
		list = append(list, zabbixobject.Object{
			moduleIDField: moduleID,
			statusField:   zabbixobject.Access(module.Access, zabbixv1.ZabbixAccessEnabled),
		})
	}
	return list, nil
}

// compare lists the differences of a role. Zabbix returns every UI element, module and action
// of a role, so elements that are not listed must have the default access.
func compare(want, observed zabbixobject.Object) []string {
	wantRules := want[rulesField].(zabbixobject.Object)
	observedRules, _ := observed[rulesField].(map[string]any)
	scalars := maps.Clone(want)
	delete(scalars, rulesField)
	changed := zabbixobject.Diff(scalars, observed)

	others := maps.Clone(wantRules)
	for _, rule := range listRules {
		delete(others, rule.key)
		if !listMatches(wantRules[rule.key].([]any), observedRules[rule.key], zabbixobject.String(wantRules[rule.defaultAccess]), rule.nameKey) {
			changed = append(changed, rulesField+"."+rule.key)
		}
	}
	for _, key := range zabbixobject.Diff(others, observedRules) {
		changed = append(changed, rulesField+"."+key)
	}
	return changed
}

func listMatches(want []any, observed any, defaultAccess, nameKey string) bool {
	statuses := make(map[string]string, len(want))
	for _, element := range want {
		element := element.(zabbixobject.Object)
		statuses[zabbixobject.String(element[nameKey])] = zabbixobject.String(element[statusField])
	}
	observedList, _ := observed.([]any)
	seen := make(map[string]bool, len(observedList))
	for _, element := range observedList {
		element, ok := element.(map[string]any)
		if !ok {
			return false
		}
		name := zabbixobject.String(element[nameKey])
		seen[name] = true
		status, listed := statuses[name]
		if !listed {
			status = defaultAccess
		}
		if zabbixobject.String(element[statusField]) != status {
			return false
		}
	}
	return len(seen) >= len(statuses) && allSeen(statuses, seen)
}

func allSeen(statuses map[string]string, seen map[string]bool) bool {
	for name := range statuses {
		if !seen[name] {
			return false
		}
	}
	return true
}
