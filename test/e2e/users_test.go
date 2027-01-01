//go:build e2e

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

package e2e

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixobject"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"golang.org/x/sync/errgroup"
	coreV1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/e2e-framework/klient/k8s"
	"sigs.k8s.io/e2e-framework/pkg/envconf"
	"sigs.k8s.io/e2e-framework/pkg/features"

	zabbixV1 "github.com/andrejshapal/zabbix-operator/api/v1"
)

//go:embed testdata/testGroup.json
var testGroupData []byte

//go:embed testdata/testRole.json
var testRoleData []byte

//go:embed testdata/testUser.json
var testUserData []byte

const (
	userPassword = "l3n9`PNVv(,9aW2"

	zabbixAName     = "zabbix-a"
	zabbixBName     = "zabbix-b"
	testRoleName    = "test"
	testGroupName   = "test"
	userSecretName  = "simple-user-password"
	testUserName    = "simple-user"
	userPasswordKey = "password"
	apiTokenName    = "ci"

	// selectorLabel marks the instances selected by the test resources.
	selectorLabel = "test"
	selected      = "true"
	notSelected   = "false"
)

func testSelector() metav1.LabelSelector {
	return metav1.LabelSelector{MatchLabels: map[string]string{selectorLabel: selected}}
}

// specPatch returns a JSON merge patch of the spec fields.
func specPatch(fields map[string]any) map[string]any {
	return map[string]any{"spec": fields}
}

// Builders return fresh objects on every call, so state written back by Create
// (resourceVersion, uid, ...) never leaks between tests or -count runs.

func newZabbixInstance(name string, labels map[string]string) *zabbixV1.ZabbixInstance {
	return &zabbixV1.ZabbixInstance{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace, Labels: labels},
		Spec: zabbixV1.ZabbixInstanceSpec{
			MySQL: &zabbixV1.ZabbixMySQL{Enabled: true},
		},
	}
}

// Mimics hostgate role
func newTestRole() *zabbixV1.ZabbixRole {
	return &zabbixV1.ZabbixRole{
		ObjectMeta: metav1.ObjectMeta{Name: testRoleName},
		Spec: zabbixV1.ZabbixRoleSpec{
			Name:            testRoleName,
			Type:            zabbixV1.ZabbixUserTypeAdmin,
			ZabbixSyncSpec:  zabbixV1.ZabbixSyncSpec{ZabbixInstanceSelector: testSelector()},
			UIDefaultAccess: zabbixV1.ZabbixAccessDisabled,
			ServicesRead: &zabbixV1.ZabbixRoleServiceAccess{
				Mode: zabbixV1.ZabbixRoleServicesTagged,
			},
			ServicesWrite: &zabbixV1.ZabbixRoleServiceAccess{
				Mode: zabbixV1.ZabbixRoleServicesTagged,
			},
			ModulesDefaultAccess: zabbixV1.ZabbixAccessDisabled,
			APIAccess:            zabbixV1.ZabbixAccessEnabled,
			APIMode:              zabbixV1.ZabbixRoleAPIAllowList,
			APIMethods: []string{
				// "apiinfo.version" Enabled by default
				// "user.login"      Enabled by default
				// "user.checkAuthentication" Enabled by default
				"user.get", // to test token
				"user.logout",
				"history.get",
				"host.get",
				"host.create",
				"host.update",
				// "host.massupdate", removed in zabbix 8
				"host.delete",
				"hostgroup.get",
				"item.get",
				"proxy.get",
				"proxygroup.get",
				"template.get",
				"configuration.import",
				"configuration.export",
				"event.acknowledge",
				"event.get",
				"problem.get",
			},
			Actions: []zabbixV1.ZabbixRoleRule{
				{Name: "edit_dashboards", Access: zabbixV1.ZabbixAccessDisabled},
				{Name: "edit_maps", Access: zabbixV1.ZabbixAccessDisabled},
				{Name: "add_problem_comments", Access: zabbixV1.ZabbixAccessEnabled},
				{Name: "change_severity", Access: zabbixV1.ZabbixAccessDisabled},
				{Name: "acknowledge_problems", Access: zabbixV1.ZabbixAccessEnabled},
				{Name: "close_problems", Access: zabbixV1.ZabbixAccessEnabled},
				{Name: "execute_scripts", Access: zabbixV1.ZabbixAccessDisabled},
				{Name: "manage_api_tokens", Access: zabbixV1.ZabbixAccessDisabled},
			},
			ActionsDefaultAccess: zabbixV1.ZabbixAccessDisabled,
			UI: []zabbixV1.ZabbixRoleRule{
				{Name: "monitoring.dashboard", Access: zabbixV1.ZabbixAccessEnabled},
				{Name: "monitoring.problems", Access: zabbixV1.ZabbixAccessDisabled},
				{Name: "monitoring.hosts", Access: zabbixV1.ZabbixAccessDisabled},
				{Name: "monitoring.latest_data", Access: zabbixV1.ZabbixAccessDisabled},
				{Name: "monitoring.maps", Access: zabbixV1.ZabbixAccessDisabled},
				{Name: "services.services", Access: zabbixV1.ZabbixAccessDisabled},
				{Name: "services.sla", Access: zabbixV1.ZabbixAccessDisabled},
				{Name: "services.sla_report", Access: zabbixV1.ZabbixAccessDisabled},
				{Name: "inventory.overview", Access: zabbixV1.ZabbixAccessDisabled},
				{Name: "inventory.hosts", Access: zabbixV1.ZabbixAccessDisabled},
				{Name: "reports.top_triggers", Access: zabbixV1.ZabbixAccessDisabled},
				{Name: "reports.availability_report", Access: zabbixV1.ZabbixAccessDisabled},
				{Name: "monitoring.discovery", Access: zabbixV1.ZabbixAccessDisabled},
				{Name: "reports.scheduled_reports", Access: zabbixV1.ZabbixAccessDisabled},
				{Name: "reports.notifications", Access: zabbixV1.ZabbixAccessDisabled},
				{Name: "configuration.host_groups", Access: zabbixV1.ZabbixAccessDisabled},
				{Name: "configuration.templates", Access: zabbixV1.ZabbixAccessDisabled},
				{Name: "configuration.hosts", Access: zabbixV1.ZabbixAccessDisabled},
				{Name: "configuration.maintenance", Access: zabbixV1.ZabbixAccessDisabled},
				{Name: "configuration.trigger_actions", Access: zabbixV1.ZabbixAccessDisabled},
				{Name: "configuration.service_actions", Access: zabbixV1.ZabbixAccessDisabled},
				{Name: "configuration.discovery_actions", Access: zabbixV1.ZabbixAccessDisabled},
				{Name: "configuration.autoregistration_actions", Access: zabbixV1.ZabbixAccessDisabled},
				{Name: "configuration.internal_actions", Access: zabbixV1.ZabbixAccessDisabled},
				{Name: "configuration.discovery", Access: zabbixV1.ZabbixAccessDisabled},
			},
		},
	}
}

func newTestGroup() *zabbixV1.ZabbixUserGroup {
	return &zabbixV1.ZabbixUserGroup{
		ObjectMeta: metav1.ObjectMeta{Name: testGroupName},
		Spec: zabbixV1.ZabbixUserGroupSpec{
			Name:           testGroupName,
			ZabbixSyncSpec: zabbixV1.ZabbixSyncSpec{ZabbixInstanceSelector: testSelector()},
			GUIAccess:      zabbixV1.ZabbixGUIAccessInternal,
		},
	}
}

func newUserSecret() *coreV1.Secret {
	return &coreV1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: userSecretName, Namespace: operatorNamespace},
		StringData: map[string]string{userPasswordKey: userPassword},
	}
}

// Mimics hostgate user
func newTestUser() *zabbixV1.ZabbixUser {
	return &zabbixV1.ZabbixUser{
		ObjectMeta: metav1.ObjectMeta{Name: testUserName},
		Spec: zabbixV1.ZabbixUserSpec{
			ZabbixSyncSpec: zabbixV1.ZabbixSyncSpec{ZabbixInstanceSelector: testSelector()},
			Username:       testUserName,
			Name:           testUserName,
			Surname:        testUserName,
			Lang:           "en_GB",
			Theme:          "blue-theme",
			AutoLogin:      false,
			AutoLogout:     "0",
			Refresh:        "30",
			RowsPerPage:    200,
			URL:            "",
			PasswordFrom: &zabbixV1.ZabbixSecretValueSource{
				SecretKeyRef: zabbixV1.ZabbixSecretKeySelector{Name: userSecretName, Key: userPasswordKey},
			},
			RoleRef:       zabbixV1.ZabbixRoleReference{Name: testRoleName},
			UserGroupRefs: []zabbixV1.ZabbixUserGroupReference{{Name: testGroupName}},
		},
	}
}

// apiTokenSecretName is the name of the Secret with the API tokens of a user in an instance.
func apiTokenSecretName(z *zabbixV1.ZabbixInstance, user *zabbixV1.ZabbixUser) string {
	return z.Name + "-" + user.Name + "-api-tokens"
}

func selectBoth() map[string]any {
	return specPatch(map[string]any{"zabbixInstanceSelector": map[string]any{
		"matchLabels": nil,
		"matchExpressions": []metav1.LabelSelectorRequirement{{
			Key: selectorLabel, Operator: metav1.LabelSelectorOpIn, Values: []string{selected, notSelected},
		}},
	}})
}

func TestUser(t *testing.T) {
	var (
		zabbixA    = newZabbixInstance(zabbixAName, map[string]string{selectorLabel: selected})
		zabbixB    = newZabbixInstance(zabbixBName, map[string]string{selectorLabel: notSelected})
		testRole   = newTestRole()
		testGroup  = newTestGroup()
		userSecret = newUserSecret()
		testUser   = newTestUser()
		// apiToken is generated by the operator in one step and asserted to be revoked in the next.
		apiToken string
	)

	feature := features.New("User Controller").WithLabel("controller", "user")

	feature.Setup(func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
		r := cfg.Client().Resources()
		g, gctx := errgroup.WithContext(ctx)
		for _, z := range []*zabbixV1.ZabbixInstance{zabbixA, zabbixB} {
			g.Go(func() error { return createAndWaitReady(gctx, r, z, 5*time.Minute) })
		}
		if err := g.Wait(); err != nil {
			t.Fatal(err)
		}
		return ctx
	})

	feature.Assess("Role, user group, password Secret and user are created",
		func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
			r := cfg.Client().Resources()
			// Create is synchronous for a Secret; there is nothing to wait for.
			if err := r.Create(ctx, userSecret); err != nil {
				t.Fatalf("create Secret %s: %v", userSecret.Name, err)
			}
			for _, obj := range []k8s.Object{testGroup, testRole, testUser} {
				if err := createAndWaitReady(ctx, r, obj, 2*time.Minute); err != nil {
					t.Fatal(err)
				}
			}
			return ctx
		})

	feature.Assess("Login to ZabbixA succeeds",
		func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
			expectLogin(ctx, t, cfg, zabbixA, testUserName, userPassword)
			return ctx
		})

	feature.Assess("Login to ZabbixB fails",
		func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
			expectLoginRejected(ctx, t, cfg, zabbixB, testUserName, userPassword)
			return ctx
		})

	feature.Assess("ZabbixB links the user and login succeeds",
		func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
			// The role and the user group must exist in ZabbixB before the user can be created there.
			for _, obj := range []k8s.Object{testRole, testGroup, testUser} {
				mergePatchAndWaitReady(ctx, t, cfg.Client().Resources(), obj, selectBoth())
			}
			expectLogin(ctx, t, cfg, zabbixB, testUserName, userPassword)
			return ctx
		})

	feature.Assess("Adding an API token in ZabbixB grants API access",
		func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
			r := cfg.Client().Resources()
			mergePatchAndWaitReady(ctx, t, r, testUser, specPatch(map[string]any{
				"apiTokens": []map[string]any{{zabbixobject.NameProperty: apiTokenName, "description": "e2e token"}},
			}))
			var secret coreV1.Secret
			if err := r.Get(ctx, apiTokenSecretName(zabbixB, testUser), zabbixB.Namespace, &secret); err != nil {
				t.Fatalf("get API token Secret: %v", err)
			}
			if apiToken = string(secret.Data[apiTokenName]); apiToken == "" {
				t.Fatalf("API token Secret %s has no value for token %q", secret.Name, apiTokenName)
			}
			expectTokenAccepted(ctx, t, cfg, zabbixB, apiToken)
			return ctx
		})

	feature.Assess("Removing the API token revokes API access",
		func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
			mergePatchAndWaitReady(ctx, t, cfg.Client().Resources(), testUser,
				specPatch(map[string]any{"apiTokens": []any{}}))
			expectTokenRejected(ctx, t, cfg, zabbixB, apiToken)
			return ctx
		})

	feature.Assess("Deselecting ZabbixB unlinks the user and login fails",
		func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
			mergePatchAndWaitReady(ctx, t, cfg.Client().Resources(), testUser,
				// matchExpressions must be nulled explicitly: a merge patch keeps omitted fields.
				specPatch(map[string]any{"zabbixInstanceSelector": map[string]any{
					"matchLabels": testSelector().MatchLabels, "matchExpressions": nil,
				}}))
			expectLoginRejected(ctx, t, cfg, zabbixB, testUserName, userPassword)
			return ctx
		})

	feature.Assess("User Group configuration is as expected",
		func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
			client := ZabbixClientWithOperatorTokenFromSecret(ctx, t, cfg, zabbixA)

			var result []json.RawMessage
			params := map[string]any{
				zabbixobject.OutputProperty: zabbixobject.Extend,
				zabbixobject.FilterProperty: map[string]any{zabbixobject.NameProperty: testGroupName},
			}
			err := client.Call(ctx, "usergroup.get", params, &result)
			if err != nil {
				t.Fatalf("Failed to get User Group %s: %s", testGroupName, err)
			}
			if len(result) != 1 {
				t.Fatalf("Expected 1 User Group %s, got %d", testGroupName, len(result))
			}

			if diff := cmp.Diff(decodeNoID(t, []string{"usrgrpid"}, testGroupData),
				decodeNoID(t, []string{"usrgrpid"}, result[0]),
				cmpopts.SortSlices(func(a, b any) bool {
					return fmt.Sprint(a) < fmt.Sprint(b) // slices inside json need to sort as Zabbix return them in random order
				}),
			); diff != "" {
				t.Errorf("Response mismatch (-want +got):\n%s", diff)
			}
			return ctx
		})

	feature.Assess("User Role configuration is as expected",
		func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
			client := ZabbixClientWithOperatorTokenFromSecret(ctx, t, cfg, zabbixA)
			var result []json.RawMessage
			params := map[string]any{
				zabbixobject.OutputProperty: zabbixobject.Extend,
				"selectRules":               zabbixobject.Extend,
				zabbixobject.FilterProperty: map[string]any{zabbixobject.NameProperty: testRoleName},
			}
			err := client.Call(ctx, "role.get", params, &result)
			if err != nil {
				t.Fatalf("Failed to get User Role %s: %s", testRoleName, err)
			}
			if len(result) != 1 {
				t.Fatalf("Expected 1 User Role %s, got %d", testRoleName, len(result))
			}

			if diff := cmp.Diff(decodeNoID(t, []string{zabbixobject.RoleIDProperty, "modules"}, testRoleData),
				decodeNoID(t, []string{zabbixobject.RoleIDProperty, "modules"}, result[0]),
				cmpopts.SortSlices(func(a, b any) bool {
					return fmt.Sprint(a) < fmt.Sprint(b) // slices inside json need to sort as Zabbix return them in random order
				}),
			); diff != "" {
				t.Errorf("Response mismatch (-want +got):\n%s", diff)
			}
			return ctx
		})

	feature.Assess("User configuration is as expected",
		func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
			client := ZabbixClientWithOperatorTokenFromSecret(ctx, t, cfg, zabbixA)

			var result []json.RawMessage
			params := map[string]any{
				zabbixobject.OutputProperty: zabbixobject.Extend,
				zabbixobject.FilterProperty: map[string]any{zabbixobject.NameProperty: testUserName},
			}
			err := client.Call(ctx, "user.get", params, &result)
			if err != nil {
				t.Fatalf("Failed to get User %s: %s", testUserName, err)
			}
			if len(result) != 1 {
				t.Fatalf("Expected 1 User %s, got %d", testUserName, len(result))
			}

			if diff := cmp.Diff(decodeNoID(t, []string{"userid", zabbixobject.RoleIDProperty}, testUserData),
				decodeNoID(t, []string{"userid", zabbixobject.RoleIDProperty}, result[0]),
				cmpopts.SortSlices(func(a, b any) bool {
					return fmt.Sprint(a) < fmt.Sprint(b) // slices inside json need to sort as Zabbix return them in random order
				}),
			); diff != "" {
				t.Errorf("Response mismatch (-want +got):\n%s", diff)
			}
			return ctx
		})

	feature.Assess("Deleting the user removes it from ZabbixA",
		func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
			deleteAndWait(ctx, t, cfg.Client().Resources(), testUser)
			expectLoginRejected(ctx, t, cfg, zabbixA, testUserName, userPassword)
			return ctx
		})

	feature.Teardown(func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
		// Dependents first, then what they reference, Zabbix instances last.
		deleteAndWait(ctx, t, cfg.Client().Resources(),
			testUser, testGroup, testRole, userSecret, zabbixA, zabbixB)
		return ctx
	})

	testEnv.Test(t, feature.Feature())
}
