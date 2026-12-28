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

package zabbixinstance

import (
	"context"
	"maps"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixobject"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixobject/fakezabbix"
	"github.com/andrejshapal/zabbix-operator/internal/zabbixapi"
)

const (
	testDeprovisionedGroup = "deprovisioned"
	authenticationGet      = "authentication.get"
	authenticationUpdate   = "authentication.update"
)

// defaultAuthentication is the authentication object of a new Zabbix 7.4 installation with HTTP
// authentication allowed.
func defaultAuthentication() zabbixobject.Object {
	return zabbixobject.Object{
		authenticationTypeField: "0", "passwd_min_length": "8", "passwd_check_rules": "8",
		"http_auth_enabled": "0", "http_login_form": "0", "http_strip_domains": "", "http_case_sensitive": "1",
		ldapAuthEnabledField: "0", "ldap_case_sensitive": "1", ldapUserDirectoryIDField: "0",
		"saml_auth_enabled": "0", "saml_case_sensitive": "1",
		ldapJITStatusField: "0", "saml_jit_status": "0", jitProvisionIntervalField: "1h",
		disabledUserGroupIDField: "0", mfaStatusField: "0", mfaIDField: "0",
	}
}

type authenticationTest struct {
	server     *fakezabbix.Server
	client     client.Client
	reconciler *ZabbixInstanceReconciler
	current    zabbixobject.Object
}

func newAuthenticationTest(
	t *testing.T, authentication *zabbixv1.ZabbixAuthentication, current zabbixobject.Object, objects ...client.Object,
) *authenticationTest {
	t.Helper()
	scheme := runtime.NewScheme()
	if err := corev1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	if err := zabbixv1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	instance := &zabbixv1.ZabbixInstance{
		ObjectMeta: metav1.ObjectMeta{Name: fakezabbix.InstanceName, Namespace: fakezabbix.InstanceNamespace, Generation: 3},
		Spec:       zabbixv1.ZabbixInstanceSpec{Authentication: authentication},
	}
	credentials := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: zabbixapi.OperatorSecretName(fakezabbix.InstanceName), Namespace: fakezabbix.InstanceNamespace},
		Data: map[string][]byte{
			zabbixapi.OperatorAPITokenKey:   []byte("token"),
			zabbixapi.OperatorConfiguredKey: []byte("true"),
		},
	}
	test := &authenticationTest{server: fakezabbix.NewServer(), current: current}
	test.server.Register(zabbixobject.Kind{Method: "userdirectory", IDField: "userdirectoryid", NameField: zabbixobject.NameProperty},
		"bind_password", "idp_certificate", "sp_certificate", "sp_private_key")
	test.server.Register(zabbixobject.Kind{Method: "mfa", IDField: mfaIDField, NameField: zabbixobject.NameProperty})
	// Neither method supports filtering by name.
	test.server.FilterFields("userdirectory", "userdirectoryid", userDirectoryIDPType, provisionStatusField)
	test.server.FilterFields("mfa", mfaIDField, "type")
	test.server.Methods = map[string]func(params any) (any, error){
		authenticationGet: func(any) (any, error) { return maps.Clone(test.current), nil },
		authenticationUpdate: func(params any) (any, error) {
			maps.Copy(test.current, params.(map[string]any))
			return []string{}, nil
		},
	}
	test.client = fake.NewClientBuilder().
		WithScheme(scheme).
		WithStatusSubresource(instance).
		WithObjects(append([]client.Object{instance, credentials}, objects...)...).
		Build()
	resync := 10 * time.Minute
	test.reconciler = &ZabbixInstanceReconciler{
		Client: test.client, Scheme: scheme, DefaultResyncPeriod: &resync, NewCaller: test.server.NewCaller,
	}
	return test
}

// reconcile reconciles the authentication settings and returns the AuthenticationConfigured
// condition.
func (a *authenticationTest) reconcile(t *testing.T) (*metav1.Condition, time.Duration) {
	t.Helper()
	instance := &zabbixv1.ZabbixInstance{}
	key := client.ObjectKey{Name: fakezabbix.InstanceName, Namespace: fakezabbix.InstanceNamespace}
	if err := a.client.Get(context.Background(), key, instance); err != nil {
		t.Fatal(err)
	}
	retry, err := a.reconciler.reconcileAuthentication(context.Background(), instance)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.client.Get(context.Background(), key, instance); err != nil {
		t.Fatal(err)
	}
	return meta.FindStatusCondition(instance.Status.Conditions, AuthenticationConfiguredCondition), retry
}

func (a *authenticationTest) updates() []map[string]any {
	calls := a.server.Calls(authenticationUpdate)
	updates := make([]map[string]any, 0, len(calls))
	for _, call := range calls {
		updates = append(updates, call.Params.(map[string]any))
	}
	return updates
}

func deprovisionedGroup(status zabbixv1.ZabbixAccess, ready bool) *zabbixv1.ZabbixUserGroup {
	group := &zabbixv1.ZabbixUserGroup{Spec: zabbixv1.ZabbixUserGroupSpec{Status: status}}
	if !ready {
		group.Name = testDeprovisionedGroup
		return group
	}
	return fakezabbix.Ready(group, testDeprovisionedGroup, zabbixv1.ZabbixUserGroupTargetStatus{UserGroupID: "17"})
}

func TestReconcileAuthenticationAppliesSpec(t *testing.T) {
	authentication := &zabbixv1.ZabbixAuthentication{
		DefaultAuthentication: zabbixv1.ZabbixAuthenticationLDAP,
		PasswordPolicy: &zabbixv1.ZabbixPasswordPolicy{
			MinLength: 12, RequireMixedCase: true, RequireDigits: true, AvoidEasyToGuess: new(false),
		},
		HTTP: &zabbixv1.ZabbixFrontendHTTPAuthentication{
			LoginForm: zabbixv1.ZabbixLoginFormHTTP, StripDomains: []string{"example.com", "corp"},
		},
		LDAP: &zabbixv1.ZabbixLDAPAuthentication{
			UserDirectory: "Corporate LDAP", CaseSensitive: new(false), Provisioning: true, ProvisionInterval: "2h",
		},
		SAML:                      &zabbixv1.ZabbixSAMLAuthentication{},
		DeprovisionedUserGroupRef: &zabbixv1.ZabbixUserGroupReference{Name: testDeprovisionedGroup},
		MFA:                       &zabbixv1.ZabbixMFAAuthentication{DefaultMethod: "TOTP"},
	}
	test := newAuthenticationTest(t, authentication, defaultAuthentication(),
		deprovisionedGroup(zabbixv1.ZabbixAccessDisabled, true))
	test.server.Add("userdirectory", zabbixobject.Object{"userdirectoryid": "4", zabbixobject.NameProperty: "Corporate LDAP", userDirectoryIDPType: "1"})
	test.server.Add("mfa", zabbixobject.Object{mfaIDField: "9", "name": "TOTP"})

	condition, retry := test.reconcile(t)
	if condition == nil || condition.Status != metav1.ConditionTrue || condition.ObservedGeneration != 3 {
		t.Fatalf("unexpected condition %+v", condition)
	}
	if retry != 10*time.Minute {
		t.Fatalf("retry = %s, want the resync period", retry)
	}
	updates := test.updates()
	if len(updates) != 1 {
		t.Fatalf("got %d updates, want 1", len(updates))
	}
	want := map[string]any{
		authenticationTypeField: "1", "passwd_min_length": "12", "passwd_check_rules": "3",
		"http_auth_enabled": "1", "http_login_form": "1", "http_strip_domains": "example.com,corp", "http_case_sensitive": "1",
		ldapAuthEnabledField: "1", ldapUserDirectoryIDField: "4", "ldap_case_sensitive": "0",
		ldapJITStatusField: "1", jitProvisionIntervalField: "2h",
		"saml_auth_enabled": "1", "saml_case_sensitive": "1", "saml_jit_status": "0",
		disabledUserGroupIDField: "17", mfaStatusField: "1", mfaIDField: "9",
	}
	if !maps.Equal(updates[0], want) {
		t.Fatalf("update = %v, want %v", updates[0], want)
	}

	test.reconcile(t)
	if len(test.updates()) != 1 {
		t.Fatal("unchanged authentication settings were updated")
	}

	test.current["passwd_min_length"] = "6"
	test.reconcile(t)
	if len(test.updates()) != 2 || test.current["passwd_min_length"] != "12" {
		t.Fatal("drift of the authentication settings was not corrected")
	}
}

func TestReconcileAuthenticationResetsDisabledFeatures(t *testing.T) {
	current := defaultAuthentication()
	maps.Copy(current, zabbixobject.Object{
		authenticationTypeField: "1", ldapAuthEnabledField: "1", ldapUserDirectoryIDField: "4", ldapJITStatusField: "1",
		jitProvisionIntervalField: "3h", disabledUserGroupIDField: "17", mfaStatusField: "1", mfaIDField: "9",
	})
	test := newAuthenticationTest(t, &zabbixv1.ZabbixAuthentication{}, current)

	if condition, _ := test.reconcile(t); condition.Status != metav1.ConditionTrue {
		t.Fatalf("unexpected condition %+v", condition)
	}
	updates := test.updates()
	if len(updates) != 1 {
		t.Fatalf("got %d updates, want 1", len(updates))
	}
	for field, value := range map[string]string{
		authenticationTypeField: "0", ldapAuthEnabledField: "0", ldapJITStatusField: "0", mfaStatusField: "0",
	} {
		if updates[0][field] != value {
			t.Fatalf("%s = %v, want %s", field, updates[0][field], value)
		}
	}
	for _, field := range []string{ldapUserDirectoryIDField, jitProvisionIntervalField, disabledUserGroupIDField, mfaIDField} {
		if _, ok := updates[0][field]; ok {
			t.Fatalf("%s of a disabled feature was updated", field)
		}
	}
}

func TestReconcileAuthenticationWithoutHTTPSupport(t *testing.T) {
	current := defaultAuthentication()
	for _, field := range httpAuthenticationFields {
		delete(current, field)
	}
	current["passwd_min_length"] = "6"
	test := newAuthenticationTest(t, &zabbixv1.ZabbixAuthentication{}, current)

	if condition, _ := test.reconcile(t); condition.Status != metav1.ConditionTrue {
		t.Fatalf("unexpected condition %+v", condition)
	}
	updates := test.updates()
	if len(updates) != 1 {
		t.Fatalf("got %d updates, want 1", len(updates))
	}
	for _, field := range httpAuthenticationFields {
		if _, ok := updates[0][field]; ok {
			t.Fatalf("unsupported field %s was updated", field)
		}
	}

	spec := &zabbixv1.ZabbixAuthentication{HTTP: &zabbixv1.ZabbixFrontendHTTPAuthentication{}}
	test = newAuthenticationTest(t, spec, current)
	condition, retry := test.reconcile(t)
	if condition.Reason != authenticationReasonInvalidSpec || retry != missingAuthenticationObjectRetry {
		t.Fatalf("unexpected condition %+v, retry %s", condition, retry)
	}
	if len(test.updates()) != 0 {
		t.Fatal("authentication settings were updated")
	}
}

func TestReconcileAuthenticationNotReady(t *testing.T) {
	provisioning := func() *zabbixv1.ZabbixAuthentication {
		return &zabbixv1.ZabbixAuthentication{
			SAML:                      &zabbixv1.ZabbixSAMLAuthentication{Provisioning: true},
			DeprovisionedUserGroupRef: &zabbixv1.ZabbixUserGroupReference{Name: testDeprovisionedGroup},
		}
	}
	tests := []struct {
		name           string
		authentication *zabbixv1.ZabbixAuthentication
		objects        []client.Object
		reason         string
		retry          time.Duration
	}{
		{
			name:           "missing user group",
			authentication: provisioning(),
			reason:         authenticationReasonDependencyNotReady,
		},
		{
			name:           "user group not ready",
			authentication: provisioning(),
			objects:        []client.Object{deprovisionedGroup(zabbixv1.ZabbixAccessDisabled, false)},
			reason:         authenticationReasonDependencyNotReady,
		},
		{
			name:           "enabled user group",
			authentication: provisioning(),
			objects:        []client.Object{deprovisionedGroup(zabbixv1.ZabbixAccessEnabled, true)},
			reason:         authenticationReasonInvalidSpec,
			retry:          missingAuthenticationObjectRetry,
		},
		{
			name: "missing user directory",
			authentication: &zabbixv1.ZabbixAuthentication{
				LDAP: &zabbixv1.ZabbixLDAPAuthentication{UserDirectory: "Missing"},
			},
			reason: authenticationReasonDependencyNotReady,
			retry:  missingAuthenticationObjectRetry,
		},
		{
			name:           "missing MFA method",
			authentication: &zabbixv1.ZabbixAuthentication{MFA: &zabbixv1.ZabbixMFAAuthentication{DefaultMethod: "Missing"}},
			reason:         authenticationReasonDependencyNotReady,
			retry:          missingAuthenticationObjectRetry,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			test := newAuthenticationTest(t, tt.authentication, defaultAuthentication(), tt.objects...)
			condition, retry := test.reconcile(t)
			if condition == nil || condition.Status != metav1.ConditionFalse || condition.Reason != tt.reason {
				t.Fatalf("unexpected condition %+v", condition)
			}
			if retry != tt.retry {
				t.Fatalf("retry = %s, want %s", retry, tt.retry)
			}
			if len(test.updates()) != 0 {
				t.Fatal("authentication settings were updated")
			}
		})
	}
}

func TestReconcileAuthenticationUnmanaged(t *testing.T) {
	test := newAuthenticationTest(t, nil, defaultAuthentication())
	instance := &zabbixv1.ZabbixInstance{}
	key := client.ObjectKey{Name: fakezabbix.InstanceName, Namespace: fakezabbix.InstanceNamespace}
	if err := test.client.Get(context.Background(), key, instance); err != nil {
		t.Fatal(err)
	}
	meta.SetStatusCondition(&instance.Status.Conditions, metav1.Condition{
		Type: AuthenticationConfiguredCondition, Status: metav1.ConditionTrue, Reason: authenticationReasonConfigured,
	})
	if err := test.client.Status().Update(context.Background(), instance); err != nil {
		t.Fatal(err)
	}

	condition, retry := test.reconcile(t)
	if condition != nil || retry != 0 {
		t.Fatalf("unexpected condition %+v, retry %s", condition, retry)
	}
	if len(test.server.Calls(authenticationGet)) != 0 {
		t.Fatal("unmanaged authentication settings were read")
	}
}
