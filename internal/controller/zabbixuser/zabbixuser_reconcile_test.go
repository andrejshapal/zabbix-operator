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

package zabbixuser

import (
	"context"
	"testing"

	"sigs.k8s.io/controller-runtime/pkg/client"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixobject"
	fz "github.com/andrejshapal/zabbix-operator/internal/controller/zabbixobject/fakezabbix"
)

const (
	testUsername  = "alice"
	testRole      = "operators"
	testUserGroup = "ops"
	testEmail     = "email"
	testSMS       = "sms"
	testSecret    = "alice"
	defaultValue  = "default"
	keyPassword   = "password"
)

func testUser(mutate ...func(*zabbixv1.ZabbixUser)) *zabbixv1.ZabbixUser {
	user := &zabbixv1.ZabbixUser{
		ObjectMeta: fz.ObjectMeta(userFinalizer),
		Spec: zabbixv1.ZabbixUserSpec{
			ZabbixSyncSpec: fz.SyncSpec(),
			Username:       testUsername,
			Name:           "Alice",
			PasswordFrom:   fz.SecretRef(testSecret, keyPassword),
			RoleRef:        zabbixv1.ZabbixRoleReference{Name: testRole},
			UserGroupRefs:  []zabbixv1.ZabbixUserGroupReference{{Name: testUserGroup}},
			Medias: []zabbixv1.ZabbixUserMedia{
				{MediaTypeRef: zabbixv1.ZabbixMediaTypeReference{Name: testEmail}, SendTo: []string{"a@example.com", "b@example.com"}},
				{
					MediaTypeRef: zabbixv1.ZabbixMediaTypeReference{Name: testSMS}, SendTo: []string{"+41000000000"},
					Status:     zabbixv1.ZabbixAccessDisabled,
					Severities: []zabbixv1.ZabbixTriggerSeverity{zabbixv1.ZabbixTriggerSeverityHigh, zabbixv1.ZabbixTriggerSeverityDisaster},
				},
			},
		},
	}
	for _, m := range mutate {
		m(user)
	}
	return user
}

func dependencies() []client.Object {
	return []client.Object{
		fz.Ready(&zabbixv1.ZabbixRole{}, testRole, zabbixv1.ZabbixRoleTargetStatus{RoleID: "5"}),
		fz.Ready(&zabbixv1.ZabbixUserGroup{}, testUserGroup, zabbixv1.ZabbixUserGroupTargetStatus{UserGroupID: "6"}),
		fz.Ready(&zabbixv1.ZabbixMediaType{Spec: zabbixv1.ZabbixMediaTypeSpec{Type: zabbixv1.ZabbixMediaTypeEmail}},
			testEmail, zabbixv1.ZabbixMediaTypeTargetStatus{MediaTypeID: "1"}),
		fz.Ready(&zabbixv1.ZabbixMediaType{Spec: zabbixv1.ZabbixMediaTypeSpec{Type: zabbixv1.ZabbixMediaTypeSMS}},
			testSMS, zabbixv1.ZabbixMediaTypeTargetStatus{MediaTypeID: "3"}),
		fz.Secret(testSecret, map[string]string{keyPassword: "Secr3t-Passw0rd"}),
	}
}

func setup(t *testing.T, objects ...client.Object) (*fz.Server, *ZabbixUserReconciler) {
	t.Helper()
	server := fz.NewServer().Register(kind, "passwd").Register(tokenKind)
	kubeClient := fz.NewClient(t, &zabbixv1.ZabbixUser{}, controller.Watches, objects...)
	return server, &ZabbixUserReconciler{
		Client: kubeClient, Scheme: kubeClient.Scheme(), OperatorNamespace: fz.OperatorNamespace, NewCaller: server.NewCaller,
	}
}

func TestReconcileUser(t *testing.T) {
	server, reconciler := setup(t, append(dependencies(), testUser())...)
	if err := fz.Reconcile(t, reconciler); err != nil {
		t.Fatal(err)
	}
	created := server.Created(t, "user")
	want := zabbixobject.Object{
		"username": testUsername, "name": "Alice", "roleid": "5", "passwd": "Secr3t-Passw0rd",
		"usrgrps": []any{zabbixobject.Object{"usrgrpid": "6"}},
		"medias": []any{
			zabbixobject.Object{"mediatypeid": "1", "sendto": []any{"a@example.com", "b@example.com"}, "active": "0",
				"severity": "63", "period": "1-7,00:00-24:00"},
			zabbixobject.Object{"mediatypeid": "3", "sendto": "+41000000000", "active": "1", "severity": "48"},
		},
		"autologin": "0", "autologout": "15m", "lang": defaultValue, "refresh": "30s", "rows_per_page": "50",
		"theme": defaultValue, "timezone": defaultValue,
	}
	if diff := zabbixobject.Diff(want, created); len(diff) > 0 {
		t.Fatalf("create params %v differ in %v", created, diff)
	}
	if err := fz.Reconcile(t, reconciler); err != nil || server.Writes() != 1 {
		t.Fatalf("second reconcile returned %v with %d writes, want no further write", err, server.Writes())
	}
	user := fz.Get(t, reconciler.Client, &zabbixv1.ZabbixUser{})
	if target := fz.Target(t, user); !target.Ready || target.UserID == "" || target.PasswordChecksum == "" {
		t.Fatalf("got target %+v, want ready with an ID and password checksum", target)
	}
	fz.Delete(t, reconciler.Client, reconciler, &zabbixv1.ZabbixUser{})
	if len(server.Objects("user")) != 0 {
		t.Fatal("user was not deleted from Zabbix")
	}
}

func TestReconcileUserRejectsOperatorUser(t *testing.T) {
	server, reconciler := setup(t, append(dependencies(), testUser(func(u *zabbixv1.ZabbixUser) {
		u.Spec.Username = operatorUsername
	}))...)
	_ = fz.Reconcile(t, reconciler)
	user := fz.Get(t, reconciler.Client, &zabbixv1.ZabbixUser{})
	if server.Writes() != 0 || fz.ReadyReason(user) != "InvalidSpec" {
		t.Fatalf("got %d writes and reason %q, want InvalidSpec", server.Writes(), fz.ReadyReason(user))
	}
}

func TestPartialFailurePreservesUser(t *testing.T) {
	server, r := setup(t, append(dependencies(), testUser())...)
	server.Methods = map[string]func(any) (any, error){
		"token.get": func(any) (any, error) { return nil, context.DeadlineExceeded },
	}
	if err := fz.Reconcile(t, r); err == nil {
		t.Fatal("expected token lookup failure")
	}
	before := fz.Target(t, fz.Get(t, r.Client, &zabbixv1.ZabbixUser{}))
	if before.Ready || before.UserID == "" || before.PasswordChecksum == "" || before.Reason != "ConnectionFailed" {
		t.Fatalf("incomplete user target: %+v", before)
	}
	delete(server.Methods, "token.get")
	if err := fz.Reconcile(t, r); err != nil {
		t.Fatal(err)
	}
	after := fz.Target(t, fz.Get(t, r.Client, &zabbixv1.ZabbixUser{}))
	if !after.Ready || before.UserID != after.UserID || server.Writes() != 1 {
		t.Fatalf("unexpected retry: %+v, writes %d", after, server.Writes())
	}
}

func TestReconcileUserStaleRoleTarget(t *testing.T) {
	deps := dependencies()
	role := deps[0].(*zabbixv1.ZabbixRole)
	role.Generation++
	role.Status.ObservedGeneration = role.Generation
	server, r := setup(t, append(deps, testUser())...)
	if err := fz.Reconcile(t, r); err != nil {
		t.Fatal(err)
	}
	user := fz.Get(t, r.Client, &zabbixv1.ZabbixUser{})
	if server.Writes() != 0 || fz.ReadyReason(user) != "DependencyNotReady" {
		t.Fatal("accepted a role with a stale target generation")
	}
}

func TestReconcileUserDependencyNotReady(t *testing.T) {
	server, reconciler := setup(t, append(dependencies()[1:], testUser())...)
	if err := fz.Reconcile(t, reconciler); err != nil {
		t.Fatal(err)
	}
	user := fz.Get(t, reconciler.Client, &zabbixv1.ZabbixUser{})
	if server.Writes() != 0 || fz.ReadyReason(user) != "DependencyNotReady" {
		t.Fatalf("got %d writes and reason %q, want DependencyNotReady", server.Writes(), fz.ReadyReason(user))
	}
}
