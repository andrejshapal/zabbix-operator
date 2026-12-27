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
	"testing"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixobject"
	fz "github.com/andrejshapal/zabbix-operator/internal/controller/zabbixobject/fakezabbix"
)

const (
	testRoleName  = "Operators"
	testUIHosts   = "monitoring.hosts"
	testUIMaps    = "monitoring.maps"
	testModuleID  = "example-module"
	testZabbixMod = "7"
	testAPIMethod = "action.get"
	testAPIHosts  = "host.get"
)

func testRole(mutate ...func(*zabbixv1.ZabbixRole)) *zabbixv1.ZabbixRole {
	role := &zabbixv1.ZabbixRole{
		ObjectMeta: fz.ObjectMeta(roleFinalizer),
		Spec: zabbixv1.ZabbixRoleSpec{
			ZabbixSyncSpec: fz.SyncSpec(),
			Name:           testRoleName,
			Type:           zabbixv1.ZabbixUserTypeAdmin,
			UI:             []zabbixv1.ZabbixRoleRule{{Name: testUIHosts, Access: zabbixv1.ZabbixAccessDisabled}},
			APIMode:        zabbixv1.ZabbixRoleAPIAllowList,
			APIMethods:     []string{testAPIHosts, testAPIMethod},
		},
	}
	for _, m := range mutate {
		m(role)
	}
	return role
}

func setup(t *testing.T, role *zabbixv1.ZabbixRole) (*fz.Server, *ZabbixRoleReconciler) {
	t.Helper()
	server := fz.NewServer().Register(kind)
	server.Methods["module.get"] = func(any) (any, error) {
		return []any{map[string]any{moduleIDField: testZabbixMod, "id": testModuleID}}, nil
	}
	kubeClient := fz.NewClient(t, &zabbixv1.ZabbixRole{}, controller.Watches, role)
	return server, &ZabbixRoleReconciler{
		Client: kubeClient, Scheme: kubeClient.Scheme(), OperatorNamespace: fz.OperatorNamespace, NewCaller: server.NewCaller,
	}
}

// observedRole is a role as Zabbix returns it, listing every UI element, module and action.
func observedRole(hostsStatus string) zabbixobject.Object {
	return zabbixobject.Object{
		nameField: testRoleName, "type": "2", "readonly": "0",
		"rules": map[string]any{
			"ui":                     []any{map[string]any{nameField: testUIHosts, statusField: hostsStatus}, map[string]any{nameField: testUIMaps, statusField: "1"}},
			"ui.default_access":      "1",
			"services.read.mode":     "1",
			"services.write.mode":    "0",
			"services.write.list":    []any{},
			"services.write.tag":     map[string]any{"tag": "", "value": ""},
			"modules":                []any{map[string]any{moduleIDField: testZabbixMod, statusField: "1"}},
			"modules.default_access": "1",
			"api.access":             "1",
			"api.mode":               "1",
			"api":                    []any{testAPIMethod, testAPIHosts},
			"actions":                []any{map[string]any{nameField: "edit_dashboards", statusField: "1"}},
			"actions.default_access": "1",
		},
	}
}

func TestReconcileRoleCreates(t *testing.T) {
	server, reconciler := setup(t, testRole(func(r *zabbixv1.ZabbixRole) {
		r.Spec.Modules = []zabbixv1.ZabbixRoleModule{{ID: testModuleID}}
		r.Spec.ServicesWrite = &zabbixv1.ZabbixRoleServiceAccess{
			Mode: zabbixv1.ZabbixRoleServicesTagged, Tag: &zabbixv1.ZabbixTag{Tag: "team", Value: "ops"}}
	}))
	if err := fz.Reconcile(t, reconciler); err != nil {
		t.Fatal(err)
	}
	created := server.Created(t, "role")
	rules := created["rules"].(map[string]any)
	want := zabbixobject.Object{
		nameField: testRoleName, "type": "2",
		"rules": zabbixobject.Object{
			"ui":                  []any{zabbixobject.Object{nameField: testUIHosts, statusField: "0"}},
			"modules":             []any{zabbixobject.Object{moduleIDField: testZabbixMod, statusField: "1"}},
			"api":                 []any{testAPIMethod, testAPIHosts},
			"api.mode":            "1",
			"services.read.mode":  "1",
			"services.write.mode": "0",
			"services.write.tag":  zabbixobject.Object{"tag": "team", "value": "ops"},
		},
	}
	if diff := zabbixobject.Diff(want, created); len(diff) > 0 {
		t.Fatalf("create params %v differ in %v", created, diff)
	}
	if _, ok := rules["services.read.tag"]; ok {
		t.Fatalf("rules %v set a tag for services read mode All", rules)
	}
	role := fz.Get(t, reconciler.Client, &zabbixv1.ZabbixRole{})
	if target := fz.Target(t, role); !target.Ready || target.RoleID == "" {
		t.Fatalf("got target %+v, want ready with a role ID", target)
	}
}

func TestReconcileRoleComparesListedElements(t *testing.T) {
	tests := []struct {
		name        string
		observed    zabbixobject.Object
		wantUpdates int
	}{
		{name: "unlisted elements with the default access are unchanged", observed: observedRole("0")},
		{name: "listed element with another access is updated", observed: observedRole("1"), wantUpdates: 1},
		{name: "unlisted element without the default access is updated", observed: func() zabbixobject.Object {
			role := observedRole("0")
			role["rules"].(map[string]any)["ui"].([]any)[1].(map[string]any)[statusField] = "0"
			return role
		}(), wantUpdates: 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server, reconciler := setup(t, testRole(func(r *zabbixv1.ZabbixRole) {
				r.Spec.Modules = []zabbixv1.ZabbixRoleModule{{ID: testModuleID}}
			}))
			server.Add("role", test.observed)
			if err := fz.Reconcile(t, reconciler); err != nil {
				t.Fatal(err)
			}
			if got := len(server.Calls("role.update")); got != test.wantUpdates || len(server.Calls("role.create")) != 0 {
				t.Fatalf("got %d updates, want %d", got, test.wantUpdates)
			}
		})
	}
}

func TestReconcileRoleClearsAPIMethodsWithEmptyArray(t *testing.T) {
	server, reconciler := setup(t, testRole(func(role *zabbixv1.ZabbixRole) {
		role.Spec.APIMethods = nil
	}))
	server.Add("role", observedRole("0"))

	if err := fz.Reconcile(t, reconciler); err != nil {
		t.Fatal(err)
	}
	updates := server.Calls("role.update")
	if len(updates) != 1 {
		t.Fatalf("got %d role updates, want 1", len(updates))
	}
	batch, ok := updates[0].Params.([]any)
	if !ok || len(batch) != 1 {
		t.Fatalf("got update params %#v, want a single role in the batch", updates[0].Params)
	}
	params := batch[0].(map[string]any)
	rules := params[rulesField].(map[string]any)
	methods, ok := rules["api"].([]any)
	if !ok || len(methods) != 0 {
		t.Fatalf("got rules.api = %#v, want an empty JSON array", rules["api"])
	}
}

func TestReconcileRoleMissingModule(t *testing.T) {
	server, reconciler := setup(t, testRole(func(r *zabbixv1.ZabbixRole) {
		r.Spec.Modules = []zabbixv1.ZabbixRoleModule{{ID: "missing"}}
	}))
	if err := fz.Reconcile(t, reconciler); err != nil {
		t.Fatal(err)
	}
	role := fz.Get(t, reconciler.Client, &zabbixv1.ZabbixRole{})
	if server.Writes() != 0 || fz.ReadyReason(role) != "DependencyNotReady" {
		t.Fatalf("got %d writes and reason %q, want DependencyNotReady", server.Writes(), fz.ReadyReason(role))
	}
}

func TestReconcileRoleDeletion(t *testing.T) {
	server, reconciler := setup(t, testRole())
	server.Add("role", observedRole("0"))
	fz.Delete(t, reconciler.Client, reconciler, &zabbixv1.ZabbixRole{})
	if len(server.Objects("role")) != 0 {
		t.Fatal("role was not deleted from Zabbix")
	}
}
