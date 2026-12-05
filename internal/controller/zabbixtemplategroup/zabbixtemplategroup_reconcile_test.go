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

package zabbixtemplategroup

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/Deepreo/gozabbix"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/zabbixapi"
)

type testTemplateGroupAPI struct {
	group       gozabbix.TemplateGroup
	updateCalls int
	createCalls int
	deleteCalls int
}

func (a *testTemplateGroupAPI) Get(_ context.Context, params gozabbix.TemplateGroupGetParams) ([]gozabbix.TemplateGroup, error) {
	if len(params.GroupIDs) > 0 && params.GroupIDs[0] == a.group.GroupID {
		return []gozabbix.TemplateGroup{a.group}, nil
	}
	if names, ok := params.Filter["name"].([]string); ok && len(names) > 0 && names[0] == a.group.Name {
		return []gozabbix.TemplateGroup{a.group}, nil
	}
	return nil, nil
}

func (a *testTemplateGroupAPI) Create(_ context.Context, groups ...gozabbix.TemplateGroup) ([]string, error) {
	a.createCalls += len(groups)
	return nil, fmt.Errorf("unexpected create")
}

func (a *testTemplateGroupAPI) Update(_ context.Context, groups ...gozabbix.TemplateGroup) ([]string, error) {
	a.updateCalls += len(groups)
	for _, group := range groups {
		if group.GroupID == a.group.GroupID {
			a.group.Name = group.Name
		}
	}
	return []string{a.group.GroupID}, nil
}

func (a *testTemplateGroupAPI) Delete(_ context.Context, groupIDs ...string) ([]string, error) {
	a.deleteCalls += len(groupIDs)
	return groupIDs, nil
}

func TestTemplateGroupReconcileWritesOnlyWhenDesiredStateDiffers(t *testing.T) {
	tests := []struct {
		name        string
		currentName string
		wantUpdates int
	}{
		{name: "unchanged template group", currentName: "Linux templates", wantUpdates: 0},
		{name: "manual change is overwritten", currentName: "Changed manually", wantUpdates: 1},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx := context.Background()
			scheme := runtime.NewScheme()
			if err := corev1.AddToScheme(scheme); err != nil {
				t.Fatal(err)
			}
			if err := zabbixv1.AddToScheme(scheme); err != nil {
				t.Fatal(err)
			}

			instance := &zabbixv1.ZabbixInstance{
				ObjectMeta: metav1.ObjectMeta{
					Name: "zabbix", Namespace: "monitoring",
					Labels: map[string]string{"zabbix": "production"},
				},
			}
			templateGroup := &zabbixv1.ZabbixTemplateGroup{
				ObjectMeta: metav1.ObjectMeta{
					Name: "linux-templates", Finalizers: []string{templateGroupFinalizer},
				},
				Spec: zabbixv1.ZabbixTemplateGroupSpec{
					Name: "Linux templates",
					ZabbixInstanceSelector: metav1.LabelSelector{
						MatchLabels: map[string]string{"zabbix": "production"},
					},
				},
				Status: zabbixv1.ZabbixTemplateGroupStatus{
					Targets: []zabbixv1.ZabbixTemplateGroupTargetStatus{{
						Name: instance.Name, Namespace: instance.Namespace, GroupID: "42", Ready: true,
					}},
				},
			}
			secret := &corev1.Secret{
				ObjectMeta: metav1.ObjectMeta{
					Name: zabbixapi.OperatorSecretName(instance.Name), Namespace: instance.Namespace,
				},
				Data: map[string][]byte{
					zabbixapi.OperatorUsernameKey:   []byte("zabbix-operator"),
					zabbixapi.OperatorUserIDKey:     []byte("5"),
					zabbixapi.OperatorAPITokenKey:   []byte("test-token"),
					zabbixapi.OperatorConfiguredKey: []byte("true"),
				},
			}
			kubeClient := fake.NewClientBuilder().
				WithScheme(scheme).
				WithStatusSubresource(&zabbixv1.ZabbixTemplateGroup{}).
				WithObjects(instance, templateGroup, secret).
				Build()
			api := &testTemplateGroupAPI{group: gozabbix.TemplateGroup{
				GroupID: "42", Name: test.currentName,
			}}
			reconciler := &ZabbixTemplateGroupReconciler{
				Client: kubeClient,
				Scheme: scheme,
				NewAPI: func(_, token string) (templateGroupAPI, error) {
					if token != "test-token" {
						t.Errorf("got API token %q, want test-token", token)
					}
					return api, nil
				},
			}

			result, err := reconciler.Reconcile(ctx, reconcile.Request{NamespacedName: client.ObjectKeyFromObject(templateGroup)})
			if err != nil {
				t.Fatalf("reconcile returned an error: %v", err)
			}
			if result.RequeueAfter != defaultResyncPeriod {
				t.Errorf("got RequeueAfter %s, want %s", result.RequeueAfter, defaultResyncPeriod)
			}
			if api.updateCalls != test.wantUpdates {
				t.Errorf("got %d update calls, want %d", api.updateCalls, test.wantUpdates)
			}
			if api.createCalls != 0 {
				t.Errorf("got %d create calls, want none", api.createCalls)
			}
		})
	}
}

func TestTemplateGroupResyncPeriod(t *testing.T) {
	disabled := time.Duration(0)
	tests := []struct {
		name           string
		resourcePeriod *metav1.Duration
		defaultPeriod  *time.Duration
		want           time.Duration
	}{
		{name: "default interval", want: defaultResyncPeriod},
		{name: "configured default interval", defaultPeriod: durationPtr(3 * time.Minute), want: 3 * time.Minute},
		{name: "disabled default interval", defaultPeriod: &disabled, want: 0},
		{name: "resource override", resourcePeriod: &metav1.Duration{Duration: 2 * time.Minute}, defaultPeriod: durationPtr(3 * time.Minute), want: 2 * time.Minute},
		{name: "resource disables periodic sync", resourcePeriod: &metav1.Duration{}, defaultPeriod: durationPtr(3 * time.Minute), want: 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			reconciler := &ZabbixTemplateGroupReconciler{DefaultResyncPeriod: test.defaultPeriod}
			if got := reconciler.resyncPeriod(test.resourcePeriod); got != test.want {
				t.Errorf("resyncPeriod() = %s, want %s", got, test.want)
			}
		})
	}
}

func durationPtr(duration time.Duration) *time.Duration {
	return &duration
}
