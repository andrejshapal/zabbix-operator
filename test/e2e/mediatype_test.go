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
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/e2e-framework/klient/k8s"
	"sigs.k8s.io/e2e-framework/pkg/envconf"
	"sigs.k8s.io/e2e-framework/pkg/features"

	zabbixV1 "github.com/andrejshapal/zabbix-operator/api/v1"
)

//go:embed testdata/testMediaTypes.json
var testMediaTypeData json.RawMessage

const (
	emailMediaTypeName   = "e2e-email"
	webhookMediaTypeName = "e2e-webhook"
)

func TestMediaType(t *testing.T) {
	var (
		zabbixA        = newZabbixInstance(zabbixAName, map[string]string{selectorLabel: selected})
		zabbixB        = newZabbixInstance(zabbixBName, map[string]string{selectorLabel: notSelected})
		emailMediaType = &zabbixV1.ZabbixMediaType{
			ObjectMeta: metav1.ObjectMeta{Name: emailMediaTypeName},
			Spec: zabbixV1.ZabbixMediaTypeSpec{
				ZabbixSyncSpec:     zabbixV1.ZabbixSyncSpec{ZabbixInstanceSelector: testSelector()},
				Name:               emailMediaTypeName,
				Type:               zabbixV1.ZabbixMediaTypeEmail,
				SMTPHelo:           "gd2imail.smtp.local",
				SMTPServer:         "gd2imail.smtp.local",
				SMTPPort:           "25",
				SMTPSecurity:       "NONE",
				SMTPEmail:          "e2e@localhost.local",
				SMTPAuthentication: zabbixV1.ZabbixSMTPAuthenticationNone,
			},
		}
		webhookMediaType = &zabbixV1.ZabbixMediaType{
			ObjectMeta: metav1.ObjectMeta{Name: webhookMediaTypeName},
			Spec: zabbixV1.ZabbixMediaTypeSpec{
				ZabbixSyncSpec: zabbixV1.ZabbixSyncSpec{ZabbixInstanceSelector: testSelector()},
				Name:           webhookMediaTypeName,
				Type:           zabbixV1.ZabbixMediaTypeWebhook,
				Script:         "return 'test'",
				Parameters: []zabbixV1.ZabbixMediaTypeParameter{
					{
						Name:  "kafka_url",
						Value: "http://kafka.localhost.local",
					},
					{
						Name:  "kafka_topic",
						Value: "test",
					},
				},
				ProcessTags: zabbixV1.ZabbixExportBooleanYes,
			},
		}
	)

	feature := features.New("MediaType Controller").WithLabel("controller", "mediatype")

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

	feature.Assess("MediaTypes are created",
		func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
			r := cfg.Client().Resources()
			for _, obj := range []k8s.Object{emailMediaType, webhookMediaType} {
				if err := createAndWaitReady(ctx, r, obj, 2*time.Minute); err != nil {
					t.Fatal(err)
				}
			}
			return ctx
		})

	feature.Assess("MediaTypes are in ZabbixA and configuration matches expected",
		func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
			client := ZabbixClientWithOperatorTokenFromSecret(ctx, t, cfg, zabbixA)

			var result []json.RawMessage
			params := map[string]any{
				zabbixobject.OutputProperty: zabbixobject.Extend,
				zabbixobject.FilterProperty: map[string]any{
					zabbixobject.NameProperty: []string{emailMediaTypeName, webhookMediaTypeName}},
			}
			err := client.Call(ctx, "mediatype.get", params, &result)
			if err != nil {
				t.Fatalf("Failed to get MediaTypes: %s", err)
			}
			if len(result) != 2 {
				t.Fatalf("Expected 2 MediaType, got %d", len(result))
			}

			var items []json.RawMessage
			if err := json.Unmarshal(testMediaTypeData, &items); err != nil {
				t.Fatalf("Failed to decode expected MediaTypes: %v", err)
			}
			expectedByName := make(map[any]map[string]any, len(items))
			for _, item := range items {
				expected := decodeNoID(t, []string{"mediatypeid"}, item)
				expectedByName[expected["name"]] = expected
			}
			for _, media := range result {
				received, err := json.Marshal(media)
				if err != nil {
					t.Fatalf("Failed to encode received MediaType: %v", err)
				}
				actual := decodeNoID(t, []string{"mediatypeid"}, received)

				if diff := cmp.Diff(expectedByName[actual["name"]], actual,
					cmpopts.SortSlices(func(a, b any) bool {
						return fmt.Sprint(a) < fmt.Sprint(b) // slices inside json need to sort as Zabbix return them in random order
					}),
				); diff != "" {
					t.Errorf("Response mismatch (-want +got):\n%s", diff)
				}
			}

			return ctx
		})

	feature.Assess("MediaTypes are not in ZabbixB",
		func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
			client := ZabbixClientWithOperatorTokenFromSecret(ctx, t, cfg, zabbixB)
			if err := mediaTypeTest(client, ctx, []string{webhookMediaTypeName, emailMediaTypeName}, 0); err != nil {
				t.Fatalf("Failed to test MediaTypes: %v", err)
			}
			return ctx
		})

	feature.Assess("ZabbixB links MediaTypes and they are present",
		func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
			for _, obj := range []k8s.Object{emailMediaType, webhookMediaType} {
				mergePatchAndWaitReady(ctx, t, cfg.Client().Resources(), obj, selectBoth())
			}
			client := ZabbixClientWithOperatorTokenFromSecret(ctx, t, cfg, zabbixB)
			if err := mediaTypeTest(client, ctx, []string{webhookMediaTypeName, emailMediaTypeName}, 2); err != nil {
				t.Fatalf("Failed to test MediaTypes: %v", err)
			}
			return ctx
		})

	feature.Assess("Deleting the MediaTypes removes it from ZabbixA",
		func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
			deleteAndWait(ctx, t, cfg.Client().Resources(), emailMediaType)
			client := ZabbixClientWithOperatorTokenFromSecret(ctx, t, cfg, zabbixA)
			if err := mediaTypeTest(client, ctx, []string{webhookMediaTypeName, emailMediaTypeName}, 1); err != nil {
				t.Fatalf("Failed to test MediaTypes: %v", err)
			}
			return ctx
		})

	feature.Teardown(func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
		// Dependents first, then what they reference, Zabbix instances last.
		deleteAndWait(ctx, t, cfg.Client().Resources(),
			emailMediaType, webhookMediaType, zabbixA, zabbixB)
		return ctx
	})

	testEnv.Test(t, feature.Feature())
}
