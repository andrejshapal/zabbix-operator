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

package zabbixproxygroup

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"testing"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/zabbixapi"
)

const (
	testName          = "EU proxies"
	testDescription   = "Proxies in the EU"
	testFailoverDelay = "30s"
	testNamespace     = "monitoring"
	testInstance      = "zabbix"
	idsResult         = `{"proxy_groupids":["7"]}`
)

// fakeAPI is an in-memory Zabbix proxy group API of a single instance.
type fakeAPI struct {
	groups  map[string]ProxyGroup
	nextID  int
	creates int
	updates []ProxyGroup
	deletes int
}

func newFakeAPI(groups ...ProxyGroup) *fakeAPI {
	api := &fakeAPI{groups: make(map[string]ProxyGroup), nextID: 100}
	for _, group := range groups {
		api.groups[group.ProxyGroupID] = group
	}
	return api
}

func (a *fakeAPI) Get(_ context.Context, proxyGroupID string) (*ProxyGroup, error) {
	if group, ok := a.groups[proxyGroupID]; ok {
		return &group, nil
	}
	return nil, nil
}

func (a *fakeAPI) GetByName(_ context.Context, name string) (*ProxyGroup, error) {
	for _, group := range a.groups {
		if group.Name == name {
			return &group, nil
		}
	}
	return nil, nil
}

func (a *fakeAPI) Create(_ context.Context, group ProxyGroup) (string, error) {
	a.creates++
	a.nextID++
	group.ProxyGroupID, group.State = strconv.Itoa(a.nextID), "0"
	a.groups[group.ProxyGroupID] = group
	return group.ProxyGroupID, nil
}

func (a *fakeAPI) Update(_ context.Context, group ProxyGroup) error {
	a.updates = append(a.updates, group)
	current, ok := a.groups[group.ProxyGroupID]
	if !ok {
		return fmt.Errorf("proxy group %s does not exist", group.ProxyGroupID)
	}
	group.State = current.State
	a.groups[group.ProxyGroupID] = group
	return nil
}

func (a *fakeAPI) Delete(_ context.Context, proxyGroupID string) error {
	a.deletes++
	delete(a.groups, proxyGroupID)
	return nil
}

func testObjects(group *zabbixv1.ZabbixProxyGroup) []client.Object {
	instance := &zabbixv1.ZabbixInstance{ObjectMeta: metav1.ObjectMeta{
		Name: testInstance, Namespace: testNamespace, Labels: map[string]string{"zabbix": "production"},
	}}
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: zabbixapi.OperatorSecretName(testInstance), Namespace: testNamespace},
		Data: map[string][]byte{
			zabbixapi.OperatorAPITokenKey:   []byte("token"),
			zabbixapi.OperatorConfiguredKey: []byte("true"),
		},
	}
	return []client.Object{instance, secret, group}
}

func testProxyGroup(groupID string) *zabbixv1.ZabbixProxyGroup {
	group := &zabbixv1.ZabbixProxyGroup{
		ObjectMeta: metav1.ObjectMeta{Name: "eu", Finalizers: []string{proxyGroupFinalizer}},
		Spec: zabbixv1.ZabbixProxyGroupSpec{
			ZabbixSyncSpec: zabbixv1.ZabbixSyncSpec{
				ZabbixInstanceSelector: metav1.LabelSelector{MatchLabels: map[string]string{"zabbix": "production"}},
			},
			Name:          testName,
			Description:   testDescription,
			FailoverDelay: testFailoverDelay,
			MinOnline:     "2",
		},
	}
	if groupID != "" {
		group.Status.Targets = []zabbixv1.ZabbixGroupTargetStatus{{ZabbixTargetStatus: zabbixv1.ZabbixTargetStatus{Name: testInstance, Namespace: testNamespace}, GroupID: groupID}}
	}
	return group
}

func newTestReconciler(t *testing.T, api *fakeAPI, objects ...client.Object) (*ZabbixProxyGroupReconciler, client.Client) {
	t.Helper()
	scheme := runtime.NewScheme()
	if err := corev1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	if err := zabbixv1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	kubeClient := fake.NewClientBuilder().
		WithScheme(scheme).
		WithStatusSubresource(&zabbixv1.ZabbixProxyGroup{}).
		WithObjects(objects...).
		Build()
	return &ZabbixProxyGroupReconciler{
		Client: kubeClient,
		Scheme: scheme,
		NewAPI: func(_, _ string) (API, error) { return api, nil },
	}, kubeClient
}

func reconcileProxyGroup(t *testing.T, reconciler *ZabbixProxyGroupReconciler) error {
	t.Helper()
	_, err := reconciler.Reconcile(context.Background(), reconcile.Request{NamespacedName: client.ObjectKey{Name: "eu"}})
	return err
}

func TestReconcileProxyGroup(t *testing.T) {
	want := ProxyGroup{Name: testName, Description: testDescription, FailoverDelay: testFailoverDelay, MinOnline: "2"}
	tests := []struct {
		name          string
		existing      []ProxyGroup
		statusGroupID string
		mutate        func(*zabbixv1.ZabbixProxyGroup)
		want          ProxyGroup
		wantCreates   int
		wantUpdates   int
	}{
		{
			name:        "missing proxy group is created with all properties",
			want:        want,
			wantCreates: 1,
		},
		{
			name: "unchanged proxy group is not written",
			existing: []ProxyGroup{{
				ProxyGroupID: "42", Name: testName, Description: testDescription,
				FailoverDelay: testFailoverDelay, MinOnline: "2", State: "3",
			}},
			statusGroupID: "42",
			want:          want,
		},
		{
			name: "omitted optional properties are compared with the Zabbix defaults",
			existing: []ProxyGroup{{
				ProxyGroupID: "42", Name: testName, FailoverDelay: "1m", MinOnline: "1", State: "3",
			}},
			statusGroupID: "42",
			mutate: func(group *zabbixv1.ZabbixProxyGroup) {
				group.Spec.Description, group.Spec.FailoverDelay, group.Spec.MinOnline = "", "", ""
			},
			want: ProxyGroup{Name: testName, FailoverDelay: "1m", MinOnline: "1"},
		},
		{
			name: "manual changes are reverted",
			existing: []ProxyGroup{{
				ProxyGroupID: "42", Name: "Changed", Description: "", FailoverDelay: "1m", MinOnline: "1", State: "3",
			}},
			statusGroupID: "42",
			want:          want,
			wantUpdates:   1,
		},
		{
			name: "proxy group is found by name when the ID is lost",
			existing: []ProxyGroup{{
				ProxyGroupID: "42", Name: testName, FailoverDelay: "1m", MinOnline: "1", State: "3",
			}},
			want:        want,
			wantUpdates: 1,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			api := newFakeAPI(test.existing...)
			group := testProxyGroup(test.statusGroupID)
			if test.mutate != nil {
				test.mutate(group)
			}
			reconciler, kubeClient := newTestReconciler(t, api, testObjects(group)...)

			if err := reconcileProxyGroup(t, reconciler); err != nil {
				t.Fatal(err)
			}
			if api.creates != test.wantCreates || len(api.updates) != test.wantUpdates {
				t.Errorf("got %d creates and %d updates, want %d and %d",
					api.creates, len(api.updates), test.wantCreates, test.wantUpdates)
			}
			for _, update := range api.updates {
				if update.ProxyGroupID == "" || update.State != "" {
					t.Errorf("got update %+v, want the ID and no read-only state", update)
				}
			}

			updated := &zabbixv1.ZabbixProxyGroup{}
			if err := kubeClient.Get(context.Background(), client.ObjectKey{Name: "eu"}, updated); err != nil {
				t.Fatal(err)
			}
			if len(updated.Status.Targets) != 1 {
				t.Fatalf("got targets %+v, want one", updated.Status.Targets)
			}
			target := updated.Status.Targets[0]
			got := api.groups[target.GroupID]
			if !target.Ready || target.State != got.State || target.UUID != "" {
				t.Errorf("got target %+v for Zabbix proxy group %+v", target, got)
			}
			got.ProxyGroupID, got.State = "", ""
			if got != test.want {
				t.Errorf("got Zabbix proxy group %+v, want %+v", got, test.want)
			}
			ready := meta.FindStatusCondition(updated.Status.Conditions, "Ready")
			if ready == nil || ready.Status != metav1.ConditionTrue {
				t.Errorf("got Ready condition %+v, want true", ready)
			}
		})
	}
}

func TestReconcileProxyGroupDeletion(t *testing.T) {
	api := newFakeAPI(ProxyGroup{ProxyGroupID: "42", Name: testName})
	group := testProxyGroup("42")
	now := metav1.Now()
	group.DeletionTimestamp = &now
	reconciler, kubeClient := newTestReconciler(t, api, testObjects(group)...)

	if err := reconcileProxyGroup(t, reconciler); err != nil {
		t.Fatal(err)
	}
	if api.deletes != 1 || len(api.groups) != 0 {
		t.Errorf("got %d deletes and proxy groups %+v, want the proxy group deleted", api.deletes, api.groups)
	}
	err := kubeClient.Get(context.Background(), client.ObjectKey{Name: "eu"}, &zabbixv1.ZabbixProxyGroup{})
	if !apierrors.IsNotFound(err) {
		t.Errorf("got %v, want the resource to be gone after the finalizer was removed", err)
	}
}

// recordingCaller records JSON-RPC calls and answers with a fixed JSON result.
type recordingCaller struct {
	method string
	params string
	result string
}

func (c *recordingCaller) Call(_ context.Context, method string, params, out any) error {
	encoded, err := json.Marshal(params)
	if err != nil {
		return err
	}
	c.method, c.params = method, string(encoded)
	return json.Unmarshal([]byte(c.result), out)
}

func TestJSONRPCAPI(t *testing.T) {
	ctx := context.Background()
	output := `"output":["proxy_groupid","name","description","failover_delay","min_online","state"]`
	tests := []struct {
		name       string
		call       func(API) error
		result     string
		wantMethod string
		wantParams string
	}{
		{
			name: "create sends all writable properties",
			call: func(api API) error {
				id, err := api.Create(ctx, ProxyGroup{ProxyGroupID: "1", Name: "EU", FailoverDelay: "1m", MinOnline: "1", State: "3"})
				if err == nil && id != "7" {
					t.Errorf("Create() = %q, want 7", id)
				}
				return err
			},
			result:     idsResult,
			wantMethod: "proxygroup.create",
			wantParams: `[{"name":"EU","description":"","failover_delay":"1m","min_online":"1"}]`,
		},
		{
			name:       "update clears the description and omits the state",
			call:       func(api API) error { return api.Update(ctx, ProxyGroup{ProxyGroupID: "7", Name: "EU", State: "3"}) },
			result:     idsResult,
			wantMethod: "proxygroup.update",
			wantParams: `[{"proxy_groupid":"7","name":"EU","description":"","failover_delay":"","min_online":""}]`,
		},
		{
			name: "get by name",
			call: func(api API) error {
				group, err := api.GetByName(ctx, "EU")
				if err == nil && (group == nil || group.ProxyGroupID != "7" || group.State != "3") {
					t.Errorf("GetByName() = %+v, want proxy group 7", group)
				}
				return err
			},
			result:     `[{"proxy_groupid":"7","name":"EU","state":"3"}]`,
			wantMethod: "proxygroup.get",
			wantParams: `{"filter":{"name":["EU"]},` + output + `}`,
		},
		{
			name:       "get by ID",
			call:       func(api API) error { _, err := api.Get(ctx, "7"); return err },
			result:     `[]`,
			wantMethod: "proxygroup.get",
			wantParams: `{` + output + `,"proxy_groupids":["7"]}`,
		},
		{
			name:       "delete",
			call:       func(api API) error { return api.Delete(ctx, "7") },
			result:     idsResult,
			wantMethod: "proxygroup.delete",
			wantParams: `["7"]`,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			caller := &recordingCaller{result: test.result}
			if err := test.call(NewAPI(caller)); err != nil {
				t.Fatal(err)
			}
			if caller.method != test.wantMethod || caller.params != test.wantParams {
				t.Errorf("got %s %s, want %s %s", caller.method, caller.params, test.wantMethod, test.wantParams)
			}
		})
	}
}

func TestJSONRPCAPIGetRejectsAmbiguousResults(t *testing.T) {
	caller := &recordingCaller{result: `[{"proxy_groupid":"1"},{"proxy_groupid":"2"}]`}
	if _, err := NewAPI(caller).GetByName(context.Background(), "EU"); err == nil {
		t.Error("GetByName() returned no error for two matching proxy groups")
	}
}

func TestChangedFields(t *testing.T) {
	current := ProxyGroup{Name: "EU", Description: "a", FailoverDelay: "1m", MinOnline: "1"}
	want := ProxyGroup{Name: "EU", Description: "b", FailoverDelay: "1m", MinOnline: "2"}
	if got := changedFields(current, want); !slices.Equal(got, []string{"description", "min_online"}) {
		t.Errorf("changedFields() = %v", got)
	}
}
