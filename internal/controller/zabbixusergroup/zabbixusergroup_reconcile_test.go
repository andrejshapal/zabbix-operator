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

package zabbixusergroup

import (
	"context"
	"testing"

	"sigs.k8s.io/controller-runtime/pkg/client"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixobject"
	fz "github.com/andrejshapal/zabbix-operator/internal/controller/zabbixobject/fakezabbix"
)

const (
	testGroupName     = "Operators"
	testHostGroup     = "linux-servers"
	testTemplateGroup = "templates"
	testLDAPDirectory = "Corporate LDAP"
)

func testUserGroup() *zabbixv1.ZabbixUserGroup {
	return &zabbixv1.ZabbixUserGroup{
		ObjectMeta: fz.ObjectMeta(userGroupFinalizer),
		Spec: zabbixv1.ZabbixUserGroupSpec{
			ZabbixSyncSpec: fz.SyncSpec(),
			Name:           testGroupName,
			GUIAccess:      "Internal",
			HostGroupRights: []zabbixv1.ZabbixHostGroupRight{{
				HostGroupRef: zabbixv1.ZabbixHostGroupReference{Name: testHostGroup}, Permission: zabbixv1.ZabbixPermissionReadWrite,
			}},
			TemplateGroupRights: []zabbixv1.ZabbixTemplateGroupRight{{
				TemplateGroupRef: zabbixv1.ZabbixTemplateGroupReference{Name: testTemplateGroup}, Permission: zabbixv1.ZabbixPermissionRead,
			}},
			TagFilters: []zabbixv1.ZabbixTagFilter{{
				HostGroupRef: zabbixv1.ZabbixHostGroupReference{Name: testHostGroup}, Tag: "team", Value: "ops",
			}},
		},
	}
}

func readyHostGroup() *zabbixv1.ZabbixHostGroup {
	return fz.Ready(&zabbixv1.ZabbixHostGroup{}, testHostGroup, zabbixv1.ZabbixGroupTargetStatus{GroupID: "11"})
}

func readyTemplateGroup() *zabbixv1.ZabbixTemplateGroup {
	return fz.Ready(&zabbixv1.ZabbixTemplateGroup{}, testTemplateGroup, zabbixv1.ZabbixGroupTargetStatus{GroupID: "12"})
}

func setup(t *testing.T, objects ...client.Object) (*fz.Server, *ZabbixUserGroupReconciler) {
	t.Helper()
	server := fz.NewServer().Register(kind)
	kubeClient := fz.NewClient(t, &zabbixv1.ZabbixUserGroup{}, controller.Watches, objects...)
	return server, &ZabbixUserGroupReconciler{
		Client: kubeClient, Scheme: kubeClient.Scheme(), OperatorNamespace: fz.OperatorNamespace, NewCaller: server.NewCaller,
	}
}

func TestReconcileUserGroup(t *testing.T) {
	server, reconciler := setup(t, testUserGroup(), readyHostGroup(), readyTemplateGroup())
	if err := fz.Reconcile(t, reconciler); err != nil {
		t.Fatal(err)
	}
	created := server.Created(t, "usergroup")
	want := zabbixobject.Object{
		"name": testGroupName, "debug_mode": "0", "gui_access": "1", "users_status": "0", "mfa_status": "0",
		"hostgroup_rights":     []any{zabbixobject.Object{"id": "11", "permission": "3"}},
		"templategroup_rights": []any{zabbixobject.Object{"id": "12", "permission": "2"}},
		"tag_filters":          []any{zabbixobject.Object{"groupid": "11", "tag": "team", "value": "ops"}},
	}
	if diff := zabbixobject.Diff(want, created); len(diff) > 0 || created["users"] != nil {
		t.Fatalf("create params %v differ in %v or set users", created, diff)
	}
	if err := fz.Reconcile(t, reconciler); err != nil || server.Writes() != 1 {
		t.Fatalf("second reconcile returned %v with %d writes, want no further write", err, server.Writes())
	}
	group := fz.Get(t, reconciler.Client, &zabbixv1.ZabbixUserGroup{})
	if target := fz.Target(t, group); !target.Ready || target.UserGroupID == "" {
		t.Fatalf("got target %+v, want ready with an ID", target)
	}

	fz.Delete(t, reconciler.Client, reconciler, &zabbixv1.ZabbixUserGroup{})
	if len(server.Objects("usergroup")) != 0 {
		t.Fatal("user group was not deleted from Zabbix")
	}
}

func TestReconcileUserGroupDependencyNotReady(t *testing.T) {
	server, reconciler := setup(t, testUserGroup(), readyHostGroup())
	if err := fz.Reconcile(t, reconciler); err != nil {
		t.Fatal(err)
	}
	group := fz.Get(t, reconciler.Client, &zabbixv1.ZabbixUserGroup{})
	if server.Writes() != 0 || fz.ReadyReason(group) != "DependencyNotReady" {
		t.Fatalf("got %d writes and reason %q, want DependencyNotReady", server.Writes(), fz.ReadyReason(group))
	}
}

func TestReconcileUserGroupWithLDAPUserDirectory(t *testing.T) {
	group := testUserGroup()
	group.Spec.GUIAccess = zabbixv1.ZabbixGUIAccessLDAP
	group.Spec.UserDirectoryName = testLDAPDirectory
	server, reconciler := setup(t, group, readyHostGroup(), readyTemplateGroup())
	server.Register(zabbixobject.Kind{
		Method: "userdirectory", IDField: userDirectoryIDField, NameField: zabbixobject.NameProperty,
	})
	server.Add("userdirectory", zabbixobject.Object{
		"name": testLDAPDirectory, "idp_type": "1", userDirectoryIDField: "44",
	})

	if err := fz.Reconcile(t, reconciler); err != nil {
		t.Fatal(err)
	}
	created := server.Created(t, "usergroup")
	if got := zabbixobject.String(created[userDirectoryIDField]); got != "44" {
		t.Fatalf("userdirectoryid = %q, want 44", got)
	}
}

func TestReconcileUserGroupWithMissingLDAPUserDirectoryWaits(t *testing.T) {
	group := testUserGroup()
	group.Spec.GUIAccess = zabbixv1.ZabbixGUIAccessLDAP
	group.Spec.UserDirectoryName = testLDAPDirectory
	server, reconciler := setup(t, group, readyHostGroup(), readyTemplateGroup())
	server.Register(zabbixobject.Kind{
		Method: "userdirectory", IDField: userDirectoryIDField, NameField: zabbixobject.NameProperty,
	})

	if err := fz.Reconcile(t, reconciler); err != nil {
		t.Fatal(err)
	}
	got := fz.Get(t, reconciler.Client, &zabbixv1.ZabbixUserGroup{})
	if server.Writes() != 0 || fz.ReadyReason(got) != "DependencyNotReady" {
		t.Fatalf("got %d writes and reason %q, want DependencyNotReady", server.Writes(), fz.ReadyReason(got))
	}
}

func TestUserGroupWatches(t *testing.T) {
	_, reconciler := setup(t, testUserGroup())
	ctx := context.Background()
	for _, watch := range controller.Watches {
		var referenced client.Object = readyHostGroup()
		if watch.Name == templateGroupRefIndex {
			referenced = readyTemplateGroup()
		}
		requests := zabbixobject.EnqueueReferencing(reconciler.Client, controller.NewList, watch.Name)(ctx, referenced)
		if len(requests) != 1 || requests[0].Name != fz.ResourceName {
			t.Fatalf("index %s enqueued %v, want the user group", watch.Name, requests)
		}
	}
}
