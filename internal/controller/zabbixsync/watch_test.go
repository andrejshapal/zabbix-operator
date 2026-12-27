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
	"slices"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/event"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/zabbixapi"
)

func TestPrimaryWatch(t *testing.T) {
	old := testGroup()
	p := primaryPredicate()
	if !p.Create(event.CreateEvent{Object: old}) || !p.Delete(event.DeleteEvent{Object: old}) {
		t.Fatal("missed create or delete")
	}
	for _, tc := range []struct {
		name   string
		change func(*zabbixv1.ZabbixHostGroup)
		want   bool
	}{
		{"status", func(g *zabbixv1.ZabbixHostGroup) {
			g.Status.Targets = []zabbixv1.ZabbixGroupTargetStatus{{}}
			g.ResourceVersion = "2"
		}, false},
		{"annotation", func(g *zabbixv1.ZabbixHostGroup) { g.Annotations = map[string]string{unrelatedName: "1"} }, false},
		{"force", func(g *zabbixv1.ZabbixHostGroup) {
			g.Annotations = map[string]string{"zabbix.swisscom.com/reconcile-at": "now"}
		}, true},
		{"spec", func(g *zabbixv1.ZabbixHostGroup) { g.Generation++ }, true},
		{"finalizer", func(g *zabbixv1.ZabbixHostGroup) { g.Finalizers = nil }, true},
		{"deletion", func(g *zabbixv1.ZabbixHostGroup) { now := metav1.Now(); g.DeletionTimestamp = &now }, true},
	} {
		current := old.DeepCopy()
		tc.change(current)
		if got := p.Update(event.UpdateEvent{ObjectOld: old, ObjectNew: current}); got != tc.want {
			t.Errorf("%s: update = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestInstanceWatch(t *testing.T) {
	old := &zabbixv1.ZabbixInstance{}
	old.Status.Conditions = []metav1.Condition{{Type: "Available", Status: metav1.ConditionFalse}}
	current := old.DeepCopy()
	update := func() bool {
		return instancePredicate().Update(event.UpdateEvent{ObjectOld: old, ObjectNew: current})
	}
	current.Status.Conditions[0].Message = "progress"
	if update() {
		t.Error("message-only update should not fan out")
	}
	current.Status.Conditions[0].Status = metav1.ConditionTrue
	if !update() {
		t.Error("missed availability change")
	}
	current = old.DeepCopy()
	current.Labels = map[string]string{"environment": "prod"}
	if !update() {
		t.Error("missed label change")
	}
}

func TestCredentialWatch(t *testing.T) {
	objects := testInstance("main", map[string]string{environmentLabel: productionLabel})
	instance, secret := objects[0], objects[1].(*corev1.Secret)
	unowned := secret.DeepCopy()
	secret.OwnerReferences = []metav1.OwnerReference{
		*metav1.NewControllerRef(instance, zabbixv1.GroupVersion.WithKind("ZabbixInstance")),
	}
	p := credentialPredicate()
	if p.Create(event.CreateEvent{Object: unowned}) || !p.Delete(event.DeleteEvent{Object: secret}) ||
		!p.Update(event.UpdateEvent{ObjectOld: secret, ObjectNew: unowned}) {
		t.Error("unexpected credential ownership filtering")
	}
	current := secret.DeepCopy()
	current.ResourceVersion = "2"
	if p.Update(event.UpdateEvent{ObjectOld: secret, ObjectNew: current}) {
		t.Error("metadata-only update should not fan out")
	}
	current.Data[zabbixapi.OperatorAPITokenKey] = []byte("rotated")
	if !p.Update(event.UpdateEvent{ObjectOld: secret, ObjectNew: current}) {
		t.Error("missed token rotation")
	}
	r, _ := newTestReconciler(t, nil, instance, testGroup())
	if got := r.mapCredentialSecret(t.Context(), current); len(got) != 1 || got[0].Name != testResource {
		t.Errorf("unexpected credential requests: %v", got)
	}
}

type indexedOnlyClient struct {
	client.Client
	t *testing.T
}

func (c indexedOnlyClient) List(ctx context.Context, list client.ObjectList, opts ...client.ListOption) error {
	if options := (&client.ListOptions{}).ApplyOptions(opts); options.FieldSelector == nil || options.FieldSelector.Empty() {
		c.t.Fatal("unexpected full scan")
	}
	return c.Client.List(ctx, list, opts...)
}

func TestIndexedInstanceFanout(t *testing.T) {
	target := zabbixv1.ZabbixGroupTargetStatus{ZabbixTargetStatus: zabbixv1.ZabbixTargetStatus{
		Name: "main", Namespace: testNamespace,
	}}
	both := testGroup(target)
	both.Spec.ZabbixInstanceSelector.MatchLabels["region"] = "west"
	partial := both.DeepCopy()
	partial.Name = "partial"
	partial.Status.Targets = nil
	partial.Spec.ZabbixInstanceSelector.MatchLabels[environmentLabel] = stagingLabel
	previous := testGroup(target)
	previous.Name = "previous"
	previous.Spec.ZabbixInstanceSelector = metav1.LabelSelector{}
	other := previous.DeepCopy()
	other.Name = unrelatedName
	other.Status.Targets[0].Namespace = unrelatedName
	complexGroup := testGroup()
	complexGroup.Name = "complex"
	complexGroup.Spec.ZabbixInstanceSelector = metav1.LabelSelector{
		MatchExpressions: []metav1.LabelSelectorRequirement{{Key: "skip", Operator: metav1.LabelSelectorOpDoesNotExist}},
	}
	simple := testGroup()
	simple.Name = "simple"
	r, c := newTestReconciler(t, nil)
	indexed := fake.NewClientBuilder().WithScheme(c.Scheme()).
		WithIndex(r.NewObject(), instanceIndex, r.instanceIndexKeys).
		WithObjects(simple, both, partial, previous, other, complexGroup).Build()
	r.Client = indexedOnlyClient{Client: indexed, t: t}
	instance := &zabbixv1.ZabbixInstance{ObjectMeta: metav1.ObjectMeta{Name: "main", Namespace: testNamespace}}
	check := func(labels map[string]string, want ...string) {
		t.Helper()
		instance.Labels = labels
		requests := r.mapInstance(t.Context(), instance)
		got := make([]string, 0, len(requests))
		for _, req := range requests {
			got = append(got, req.Name)
		}
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Errorf("labels %v: got %v, want %v", labels, got, want)
		}
	}
	check(map[string]string{"region": "west", environmentLabel: productionLabel}, "complex", testResource, "previous", "simple")
	check(nil, "complex", testResource, "previous")
	check(map[string]string{"skip": ""}, testResource, "previous")
}
