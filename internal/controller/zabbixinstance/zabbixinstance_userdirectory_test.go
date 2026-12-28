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
	"slices"
	"strings"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixobject"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixobject/fakezabbix"
)

const (
	testLDAPDirectory   = "corp"
	testLDAPSecret      = "ldap"
	testPasswordKey     = "password"
	testLDAPHost        = "ldap.example.com"
	testLDAPBaseDN      = "dc=example,dc=com"
	testLDAPSearchAttr  = "uid"
	manualDirectoryName = "manual"
	ldapHostField       = "host"
	testRole            = "admin"
	testProvisionGroup  = "ops"
	userDirectoryMethod = "userdirectory"
)

func testLDAPUserDirectory() zabbixv1.ZabbixLDAPUserDirectory {
	return zabbixv1.ZabbixLDAPUserDirectory{
		Name: testLDAPDirectory, Host: testLDAPHost, BaseDN: testLDAPBaseDN, SearchAttribute: testLDAPSearchAttr,
		BindDN: "cn=zabbix,dc=example,dc=com",
		BindPasswordSecretKeyRef: &corev1.SecretKeySelector{
			LocalObjectReference: corev1.LocalObjectReference{Name: testLDAPSecret}, Key: testPasswordKey,
		},
	}
}

func testLDAPAuthentication(directories ...zabbixv1.ZabbixLDAPUserDirectory) *zabbixv1.ZabbixAuthentication {
	return &zabbixv1.ZabbixAuthentication{LDAP: &zabbixv1.ZabbixLDAPAuthentication{
		UserDirectory: testLDAPDirectory, UserDirectories: directories,
	}}
}

func testInstanceSecret(name, key, value string) *corev1.Secret {
	return &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: fakezabbix.InstanceNamespace},
		Data:       map[string][]byte{key: []byte(value)},
	}
}

func testProvisioning() *zabbixv1.ZabbixLDAPProvisioning {
	return &zabbixv1.ZabbixLDAPProvisioning{
		ZabbixProvisioningMapping: zabbixv1.ZabbixProvisioningMapping{Groups: []zabbixv1.ZabbixProvisionGroup{{
			Name: "zabbix-admins", RoleRef: zabbixv1.ZabbixRoleReference{Name: testRole},
			UserGroupRefs: []zabbixv1.ZabbixUserGroupReference{{Name: testProvisionGroup}},
		}}},
		GroupBaseDN: "ou=groups,dc=example,dc=com", GroupName: "cn", GroupMember: "member",
	}
}

func (a *authenticationTest) instance(t *testing.T) *zabbixv1.ZabbixInstance {
	t.Helper()
	instance := &zabbixv1.ZabbixInstance{}
	key := client.ObjectKey{Name: fakezabbix.InstanceName, Namespace: fakezabbix.InstanceNamespace}
	if err := a.client.Get(context.Background(), key, instance); err != nil {
		t.Fatal(err)
	}
	return instance
}

func (a *authenticationTest) setAuthentication(t *testing.T, authentication *zabbixv1.ZabbixAuthentication) {
	t.Helper()
	instance := a.instance(t)
	instance.Spec.Authentication = authentication
	if err := a.client.Update(context.Background(), instance); err != nil {
		t.Fatal(err)
	}
}

func expectCondition(t *testing.T, condition *metav1.Condition, status metav1.ConditionStatus, reason string) {
	t.Helper()
	if condition == nil || condition.Status != status || condition.Reason != reason {
		t.Fatalf("got condition %+v, want status %s reason %s", condition, status, reason)
	}
}

func TestUserDirectoryIsCreatedBeforeAuthentication(t *testing.T) {
	test := newAuthenticationTest(t, testLDAPAuthentication(testLDAPUserDirectory()), defaultAuthentication(),
		testInstanceSecret(testLDAPSecret, testPasswordKey, "s3cret"))

	condition, _ := test.reconcile(t)
	expectCondition(t, condition, metav1.ConditionTrue, authenticationReasonConfigured)

	created := test.server.Created(t, userDirectoryMethod)
	for field, want := range map[string]string{
		userDirectoryIDPType: "1", zabbixobject.NameProperty: testLDAPDirectory, ldapHostField: testLDAPHost, "port": "389",
		"base_dn": testLDAPBaseDN, "search_attribute": "uid", "bind_password": "s3cret", provisionStatusField: "0",
	} {
		if got := zabbixobject.String(created[field]); got != want {
			t.Errorf("created %s = %q, want %q", field, got, want)
		}
	}
	directories := test.server.Objects(userDirectoryMethod)
	if len(directories) != 1 {
		t.Fatalf("got user directories %v, want one", directories)
	}
	id := zabbixobject.String(directories[0][userDirectoryIDField])
	if got := zabbixobject.String(test.current[ldapUserDirectoryIDField]); got != id {
		t.Errorf("default LDAP user directory is %q, want the created %q", got, id)
	}
	status := test.instance(t).Status.LDAPUserDirectories
	if len(status) != 1 || status[0].Name != testLDAPDirectory || status[0].UserDirectoryID != id ||
		status[0].SecretChecksum == "" {
		t.Fatalf("unexpected user directory status %+v", status)
	}
	if strings.Contains(status[0].SecretChecksum, "s3cret") {
		t.Fatal("the status must not contain the bind password")
	}

	writes := test.server.Writes()
	condition, _ = test.reconcile(t)
	expectCondition(t, condition, metav1.ConditionTrue, authenticationReasonConfigured)
	if got := test.server.Writes(); got != writes {
		t.Fatalf("unchanged user directory caused %d writes", got-writes)
	}
}

func TestUserDirectoryDoesNotAdoptPreexistingDirectory(t *testing.T) {
	test := newAuthenticationTest(t, testLDAPAuthentication(testLDAPUserDirectory()), defaultAuthentication(),
		testInstanceSecret(testLDAPSecret, testPasswordKey, "s3cret"))
	test.server.Add(userDirectoryMethod, zabbixobject.Object{
		zabbixobject.NameProperty: testLDAPDirectory, userDirectoryIDPType: "1", ldapHostField: "external.example.com",
	})

	if _, err := test.reconciler.reconcileAuthentication(context.Background(), test.instance(t)); err == nil ||
		!strings.Contains(err.Error(), "not managed by this ZabbixInstance") {
		t.Fatalf("got error %v, want pre-existing directory ownership conflict", err)
	}
	if len(test.server.Calls(userDirectoryMethod+".update")) != 0 || len(test.server.Calls(userDirectoryMethod+".delete")) != 0 {
		t.Fatal("operator modified or deleted the pre-existing user directory")
	}
}

// userdirectory.get can only search names by substring, so directories whose names merely
// contain the desired name must neither conflict with nor be used as the managed directory.
func TestUserDirectoryIgnoresSimilarlyNamedDirectory(t *testing.T) {
	test := newAuthenticationTest(t, testLDAPAuthentication(testLDAPUserDirectory()), defaultAuthentication(),
		testInstanceSecret(testLDAPSecret, testPasswordKey, "s3cret"))
	similarID := test.server.Add(userDirectoryMethod, zabbixobject.Object{
		zabbixobject.NameProperty: testLDAPDirectory + " backup", userDirectoryIDPType: "1", ldapHostField: "external.example.com",
	})

	condition, _ := test.reconcile(t)
	expectCondition(t, condition, metav1.ConditionTrue, authenticationReasonConfigured)

	created := test.server.Created(t, userDirectoryMethod)
	if got := zabbixobject.String(created[zabbixobject.NameProperty]); got != testLDAPDirectory {
		t.Fatalf("created user directory %q, want %q", got, testLDAPDirectory)
	}
	updates := test.updates()
	if got := zabbixobject.String(updates[len(updates)-1][ldapUserDirectoryIDField]); got == similarID {
		t.Fatalf("authentication uses the similarly named user directory %s", similarID)
	}
}

func TestUserDirectoryBindPasswordIsWrittenWhenItChanges(t *testing.T) {
	secret := testInstanceSecret(testLDAPSecret, testPasswordKey, "s3cret")
	test := newAuthenticationTest(t, testLDAPAuthentication(testLDAPUserDirectory()), defaultAuthentication(), secret)
	test.reconcile(t)

	secret = &corev1.Secret{}
	key := client.ObjectKey{Name: testLDAPSecret, Namespace: fakezabbix.InstanceNamespace}
	if err := test.client.Get(context.Background(), key, secret); err != nil {
		t.Fatal(err)
	}
	secret.Data[testPasswordKey] = []byte("rotated")
	if err := test.client.Update(context.Background(), secret); err != nil {
		t.Fatal(err)
	}
	condition, _ := test.reconcile(t)
	expectCondition(t, condition, metav1.ConditionTrue, authenticationReasonConfigured)

	updates := test.server.Calls(userDirectoryMethod + ".update")
	if len(updates) != 1 {
		t.Fatalf("got %d user directory updates, want 1", len(updates))
	}
	if got := updates[0].Params.([]any)[0].(map[string]any)["bind_password"]; got != "rotated" {
		t.Fatalf("updated bind_password = %v, want the rotated password", got)
	}
}

func TestUserDirectoryWaitsForSecret(t *testing.T) {
	test := newAuthenticationTest(t, testLDAPAuthentication(testLDAPUserDirectory()), defaultAuthentication())

	condition, _ := test.reconcile(t)
	expectCondition(t, condition, metav1.ConditionFalse, authenticationReasonDependencyNotReady)
	if !strings.Contains(condition.Message, "Secret monitoring/ldap does not exist") {
		t.Errorf("unexpected message %q", condition.Message)
	}
	if writes := test.server.Writes(); writes != 0 {
		t.Fatalf("got %d writes, want none before the Secret exists", writes)
	}
}

func TestUserDirectoryRemovedFromSpecIsDeleted(t *testing.T) {
	test := newAuthenticationTest(t, testLDAPAuthentication(testLDAPUserDirectory()), defaultAuthentication(),
		testInstanceSecret(testLDAPSecret, testPasswordKey, "s3cret"))
	manualID := test.server.Add(userDirectoryMethod, zabbixobject.Object{zabbixobject.NameProperty: manualDirectoryName, userDirectoryIDPType: "1"})
	test.reconcile(t)

	// Switch the default to the user directory created outside the operator and drop the managed one.
	test.setAuthentication(t, &zabbixv1.ZabbixAuthentication{
		LDAP: &zabbixv1.ZabbixLDAPAuthentication{UserDirectory: manualDirectoryName},
	})
	condition, _ := test.reconcile(t)
	expectCondition(t, condition, metav1.ConditionTrue, authenticationReasonConfigured)

	directories := test.server.Objects(userDirectoryMethod)
	if len(directories) != 1 || zabbixobject.String(directories[0][userDirectoryIDField]) != manualID {
		t.Fatalf("got user directories %v, want only the unmanaged one", directories)
	}
	if got := zabbixobject.String(test.current[ldapUserDirectoryIDField]); got != manualID {
		t.Errorf("default LDAP user directory is %q, want %q", got, manualID)
	}
	if status := test.instance(t).Status.LDAPUserDirectories; len(status) != 0 {
		t.Errorf("deleted user directory is still recorded: %+v", status)
	}
}

func TestUserDirectoryRemovalWaitsForUserGroupReference(t *testing.T) {
	directory := testLDAPUserDirectory()
	group := &zabbixv1.ZabbixUserGroup{Spec: zabbixv1.ZabbixUserGroupSpec{
		GUIAccess: zabbixv1.ZabbixGUIAccessLDAP, UserDirectoryName: testLDAPDirectory,
	}}
	test := newAuthenticationTest(t, testLDAPAuthentication(directory), defaultAuthentication(),
		testInstanceSecret(testLDAPSecret, testPasswordKey, "s3cret"), group)
	manualID := test.server.Add(userDirectoryMethod, zabbixobject.Object{zabbixobject.NameProperty: manualDirectoryName, userDirectoryIDPType: "1"})
	test.reconcile(t)
	test.setAuthentication(t, &zabbixv1.ZabbixAuthentication{LDAP: &zabbixv1.ZabbixLDAPAuthentication{
		UserDirectory: manualDirectoryName,
	}})

	condition, _ := test.reconcile(t)
	expectCondition(t, condition, metav1.ConditionTrue, authenticationReasonConfigured)
	if len(test.server.Objects(userDirectoryMethod)) != 2 {
		t.Fatal("managed LDAP user directory was deleted while a ZabbixUserGroup still references it")
	}
	if got := test.instance(t).Status.LDAPUserDirectories; len(got) != 1 || got[0].Name != testLDAPDirectory {
		t.Fatalf("referenced directory should stay recorded in status, got %+v", got)
	}

	if err := test.client.Delete(context.Background(), group); err != nil {
		t.Fatal(err)
	}
	condition, _ = test.reconcile(t)
	expectCondition(t, condition, metav1.ConditionTrue, authenticationReasonConfigured)
	directories := test.server.Objects(userDirectoryMethod)
	if len(directories) != 1 || zabbixobject.String(directories[0][userDirectoryIDField]) != manualID {
		t.Fatalf("got user directories %v, want only the unmanaged LDAP directory", directories)
	}
}

func TestDisablingLDAPDeletesManagedDirectories(t *testing.T) {
	test := newAuthenticationTest(t, testLDAPAuthentication(testLDAPUserDirectory()), defaultAuthentication(),
		testInstanceSecret(testLDAPSecret, testPasswordKey, "s3cret"))
	test.reconcile(t)
	if len(test.server.Objects(userDirectoryMethod)) != 1 {
		t.Fatal("test setup did not create the managed LDAP directory")
	}
	test.setAuthentication(t, &zabbixv1.ZabbixAuthentication{})
	if _, err := test.reconciler.reconcileAuthentication(context.Background(), test.instance(t)); err != nil {
		t.Fatal(err)
	}
	if len(test.server.Objects(userDirectoryMethod)) != 0 {
		t.Fatalf("managed user directories remain after disabling authentication: %v; deletes=%v; status=%+v",
			test.server.Objects(userDirectoryMethod), test.server.Calls(userDirectoryMethod+".delete"), test.instance(t).Status)
	}
	instance := test.instance(t)
	if len(instance.Status.LDAPUserDirectories) != 0 || instance.Status.SAMLUserDirectory != nil {
		t.Fatalf("managed directories remain in status after deletion: %+v", instance.Status)
	}
}

func TestUserDirectoryProvisioningWaitsForDependencies(t *testing.T) {
	directory := testLDAPUserDirectory()
	directory.Provisioning = testProvisioning()
	test := newAuthenticationTest(t, testLDAPAuthentication(directory), defaultAuthentication(),
		testInstanceSecret(testLDAPSecret, testPasswordKey, "s3cret"))

	condition, _ := test.reconcile(t)
	expectCondition(t, condition, metav1.ConditionFalse, authenticationReasonDependencyNotReady)
	if !strings.Contains(condition.Message, `ZabbixRole "admin" does not exist`) {
		t.Errorf("unexpected message %q", condition.Message)
	}
	// The user directory exists without provisioning, so that authentication and user groups
	// referring to it can already be configured.
	created := test.server.Created(t, userDirectoryMethod)
	if got := zabbixobject.String(created[provisionStatusField]); got != "0" {
		t.Errorf("created provision_status = %q, want 0", got)
	}
	if got := zabbixobject.String(test.current[ldapAuthEnabledField]); got != "1" {
		t.Errorf("LDAP authentication was not enabled while provisioning waits")
	}
}

func TestUserDirectoryProvisioningMapsResources(t *testing.T) {
	directory := testLDAPUserDirectory()
	directory.Provisioning = testProvisioning()
	test := newAuthenticationTest(t, testLDAPAuthentication(directory), defaultAuthentication(),
		testInstanceSecret(testLDAPSecret, testPasswordKey, "s3cret"),
		fakezabbix.Ready(&zabbixv1.ZabbixRole{}, testRole, zabbixv1.ZabbixRoleTargetStatus{RoleID: "7"}),
		fakezabbix.Ready(&zabbixv1.ZabbixUserGroup{}, testProvisionGroup, zabbixv1.ZabbixUserGroupTargetStatus{UserGroupID: "9"}))

	condition, _ := test.reconcile(t)
	expectCondition(t, condition, metav1.ConditionTrue, authenticationReasonConfigured)

	created := test.server.Created(t, userDirectoryMethod)
	if got := zabbixobject.String(created[provisionStatusField]); got != "1" {
		t.Errorf("created provision_status = %q, want 1", got)
	}
	want := []any{map[string]any{"name": "zabbix-admins", "roleid": "7", "user_groups": []any{map[string]any{"usrgrpid": "9"}}}}
	if !zabbixobject.Matches(want, created["provision_groups"]) {
		t.Errorf("created provision_groups = %v, want %v", created["provision_groups"], want)
	}
	if got := zabbixobject.String(created["group_basedn"]); got != "ou=groups,dc=example,dc=com" {
		t.Errorf("created group_basedn = %q", got)
	}
}

func TestUserDirectoryProvisioningIsKeptWhileDependenciesAreNotReady(t *testing.T) {
	directory := testLDAPUserDirectory()
	directory.Provisioning = testProvisioning()
	test := newAuthenticationTest(t, testLDAPAuthentication(directory), defaultAuthentication(),
		testInstanceSecret(testLDAPSecret, testPasswordKey, "s3cret"))
	// The user directory was provisioned before, e.g. while the role was ready.
	id := test.server.Add(userDirectoryMethod, zabbixobject.Object{
		zabbixobject.NameProperty: testLDAPDirectory, userDirectoryIDPType: "1", ldapHostField: testLDAPHost, "port": "389",
		"base_dn": testLDAPBaseDN, "search_attribute": testLDAPSearchAttr, "bind_dn": "cn=zabbix,dc=example,dc=com",
		"start_tls": "0", provisionStatusField: "1",
	})
	instance := test.instance(t)
	instance.Status.LDAPUserDirectories = []zabbixv1.ZabbixUserDirectoryStatus{{
		Name: testLDAPDirectory, UserDirectoryID: id,
	}}
	if err := test.client.Status().Update(context.Background(), instance); err != nil {
		t.Fatal(err)
	}

	condition, _ := test.reconcile(t)
	expectCondition(t, condition, metav1.ConditionFalse, authenticationReasonDependencyNotReady)
	for _, call := range test.server.Calls(userDirectoryMethod + ".update") {
		if _, ok := call.Params.([]any)[0].(map[string]any)[provisionStatusField]; ok {
			t.Fatalf("provisioning was changed while its dependencies are not ready: %v", call.Params)
		}
	}
	if got := zabbixobject.String(test.server.Objects(userDirectoryMethod)[0][provisionStatusField]); got != "1" {
		t.Fatalf("provision_status = %q, want it to stay 1", got)
	}
}

func TestSAMLUserDirectory(t *testing.T) {
	authentication := &zabbixv1.ZabbixAuthentication{SAML: &zabbixv1.ZabbixSAMLAuthentication{
		UserDirectory: &zabbixv1.ZabbixSAMLUserDirectory{
			IDPEntityID: "https://idp.example.com", SSOURL: "https://idp.example.com/sso",
			UsernameAttribute: "uid", SPEntityID: "zabbix", SignAssertions: true,
			IDPCertificateSecretKeyRef: &corev1.SecretKeySelector{
				LocalObjectReference: corev1.LocalObjectReference{Name: "saml"}, Key: "idp.crt",
			},
		},
	}}
	test := newAuthenticationTest(t, authentication, defaultAuthentication(),
		testInstanceSecret("saml", "idp.crt", "-----BEGIN CERTIFICATE-----"))
	ldapID := test.server.Add(userDirectoryMethod, zabbixobject.Object{zabbixobject.NameProperty: manualDirectoryName, userDirectoryIDPType: "1"})

	condition, _ := test.reconcile(t)
	expectCondition(t, condition, metav1.ConditionTrue, authenticationReasonConfigured)
	created := test.server.Created(t, userDirectoryMethod)
	for field, want := range map[string]string{
		"idp_type": "2", "idp_entityid": "https://idp.example.com", "sign_assertions": "1",
		"idp_certificate": "-----BEGIN CERTIFICATE-----",
	} {
		if got := zabbixobject.String(created[field]); got != want {
			t.Errorf("created %s = %q, want %q", field, got, want)
		}
	}
	if _, ok := created["name"]; ok {
		t.Error("the SAML user directory must not be named")
	}
	if got := zabbixobject.String(test.current["saml_auth_enabled"]); got != "1" {
		t.Errorf("SAML authentication was not enabled")
	}
	if test.instance(t).Status.SAMLUserDirectory == nil {
		t.Fatal("the SAML user directory is not recorded")
	}

	test.setAuthentication(t, &zabbixv1.ZabbixAuthentication{})
	condition, _ = test.reconcile(t)
	expectCondition(t, condition, metav1.ConditionTrue, authenticationReasonConfigured)
	directories := test.server.Objects(userDirectoryMethod)
	if len(directories) != 1 || zabbixobject.String(directories[0][userDirectoryIDField]) != ldapID {
		t.Fatalf("got user directories %v, want only the unmanaged LDAP one", directories)
	}
	if test.instance(t).Status.SAMLUserDirectory != nil {
		t.Error("the deleted SAML user directory is still recorded")
	}
}

func TestAuthenticationReferences(t *testing.T) {
	directory := testLDAPUserDirectory()
	directory.Provisioning = testProvisioning()
	directory.Provisioning.Media = []zabbixv1.ZabbixProvisionMedia{{
		Name: "Email", MediaTypeRef: zabbixv1.ZabbixMediaTypeReference{Name: "email"}, Attribute: "mail",
	}}
	authentication := testLDAPAuthentication(directory)
	authentication.DeprovisionedUserGroupRef = &zabbixv1.ZabbixUserGroupReference{Name: testProvisionGroup}

	got := authenticationReferences(authentication)
	slices.Sort(got)
	want := []string{"LDAPUserDirectory/corp", "ZabbixMediaType/email", "ZabbixRole/admin", "ZabbixUserGroup/ops"}
	if !slices.Equal(got, want) {
		t.Fatalf("got references %v, want %v", got, want)
	}
}
