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
	"testing"
	"time"

	"golang.org/x/sync/errgroup"
	coreV1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/e2e-framework/klient/k8s"
	"sigs.k8s.io/e2e-framework/pkg/envconf"
	"sigs.k8s.io/e2e-framework/pkg/features"

	zabbixV1 "github.com/andrejshapal/zabbix-operator/api/v1"
)

const (
	ldapUserName       = "test@zabbix.local"
	ldapUserPassword   = "password"
	ldapSecretName     = "ldap-secret"
	ldapPasswordKey    = "password"
	ldapPassword       = "data"
	deprovisionedGroup = "deprovisioned"
)

func newDeprovisionedGroup() *zabbixV1.ZabbixUserGroup {
	return &zabbixV1.ZabbixUserGroup{
		ObjectMeta: metav1.ObjectMeta{Name: deprovisionedGroup},
		Spec: zabbixV1.ZabbixUserGroupSpec{
			Name:           deprovisionedGroup,
			ZabbixSyncSpec: zabbixV1.ZabbixSyncSpec{ZabbixInstanceSelector: testSelector()},
			Status:         zabbixV1.ZabbixAccessDisabled,
		},
	}
}

func newLdapSecret() *coreV1.Secret {
	return &coreV1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: ldapSecretName, Namespace: namespace},
		StringData: map[string]string{ldapPasswordKey: ldapPassword},
	}
}

func TestLdap(t *testing.T) {
	var (
		zabbix = &zabbixV1.ZabbixInstance{
			ObjectMeta: metav1.ObjectMeta{Name: "ldap-zabbix",
				Namespace: namespace, Labels: map[string]string{selectorLabel: selected}},
			Spec: zabbixV1.ZabbixInstanceSpec{
				MySQL: &zabbixV1.ZabbixMySQL{Enabled: true},
				Authentication: &zabbixV1.ZabbixAuthentication{
					DefaultAuthentication: zabbixV1.ZabbixAuthenticationLDAP,
					DeprovisionedUserGroupRef: &zabbixV1.ZabbixUserGroupReference{
						Name: deprovisionedGroup,
					},
					LDAP: &zabbixV1.ZabbixLDAPAuthentication{
						CaseSensitive:     func() *bool { b := false; return &b }(),
						ProvisionInterval: "1h",
						Provisioning:      true,
						UserDirectory:     "test-directory",
						UserDirectories: []zabbixV1.ZabbixLDAPUserDirectory{
							{
								Name:            "test-directory",
								Host:            "ldap-service.ldap.svc",
								Port:            3890,
								BaseDN:          "ou=users,dc=zabbix,dc=local",
								BindDN:          "cn=admin,dc=zabbix,dc=local",
								SearchAttribute: "mail",
								Description:     "LDAP server used for Zabbix Authentication",
								Provisioning: &zabbixV1.ZabbixLDAPProvisioning{
									ZabbixProvisioningMapping: zabbixV1.ZabbixProvisioningMapping{
										Groups: []zabbixV1.ZabbixProvisionGroup{
											{Name: "*",
												RoleRef: zabbixV1.ZabbixRoleReference{
													Name: testRoleName,
												},
												UserGroupRefs: []zabbixV1.ZabbixUserGroupReference{
													{Name: testGroupName},
												}},
										},
										Media: []zabbixV1.ZabbixProvisionMedia{},
									},
									GroupName:       "ou",
									GroupMembership: "memberOf",
									UserName:        "givenName",
									UserLastName:    "sn",
								},

								BindPasswordSecretKeyRef: &coreV1.SecretKeySelector{
									LocalObjectReference: coreV1.LocalObjectReference{
										Name: ldapSecretName,
									},
									Key: ldapPasswordKey,
								},
							},
						},
					},
				},
			},
		}
		adminRole              = newTestRole()
		testGroup              = newTestGroup()
		ldapSecret             = newLdapSecret()
		deprovisionedUserGroup = newDeprovisionedGroup()
	)

	feature := features.New("User Controller")

	feature.Setup(func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
		r := cfg.Client().Resources()
		g, gctx := errgroup.WithContext(ctx)
		for _, z := range []*zabbixV1.ZabbixInstance{zabbix} {
			g.Go(func() error { return createAndWaitReady(gctx, r, z, 5*time.Minute) })
		}
		if err := g.Wait(); err != nil {
			t.Fatal(err)
		}
		return ctx
	})

	feature.Assess("Role, user group, and secret are created",
		func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
			r := cfg.Client().Resources()
			// Create is synchronous for a Secret; there is nothing to wait for.
			if err := r.Create(ctx, ldapSecret); err != nil {
				t.Fatalf("create Secret %s: %v", ldapSecret.Name, err)
			}
			for _, obj := range []k8s.Object{testGroup, adminRole, deprovisionedUserGroup} {
				if err := createAndWaitReady(ctx, r, obj, 2*time.Minute); err != nil {
					t.Fatal(err)
				}
			}
			return ctx
		})

	feature.Assess("Login to ZabbixA succeeds",
		func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
			expectLogin(ctx, t, cfg, zabbix, ldapUserName, ldapUserPassword)
			return ctx
		})

	feature.Teardown(func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
		// Dependents first, then what they reference, Zabbix instances last.
		deleteAndWait(ctx, t, cfg.Client().Resources(),
			zabbix, deprovisionedUserGroup, testGroup, adminRole, ldapSecret)
		return ctx
	})

	testEnv.Test(t, feature.Feature())
}
