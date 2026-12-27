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

package zabbixscript

import (
	"testing"

	"sigs.k8s.io/controller-runtime/pkg/client"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixobject"
	fz "github.com/andrejshapal/zabbix-operator/internal/controller/zabbixobject/fakezabbix"
)

const (
	testHostGroup = "linux-servers"
	testUserGroup = "ops"
	testSecret    = "ssh"
	keyPassword   = "password"
	testCommand   = "systemctl restart nginx"

	scopeField       = "scope"
	hostAccessField  = "host_access"
	typeField        = "type"
	userGroupIDField = "usrgrpid"
)

func setup(t *testing.T, objects ...client.Object) (*fz.Server, *ZabbixScriptReconciler) {
	t.Helper()
	server := fz.NewServer().Register(kind, "password")
	kubeClient := fz.NewClient(t, &zabbixv1.ZabbixScript{}, controller.Watches, objects...)
	return server, &ZabbixScriptReconciler{
		Client: kubeClient, Scheme: kubeClient.Scheme(), OperatorNamespace: fz.OperatorNamespace, NewCaller: server.NewCaller,
	}
}

func testScript(spec zabbixv1.ZabbixScriptSpec) *zabbixv1.ZabbixScript {
	spec.ZabbixSyncSpec = fz.SyncSpec()
	return &zabbixv1.ZabbixScript{ObjectMeta: fz.ObjectMeta(scriptFinalizer), Spec: spec}
}

func TestReconcileScript(t *testing.T) {
	hostGroup := fz.Ready(&zabbixv1.ZabbixHostGroup{}, testHostGroup, zabbixv1.ZabbixGroupTargetStatus{GroupID: "11"})
	userGroup := fz.Ready(&zabbixv1.ZabbixUserGroup{}, testUserGroup, zabbixv1.ZabbixUserGroupTargetStatus{UserGroupID: "6"})
	tests := []struct {
		name    string
		spec    zabbixv1.ZabbixScriptSpec
		want    zabbixobject.Object
		absent  []string
		objects []client.Object
	}{
		{
			name: "SSH action operation with password",
			spec: zabbixv1.ZabbixScriptSpec{
				Name: "Restart", Type: zabbixv1.ZabbixScriptTypeSSH, Scope: zabbixv1.ZabbixScriptScopeActionOperation,
				Command: testCommand, Username: "root", Port: "22", PasswordFrom: fz.SecretRef(testSecret, keyPassword),
				HostGroupRef: &zabbixv1.ZabbixHostGroupReference{Name: testHostGroup},
			},
			want: zabbixobject.Object{
				"name": "Restart", typeField: "2", scopeField: "1", "groupid": "11", "command": testCommand,
				"username": "root", "port": "22", "authtype": "0", "password": "pw",
			},
			absent:  []string{"menu_path", userGroupIDField, hostAccessField, "manualinput", "execute_on"},
			objects: []client.Object{hostGroup, fz.Secret(testSecret, map[string]string{keyPassword: "pw"})},
		},
		{
			name: "manual URL script with user group and input",
			spec: zabbixv1.ZabbixScriptSpec{
				Name: "Open", Type: zabbixv1.ZabbixScriptTypeURL, Scope: zabbixv1.ZabbixScriptScopeManualHostAction,
				URL: "https://example.com/{HOST.HOST}", MenuPath: "Tools", HostAccess: "Write",
				UserGroupRef: &zabbixv1.ZabbixUserGroupReference{Name: testUserGroup},
				ManualInput:  &zabbixv1.ZabbixScriptManualInput{Prompt: "Port", Validator: "^[0-9]+$", DefaultValue: "80"},
			},
			want: zabbixobject.Object{
				typeField: "6", scopeField: "2", "groupid": "0", "url": "https://example.com/{HOST.HOST}", "new_window": "1",
				"menu_path": "Tools", userGroupIDField: "6", hostAccessField: "3", "confirmation": "", "manualinput": "1",
				"manualinput_prompt": "Port", "manualinput_validator": "^[0-9]+$", "manualinput_validator_type": "0",
				"manualinput_default_value": "80",
			},
			absent:  []string{"command", "username", "password"},
			objects: []client.Object{userGroup},
		},
		{
			name: "script defaults to execution on server or proxy",
			spec: zabbixv1.ZabbixScriptSpec{
				Name: "Ping", Type: zabbixv1.ZabbixScriptTypeScript, Scope: zabbixv1.ZabbixScriptScopeManualEventAction,
				Command: "ping -c 3 {HOST.CONN}",
			},
			want:   zabbixobject.Object{typeField: "0", scopeField: "4", "execute_on": "2", userGroupIDField: "0", hostAccessField: "2"},
			absent: []string{"url", "timeout"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server, reconciler := setup(t, append(test.objects, testScript(test.spec))...)
			if err := fz.Reconcile(t, reconciler); err != nil {
				t.Fatal(err)
			}
			created := server.Created(t, "script")
			if diff := zabbixobject.Diff(test.want, created); len(diff) > 0 {
				t.Fatalf("create params %v differ in %v", created, diff)
			}
			for _, field := range test.absent {
				if _, ok := created[field]; ok {
					t.Fatalf("create params %v set %s", created, field)
				}
			}
			if err := fz.Reconcile(t, reconciler); err != nil || server.Writes() != 1 {
				t.Fatalf("second reconcile returned %v with %d writes, want no further write", err, server.Writes())
			}
			script := fz.Get(t, reconciler.Client, &zabbixv1.ZabbixScript{})
			if target := fz.Target(t, script); !target.Ready || target.ScriptID == "" {
				t.Fatalf("got target %+v, want ready with an ID", target)
			}
		})
	}
}

func TestReconcileScriptDependencyNotReady(t *testing.T) {
	server, reconciler := setup(t, testScript(zabbixv1.ZabbixScriptSpec{
		Name: "Ping", Type: zabbixv1.ZabbixScriptTypeScript, Scope: zabbixv1.ZabbixScriptScopeManualHostAction,
		Command: "ping", UserGroupRef: &zabbixv1.ZabbixUserGroupReference{Name: testUserGroup},
	}))
	if err := fz.Reconcile(t, reconciler); err != nil {
		t.Fatal(err)
	}
	script := fz.Get(t, reconciler.Client, &zabbixv1.ZabbixScript{})
	if server.Writes() != 0 || fz.ReadyReason(script) != "DependencyNotReady" {
		t.Fatalf("got %d writes and reason %q, want DependencyNotReady", server.Writes(), fz.ReadyReason(script))
	}
}
