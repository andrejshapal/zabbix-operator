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

package zabbixsync

import (
	"context"
	"fmt"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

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
	testNamespace    = "monitoring"
	testInstanceName = "zabbix"
	environmentLabel = "env"
	testResource     = "linux"
	testGroupName    = "Linux servers"
	productionLabel  = "production"
	stagingLabel     = "staging"
	unrelatedName    = "other"
	testFinalizer    = "zabbix.swisscom.com/test-cleanup"
	testUUID         = "00000000000000000000000000000001"
)

// fakeAPI is an in-memory Zabbix group API of a single instance.
type fakeAPI struct {
	groups  map[string]Group
	nextID  int
	creates int
	renames int
	deletes int
}

func newFakeAPI(groups ...Group) *fakeAPI {
	api := &fakeAPI{groups: make(map[string]Group), nextID: 100}
	for _, group := range groups {
		api.groups[group.GroupID] = group
	}
	return api
}

func (a *fakeAPI) Get(_ context.Context, groupID string) (*Group, error) {
	if group, ok := a.groups[groupID]; ok {
		return &group, nil
	}
	return nil, nil
}

func (a *fakeAPI) GetByUUID(_ context.Context, uuid string) (*Group, error) {
	for _, group := range a.groups {
		if group.UUID == uuid {
			return &group, nil
		}
	}
	return nil, nil
}

func (a *fakeAPI) Create(_ context.Context, name, uuid string) (string, error) {
	a.creates++
	a.nextID++
	id := strconv.Itoa(a.nextID)
	a.groups[id] = Group{GroupID: id, Name: name, UUID: uuid}
	return id, nil
}

func (a *fakeAPI) Rename(_ context.Context, groupID, name string) error {
	a.renames++
	group, ok := a.groups[groupID]
	if !ok {
		return fmt.Errorf("group %s does not exist", groupID)
	}
	group.Name = name
	a.groups[groupID] = group
	return nil
}

func (a *fakeAPI) Delete(_ context.Context, groupID string) error {
	a.deletes++
	delete(a.groups, groupID)
	return nil
}

func testInstance(name string, labels map[string]string) []client.Object {
	instance := &zabbixv1.ZabbixInstance{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: testNamespace, Labels: labels}}
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: zabbixapi.OperatorSecretName(name), Namespace: testNamespace},
		Data: map[string][]byte{
			zabbixapi.OperatorAPITokenKey:   []byte("token-" + name),
			zabbixapi.OperatorConfiguredKey: []byte("true"),
		},
	}
	return []client.Object{instance, secret}
}

func testGroup(targets ...zabbixv1.ZabbixGroupTargetStatus) *zabbixv1.ZabbixHostGroup {
	return &zabbixv1.ZabbixHostGroup{
		ObjectMeta: metav1.ObjectMeta{Name: testResource, Finalizers: []string{testFinalizer}},
		Spec: zabbixv1.ZabbixGroupSpec{
			Name: testGroupName,
			UUID: testUUID,
			ZabbixSyncSpec: zabbixv1.ZabbixSyncSpec{
				ZabbixInstanceSelector: metav1.LabelSelector{
					MatchLabels: map[string]string{environmentLabel: productionLabel},
				},
			},
		},
		Status: zabbixv1.ZabbixGroupStatus{Targets: targets},
	}
}

// newTestReconciler returns a reconciler whose instances use the given APIs, keyed by instance name.
func newTestReconciler(
	t *testing.T,
	apis map[string]*fakeAPI,
	objects ...client.Object,
) (*Reconciler[*zabbixv1.ZabbixHostGroup, zabbixv1.ZabbixGroupTargetStatus], client.Client) {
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
		WithStatusSubresource(&zabbixv1.ZabbixHostGroup{}).
		WithObjects(objects...).
		Build()
	return &Reconciler[*zabbixv1.ZabbixHostGroup, zabbixv1.ZabbixGroupTargetStatus]{
		Client:      kubeClient,
		Name:        "test",
		Description: HostGroups.Description,
		Finalizer:   testFinalizer,
		NewObject:   func() *zabbixv1.ZabbixHostGroup { return &zabbixv1.ZabbixHostGroup{} },
		NewList:     func() client.ObjectList { return &zabbixv1.ZabbixHostGroupList{} },
		NewHandler: NewGroupHandler[*zabbixv1.ZabbixHostGroup](HostGroups, func(_, token string) (API, error) {
			for name, api := range apis {
				if token == "token-"+name {
					return api, nil
				}
			}
			return nil, fmt.Errorf("unexpected token %q", token)
		}),
	}, kubeClient
}

func reconcileGroup(t *testing.T, reconciler *Reconciler[*zabbixv1.ZabbixHostGroup, zabbixv1.ZabbixGroupTargetStatus]) (reconcile.Result, error) {
	t.Helper()
	return reconciler.Reconcile(context.Background(), reconcile.Request{NamespacedName: client.ObjectKey{Name: testResource}})
}

func getGroup(t *testing.T, kubeClient client.Client, name string) *zabbixv1.ZabbixHostGroup {
	t.Helper()
	group := &zabbixv1.ZabbixHostGroup{}
	if err := kubeClient.Get(context.Background(), client.ObjectKey{Name: name}, group); err != nil {
		t.Fatal(err)
	}
	return group
}

func TestBoundedInstanceReconciliation(t *testing.T) {
	group := testGroup()
	group.Generation = 7
	objects := make([]client.Object, 1, 7)
	objects[0] = group
	for _, name := range []string{"c", "b", "a"} {
		objects = append(objects, testInstance(name, group.Spec.ZabbixInstanceSelector.MatchLabels)...)
	}
	r, kube := newTestReconciler(t, nil, objects...)
	r.MaxConcurrentInstances = 2
	var active, peak atomic.Int32
	overlap := make(chan struct{})
	var started atomic.Int32
	r.NewHandler = NewGroupHandler[*zabbixv1.ZabbixHostGroup](HostGroups, func(_, token string) (API, error) {
		n := active.Add(1)
		defer active.Add(-1)
		for p := peak.Load(); n > p && !peak.CompareAndSwap(p, n); p = peak.Load() {
		}
		if started.Add(1) == 2 {
			close(overlap)
		}
		select {
		case <-overlap:
		case <-time.After(3 * time.Second):
			t.Error("targets did not overlap")
		}
		if token == "token-a" {
			return nil, fmt.Errorf("instance unavailable")
		}
		return newFakeAPI(), nil
	})
	if _, err := reconcileGroup(t, r); err == nil {
		t.Fatal("missing instance failure")
	}
	targets := getGroup(t, kube, group.Name).Status.Targets
	if peak.Load() != 2 || len(targets) != 3 || targets[0].Name != "a" || targets[0].Ready ||
		targets[1].Name != "b" || targets[2].Name != "c" {
		t.Fatalf("peak %d, targets %+v", peak.Load(), targets)
	}
	for _, target := range targets[1:] {
		if !target.Ready || target.ObservedGeneration != group.Generation {
			t.Fatalf("healthy target not current: %+v", target)
		}
	}
}

func TestReconcileGroup(t *testing.T) {
	tests := []struct {
		name          string
		existing      []Group
		statusGroupID string
		wantErr       bool
		wantCreates   int
		wantRenames   int
	}{
		{
			name:        "missing group is created with UUID",
			wantCreates: 1,
		},
		{
			name:          "unchanged group is not written",
			existing:      []Group{{GroupID: "42", Name: testGroupName, UUID: testUUID}},
			statusGroupID: "42",
		},
		{
			name:          "manual rename is reverted",
			existing:      []Group{{GroupID: "42", Name: "Changed manually", UUID: testUUID}},
			statusGroupID: "42",
			wantRenames:   1,
		},
		{
			name:        "renamed group is found by UUID when the group ID is lost",
			existing:    []Group{{GroupID: "42", Name: "Old name", UUID: testUUID}},
			wantRenames: 1,
		},
		{
			name:          "UUID mismatch is reported",
			existing:      []Group{{GroupID: "42", Name: testGroupName, UUID: "ffffffffffffffffffffffffffffffff"}},
			statusGroupID: "42",
			wantErr:       true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			api := newFakeAPI(test.existing...)
			var targets []zabbixv1.ZabbixGroupTargetStatus
			if test.statusGroupID != "" {
				targets = append(targets, zabbixv1.ZabbixGroupTargetStatus{
					ZabbixTargetStatus: zabbixv1.ZabbixTargetStatus{Name: testInstanceName, Namespace: testNamespace, Ready: true}, GroupID: test.statusGroupID,
				})
			}
			objects := append(testInstance(testInstanceName, map[string]string{environmentLabel: productionLabel}), testGroup(targets...))
			reconciler, kubeClient := newTestReconciler(t, map[string]*fakeAPI{testInstanceName: api}, objects...)

			result, err := reconcileGroup(t, reconciler)
			if (err != nil) != test.wantErr {
				t.Fatalf("Reconcile() error = %v, wantErr %t", err, test.wantErr)
			}
			if api.creates != test.wantCreates || api.renames != test.wantRenames {
				t.Errorf("got %d creates and %d renames, want %d and %d",
					api.creates, api.renames, test.wantCreates, test.wantRenames)
			}

			group := getGroup(t, kubeClient, testResource)
			if len(group.Status.Targets) != 1 {
				t.Fatalf("got targets %+v, want one", group.Status.Targets)
			}
			target := group.Status.Targets[0]
			ready := meta.FindStatusCondition(group.Status.Conditions, conditionReady)
			if test.wantErr {
				if target.Ready || target.Message == "" || ready == nil || ready.Status != metav1.ConditionFalse {
					t.Errorf("got target %+v and Ready condition %+v, want failure", target, ready)
				}
				return
			}
			if result.RequeueAfter != DefaultResyncPeriod {
				t.Errorf("got RequeueAfter %s, want %s", result.RequeueAfter, DefaultResyncPeriod)
			}
			zabbixGroup := api.groups[target.GroupID]
			if !target.Ready || target.UUID != testUUID || zabbixGroup.Name != testGroupName || zabbixGroup.UUID != testUUID {
				t.Errorf("got target %+v and Zabbix group %+v", target, zabbixGroup)
			}
			if ready == nil || ready.Status != metav1.ConditionTrue {
				t.Errorf("got Ready condition %+v, want true", ready)
			}
		})
	}
}

func TestReconcileRemovesGroupFromDeselectedInstance(t *testing.T) {
	selected, deselected := newFakeAPI(), newFakeAPI(Group{GroupID: "7", Name: testGroupName, UUID: testUUID})
	objects := append(testInstance("selected", map[string]string{environmentLabel: productionLabel}),
		testInstance("deselected", map[string]string{environmentLabel: stagingLabel})...)
	objects = append(objects, testGroup(zabbixv1.ZabbixGroupTargetStatus{
		ZabbixTargetStatus: zabbixv1.ZabbixTargetStatus{Name: "deselected", Namespace: testNamespace, Ready: true}, GroupID: "7",
	}))
	reconciler, kubeClient := newTestReconciler(t, map[string]*fakeAPI{"selected": selected, "deselected": deselected}, objects...)

	if _, err := reconcileGroup(t, reconciler); err != nil {
		t.Fatal(err)
	}
	if deselected.deletes != 1 || len(deselected.groups) != 0 {
		t.Errorf("got %d deletes and groups %+v in the deselected instance", deselected.deletes, deselected.groups)
	}
	targets := getGroup(t, kubeClient, testResource).Status.Targets
	if len(targets) != 1 || targets[0].Name != "selected" {
		t.Errorf("got targets %+v, want only the selected instance", targets)
	}
}

func TestReconcileDeletionRemovesGroupAndFinalizer(t *testing.T) {
	api := newFakeAPI(Group{GroupID: "42", Name: testGroupName, UUID: testUUID})
	group := testGroup(zabbixv1.ZabbixGroupTargetStatus{ZabbixTargetStatus: zabbixv1.ZabbixTargetStatus{Name: testInstanceName, Namespace: testNamespace}, GroupID: "42"})
	now := metav1.Now()
	group.DeletionTimestamp = &now
	objects := append(testInstance(testInstanceName, map[string]string{environmentLabel: productionLabel}), group)
	reconciler, kubeClient := newTestReconciler(t, map[string]*fakeAPI{testInstanceName: api}, objects...)

	if _, err := reconcileGroup(t, reconciler); err != nil {
		t.Fatal(err)
	}
	if len(api.groups) != 0 {
		t.Errorf("got Zabbix groups %+v, want none", api.groups)
	}
	err := kubeClient.Get(context.Background(), client.ObjectKey{Name: testResource}, &zabbixv1.ZabbixHostGroup{})
	if !apierrors.IsNotFound(err) {
		t.Errorf("got %v, want the resource to be gone after the finalizer was removed", err)
	}
}

func TestReconcileInvalidSpecIsTerminal(t *testing.T) {
	group := testGroup()
	group.Spec.ResyncPeriod = &metav1.Duration{Duration: -time.Minute}
	reconciler, kubeClient := newTestReconciler(t, nil, group)

	result, err := reconcileGroup(t, reconciler)
	if err != nil || !result.IsZero() {
		t.Fatalf("got result %+v and error %v, want no retry", result, err)
	}
	ready := meta.FindStatusCondition(getGroup(t, kubeClient, testResource).Status.Conditions, conditionReady)
	if ready == nil || ready.Reason != reasonInvalidSpec {
		t.Errorf("got Ready condition %+v, want reason %s", ready, reasonInvalidSpec)
	}
}

func TestRequestAndTargetIdentity(t *testing.T) {
	group := testGroup()
	group.Generation = 2
	group.Annotations = map[string]string{ManualRequestAnnotation: "one"}
	instance := testInstance("main", group.Spec.ZabbixInstanceSelector.MatchLabels)[0].(*zabbixv1.ZabbixInstance)
	instance.UID = "initial"
	first := finishTarget(zabbixv1.ZabbixGroupTargetStatus{GroupID: "1"}, instance, group, nil)
	second := finishTarget(first, instance, group, nil)
	if !first.ReadyFor(instance, 2) || first.LastTransitionTime != second.LastTransitionTime ||
		first.LastReconcileRequest == "" || first.LastReconcileRequest != requestID(group) {
		t.Fatalf("unexpected target status: %+v", second)
	}
	group.Annotations[ManualRequestAnnotation] = "two"
	failed := finishTarget(second, instance, group, context.DeadlineExceeded)
	if failed.LastReconcileRequest == requestID(group) || failed.Ready || failed.GroupID != first.GroupID {
		t.Fatalf("request was consumed or ID lost: %+v", failed)
	}
	instance.UID = "replacement"
	if first.ReadyFor(instance, 2) {
		t.Fatal("accepted ID from replaced instance")
	}
}

func TestResyncJitter(t *testing.T) {
	if Jitter(0, 20) != 0 || Jitter(time.Minute, 0) != time.Minute {
		t.Fatal("zero period or zero jitter changed")
	}
	for range 100 {
		if d := Jitter(10*time.Minute, 20); d < 8*time.Minute || d > 12*time.Minute {
			t.Fatalf("interval outside jitter range: %v", d)
		}
	}
}

func TestResyncPeriod(t *testing.T) {
	disabled := time.Duration(0)
	configured := 3 * time.Minute
	tests := []struct {
		name           string
		resourcePeriod *metav1.Duration
		defaultPeriod  *time.Duration
		want           time.Duration
	}{
		{name: "default interval", want: DefaultResyncPeriod},
		{name: "configured default interval", defaultPeriod: &configured, want: configured},
		{name: "disabled default interval", defaultPeriod: &disabled, want: 0},
		{name: "resource override", resourcePeriod: &metav1.Duration{Duration: 2 * time.Minute}, defaultPeriod: &configured, want: 2 * time.Minute},
		{name: "resource disables periodic sync", resourcePeriod: &metav1.Duration{}, defaultPeriod: &configured, want: 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			reconciler := &Reconciler[*zabbixv1.ZabbixHostGroup, zabbixv1.ZabbixGroupTargetStatus]{DefaultResyncPeriod: test.defaultPeriod}
			if got := reconciler.resyncPeriod(test.resourcePeriod); got != test.want {
				t.Errorf("resyncPeriod() = %s, want %s", got, test.want)
			}
		})
	}
}

func TestMapInstance(t *testing.T) {
	instance := &zabbixv1.ZabbixInstance{ObjectMeta: metav1.ObjectMeta{
		Name: testInstanceName, Namespace: testNamespace, Labels: map[string]string{environmentLabel: productionLabel},
	}}
	selecting := testGroup()
	targeting := testGroup(zabbixv1.ZabbixGroupTargetStatus{ZabbixTargetStatus: zabbixv1.ZabbixTargetStatus{Name: testInstanceName, Namespace: testNamespace}})
	targeting.Name = "previously-selected"
	targeting.Spec.ZabbixInstanceSelector.MatchLabels = map[string]string{environmentLabel: stagingLabel}
	unrelated := testGroup()
	unrelated.Name = "unrelated"
	unrelated.Spec.ZabbixInstanceSelector.MatchLabels = map[string]string{environmentLabel: stagingLabel}
	reconciler, _ := newTestReconciler(t, nil, selecting, targeting, unrelated)

	requests := reconciler.mapInstance(context.Background(), instance)
	got := make(map[string]bool, len(requests))
	for _, request := range requests {
		got[request.Name] = true
	}
	if len(got) != 2 || !got[testResource] || !got["previously-selected"] {
		t.Errorf("got requests %+v, want linux and previously-selected", requests)
	}
}
