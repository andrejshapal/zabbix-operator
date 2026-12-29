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

	"github.com/Deepreo/gozabbix"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixobject"
	"golang.org/x/sync/errgroup"
	coreV1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/e2e-framework/klient/k8s"
	"sigs.k8s.io/e2e-framework/pkg/envconf"
	"sigs.k8s.io/e2e-framework/pkg/features"

	zabbixV1 "github.com/andrejshapal/zabbix-operator/api/v1"
)

const (
	macrosSecretName        = "macro-secret"
	macrosSecretKey         = "macro-value"
	macrosSecretData        = "secret-macros-value"
	macrosSecretDataChanged = "secret-macros-value-changed"
	testHostName            = "test-host"
	testHostGroupName       = "test-group"
	secretMacroName         = "secret-macro"
)

func TestMacros(t *testing.T) {
	var (
		zabbixA       = newZabbixInstance(zabbixAName, map[string]string{selectorLabel: selected})
		zabbixB       = newZabbixInstance(zabbixBName, map[string]string{selectorLabel: notSelected})
		testHostGroup = &zabbixV1.ZabbixHostGroup{
			ObjectMeta: metav1.ObjectMeta{Name: testHostGroupName, Namespace: namespace},
			Spec: zabbixV1.ZabbixGroupSpec{
				UUID: "4b3f9d0a7c2e4e1f8a6d5c9b0e7f1a23",
				ZabbixSyncSpec: zabbixV1.ZabbixSyncSpec{ZabbixInstanceSelector: metav1.LabelSelector{
					MatchExpressions: []metav1.LabelSelectorRequirement{
						{
							Key: selectorLabel, Operator: metav1.LabelSelectorOpIn, Values: []string{selected, notSelected},
						},
					},
				}},
				Name: testHostGroupName,
			}}

		testHost = &zabbixV1.ZabbixHost{
			ObjectMeta: metav1.ObjectMeta{Name: testHostName, Namespace: namespace},
			Spec: zabbixV1.ZabbixHostSpec{
				ZabbixSyncSpec: zabbixV1.ZabbixSyncSpec{ZabbixInstanceSelector: metav1.LabelSelector{
					MatchExpressions: []metav1.LabelSelectorRequirement{
						{
							Key: selectorLabel, Operator: metav1.LabelSelectorOpIn, Values: []string{selected, notSelected},
						},
					},
				}},
				HostGroupRefs: []zabbixV1.ZabbixHostGroupReference{
					{Name: testHostGroupName},
				},
				Name:        testHostName,
				Host:        testHostName,
				Description: "Test Host",
				Interfaces:  make([]zabbixV1.ZabbixHostInterface, 0),
				Items: []zabbixV1.ZabbixItem{
					{
						ZabbixItemBase: zabbixV1.ZabbixItemBase{
							Name:      "text-macro",
							Type:      zabbixV1.ZabbixItemTypeScript,
							ValueType: zabbixV1.ZabbixItemValueTypeText,
							Trends:    "0",
							ZabbixItemCheck: zabbixV1.ZabbixItemCheck{
								Delay:  "1s",
								Key:    "textMacro",
								Params: "return '{$TEXT_MACRO}'",
							},
						},
					},
					{
						ZabbixItemBase: zabbixV1.ZabbixItemBase{
							Name:      secretMacroName,
							Type:      zabbixV1.ZabbixItemTypeScript,
							ValueType: zabbixV1.ZabbixItemValueTypeText,
							Trends:    "0",
							ZabbixItemCheck: zabbixV1.ZabbixItemCheck{
								Delay:  "1s",
								Key:    "secretMacro",
								Params: "return '{$SECRET_MACRO}'",
							},
						},
					},
				},
			},
		}
		textMacro = &zabbixV1.ZabbixGlobalMacro{
			ObjectMeta: metav1.ObjectMeta{Name: "text-macros", Namespace: namespace},
			Spec: zabbixV1.ZabbixGlobalMacroSpec{
				ZabbixSyncSpec: zabbixV1.ZabbixSyncSpec{ZabbixInstanceSelector: testSelector()},
				ZabbixMacro: zabbixV1.ZabbixMacro{
					Macro:       "{$TEXT_MACRO}",
					Type:        zabbixV1.ZabbixMacroText,
					Value:       "text-macros-value",
					Description: "Test Macro",
				},
			},
		}
		secretMacro = &zabbixV1.ZabbixGlobalMacro{
			ObjectMeta: metav1.ObjectMeta{Name: secretMacroName, Namespace: namespace},
			Spec: zabbixV1.ZabbixGlobalMacroSpec{
				ZabbixSyncSpec: zabbixV1.ZabbixSyncSpec{ZabbixInstanceSelector: testSelector()},
				ZabbixMacro: zabbixV1.ZabbixMacro{
					Macro: "{$SECRET_MACRO}",
					Type:  zabbixV1.ZabbixMacroSecret,
					ValueFrom: &zabbixV1.ZabbixSecretValueSource{
						SecretKeyRef: zabbixV1.ZabbixSecretKeySelector{
							Name: macrosSecretName,
							Key:  macrosSecretKey,
						},
					},
				},
			},
		}

		macroSecret = &coreV1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: macrosSecretName, Namespace: operatorNamespace},
			StringData: map[string]string{macrosSecretKey: macrosSecretData},
		}
	)

	feature := features.New("Macros Controller").WithLabel("controller", "macros")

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

	feature.Assess("Role, user group, and secret are created",
		func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
			r := cfg.Client().Resources()
			// Create is synchronous for a Secret; there is nothing to wait for.
			if err := r.Create(ctx, macroSecret); err != nil {
				t.Fatalf("create Secret %s: %v", macroSecret.Name, err)
			}
			for _, obj := range []k8s.Object{textMacro, secretMacro, testHostGroup, testHost} {
				if err := createAndWaitReady(ctx, r, obj, 2*time.Minute); err != nil {
					t.Fatal(err)
				}
			}
			return ctx
		})

	feature.Assess("Macros are present in ZabbixA",
		func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
			client := ZabbixClientWithOperatorTokenFromSecret(ctx, t, cfg, zabbixA)
			params := gozabbix.UserMacroGetParams{
				GetParams: gozabbix.GetParams{
					Output: zabbixobject.Extend,
					Filter: map[string]any{
						zabbixobject.MacroProperty: []string{textMacro.Spec.Macro, secretMacro.Spec.Macro},
					},
				},
				Globalmacro: true,
			}
			macros, err := client.UserMacro().Get(ctx, params)
			if err != nil {
				t.Fatalf("Failed to get User Macro %s: %s", testGroupName, err)
			}
			if len(macros) != 2 {
				t.Fatalf("Expected 2 Macros %s, got %d", macros, len(macros))
			}
			return ctx
		})

	feature.Assess("Macros are missing in ZabbixB",
		func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
			client := ZabbixClientWithOperatorTokenFromSecret(ctx, t, cfg, zabbixB)
			params := gozabbix.UserMacroGetParams{
				GetParams: gozabbix.GetParams{
					Output: zabbixobject.Extend,
					Filter: map[string]any{
						zabbixobject.MacroProperty: []string{textMacro.Spec.Macro, secretMacro.Spec.Macro},
					},
				},
				Globalmacro: true,
			}
			macros, err := client.UserMacro().Get(ctx, params)
			if err != nil {
				t.Fatalf("Failed to get User Macro %s: %s", testGroupName, err)
			}
			if len(macros) != 0 {
				t.Fatalf("Expected 0 Macros %s, got %d", macros, len(macros))
			}
			return ctx
		})

	feature.Assess("ZabbixB links the Macros and they are present",
		func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
			for _, obj := range []k8s.Object{textMacro, secretMacro} {
				mergePatchAndWaitReady(ctx, t, cfg.Client().Resources(), obj, selectBoth())
			}
			client := ZabbixClientWithOperatorTokenFromSecret(ctx, t, cfg, zabbixB)
			params := gozabbix.UserMacroGetParams{
				GetParams: gozabbix.GetParams{
					Output: zabbixobject.Extend,
					Filter: map[string]any{
						zabbixobject.MacroProperty: []string{textMacro.Spec.Macro, secretMacro.Spec.Macro},
					},
				},
				Globalmacro: true,
			}
			macros, err := client.UserMacro().Get(ctx, params)
			if err != nil {
				t.Fatalf("Failed to get User Macro %s: %s", testGroupName, err)
			}
			if len(macros) != 2 {
				t.Fatalf("Expected 2 Macros %s, got %d", macros, len(macros))
			}
			return ctx
		})

	feature.Assess("Text macro value is correct",
		func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
			client := ZabbixClientWithOperatorTokenFromSecret(ctx, t, cfg, zabbixB)

			itemParams := gozabbix.ItemGetParams{
				GetParams: gozabbix.GetParams{
					Output: zabbixobject.Extend,
					Filter: map[string]any{
						zabbixobject.NameProperty: []string{"text-macro"},
					},
				},
			}
			items, err := client.Item().Get(ctx, itemParams)
			if err != nil {
				t.Fatalf("Failed to get Item %s: %s", testGroupName, err)
			}
			if len(items) != 1 {
				t.Fatalf("Expected 1 Item %s, got %d", "text-macro", len(items))
			}

			historyParams := historyParams([]string{items[0].ItemID})
			err = waitForLatestValue(ctx, client, &historyParams, items[0].ItemID, textMacro.Spec.Value, 1, 2*time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			return ctx
		})

	feature.Assess("Secret macro value is correct",
		func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
			client := ZabbixClientWithOperatorTokenFromSecret(ctx, t, cfg, zabbixB)

			itemParams := gozabbix.ItemGetParams{
				GetParams: gozabbix.GetParams{
					Output: zabbixobject.Extend,
					Filter: map[string]any{
						zabbixobject.NameProperty: []string{secretMacroName},
					},
				},
			}

			items, err := client.Item().Get(ctx, itemParams)
			if err != nil {
				t.Fatalf("Failed to get Item %s: %s", testGroupName, err)
			}
			if len(items) != 1 {
				t.Fatalf("Expected 1 Item %s, got %d", secretMacroName, len(items))
			}

			historyParams := historyParams([]string{items[0].ItemID})
			err = waitForLatestValue(ctx, client, &historyParams, items[0].ItemID, macrosSecretData, 1, 1*time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			return ctx
		})

	feature.Assess("Secret value is changed and macros is updated",
		func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
			patch := map[string]any{"stringData": map[string]string{macrosSecretKey: macrosSecretDataChanged}}
			r := cfg.Client().Resources()
			// Create is synchronous for a Secret; there is nothing to wait for.
			mergePatch(ctx, t, r, macroSecret, patch)

			client := ZabbixClientWithOperatorTokenFromSecret(ctx, t, cfg, zabbixB)

			itemParams := gozabbix.ItemGetParams{
				GetParams: gozabbix.GetParams{
					Output: zabbixobject.Extend,
					Filter: map[string]any{
						zabbixobject.NameProperty: []string{"secret-macro"},
					},
				},
			}

			items, err := client.Item().Get(ctx, itemParams)
			if err != nil {
				t.Fatalf("Failed to get Item %s: %s", testGroupName, err)
			}
			if len(items) != 1 {
				t.Fatalf("Expected 1 Item %s, got %d", "secret-macro", len(items))
			}
			historyParams := historyParams([]string{items[0].ItemID})
			err = waitForLatestValue(ctx, client, &historyParams, items[0].ItemID, macrosSecretDataChanged, 1, 1*time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			return ctx
		})

	feature.Assess("Text macro object is deleted and removed from zabbixB",
		func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
			deleteAndWait(ctx, t, cfg.Client().Resources(), textMacro)

			client := ZabbixClientWithOperatorTokenFromSecret(ctx, t, cfg, zabbixB)
			params := gozabbix.UserMacroGetParams{
				GetParams: gozabbix.GetParams{
					Output: zabbixobject.Extend,
					Filter: map[string]any{
						zabbixobject.MacroProperty: []string{textMacro.Spec.Macro},
					},
				},
				Globalmacro: true,
			}
			macros, err := client.UserMacro().Get(ctx, params)
			if err != nil {
				t.Fatalf("Failed to get User Macro %s: %s", testGroupName, err)
			}
			if len(macros) != 0 {
				t.Fatalf("Expected 0 Macros %s, got %d", macros, len(macros))
			}
			return ctx
		})

	feature.Teardown(func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
		// Dependents first, then what they reference, Zabbix instances last.
		deleteAndWait(ctx, t, cfg.Client().Resources(),
			secretMacro, textMacro, testHost, macroSecret, zabbixB, zabbixA, testHostGroup)
		return ctx
	})

	testEnv.Test(t, feature.Feature())
}
