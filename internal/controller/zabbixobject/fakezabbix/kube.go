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

package fakezabbix

import (
	"context"
	"testing"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixobject"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixsync"
	"github.com/andrejshapal/zabbix-operator/internal/zabbixapi"
)

// The test environment has a single ZabbixInstance selected by SyncSpec.
const (
	InstanceName      = "zabbix"
	InstanceNamespace = "monitoring"
	OperatorNamespace = "zabbix-operator"
	ResourceName      = "a"
)

// SyncSpec selects the ZabbixInstance of the test environment.
func SyncSpec() zabbixv1.ZabbixSyncSpec {
	return zabbixv1.ZabbixSyncSpec{
		ZabbixInstanceSelector: metav1.LabelSelector{MatchLabels: map[string]string{"zabbix": "production"}},
	}
}

// ObjectMeta returns the metadata of the reconciled resource, with its finalizer.
func ObjectMeta(finalizer string) metav1.ObjectMeta {
	return metav1.ObjectMeta{Name: ResourceName, Finalizers: []string{finalizer}}
}

// NewCaller returns the server for every instance.
func (s *Server) NewCaller(_, _ string) (zabbixsync.Caller, error) { return s, nil }

// NewClient returns a fake client with the ZabbixInstance, its operator credentials, objects and
// the field indexes of watches on object.
func NewClient(t testing.TB, object client.Object, watches []zabbixobject.Watch, objects ...client.Object) client.Client {
	t.Helper()
	scheme := runtime.NewScheme()
	if err := corev1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	if err := zabbixv1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	instance := &zabbixv1.ZabbixInstance{ObjectMeta: metav1.ObjectMeta{
		Name: InstanceName, Namespace: InstanceNamespace, Labels: map[string]string{"zabbix": "production"},
	}}
	credentials := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: zabbixapi.OperatorSecretName(InstanceName), Namespace: InstanceNamespace},
		Data: map[string][]byte{
			zabbixapi.OperatorAPITokenKey:   []byte("token"),
			zabbixapi.OperatorConfiguredKey: []byte("true"),
		},
	}
	builder := fake.NewClientBuilder().
		WithScheme(scheme).
		WithStatusSubresource(object).
		WithObjects(append([]client.Object{instance, credentials}, objects...)...)
	for _, watch := range watches {
		builder = builder.WithIndex(object, watch.Name, watch.Extract)
	}
	return builder.Build()
}

// Secret returns a Secret in the operator namespace.
func Secret(name string, data map[string]string) *corev1.Secret {
	secret := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: OperatorNamespace}, Data: map[string][]byte{}}
	for key, value := range data {
		secret.Data[key] = []byte(value)
	}
	return secret
}

// SecretRef refers to a key of a Secret.
func SecretRef(name, key string) *zabbixv1.ZabbixSecretValueSource {
	return &zabbixv1.ZabbixSecretValueSource{SecretKeyRef: zabbixv1.ZabbixSecretKeySelector{Name: name, Key: key}}
}

// Ready marks obj as reconciled and ready in the ZabbixInstance with target, which holds its ID.
func Ready[T zabbixsync.Object[S], S zabbixsync.Target[S]](obj T, name string, target S) T {
	obj.SetName(name)
	obj.SetGeneration(1)
	obj.GetSyncStatus().ObservedGeneration = 1
	*obj.GetTargets() = append(*obj.GetTargets(), target.WithTargetStatus(zabbixv1.ZabbixTargetStatus{
		Name: InstanceName, Namespace: InstanceNamespace, Ready: true, ObservedGeneration: 1,
	}))
	return obj
}

// Reconcile reconciles the resource named ResourceName.
func Reconcile(t testing.TB, reconciler reconcile.Reconciler) error {
	t.Helper()
	_, err := reconciler.Reconcile(context.Background(), reconcile.Request{NamespacedName: client.ObjectKey{Name: ResourceName}})
	return err
}

// Get reads the resource named ResourceName into obj.
func Get[T zabbixsync.Object[S], S zabbixsync.Target[S]](t testing.TB, kubeClient client.Client, obj T) T {
	t.Helper()
	if err := kubeClient.Get(context.Background(), client.ObjectKey{Name: ResourceName}, obj); err != nil {
		t.Fatal(err)
	}
	return obj
}

// Target returns the only target of obj.
func Target[T zabbixsync.Object[S], S zabbixsync.Target[S]](t testing.TB, obj T) S {
	t.Helper()
	targets := *obj.GetTargets()
	if len(targets) != 1 {
		t.Fatalf("got targets %+v, want one", targets)
	}
	return targets[0]
}

// ReadyReason returns the reason of the Ready condition of obj, or "" without it.
func ReadyReason[T zabbixsync.Object[S], S zabbixsync.Target[S]](obj T) string {
	if ready := meta.FindStatusCondition(obj.GetSyncStatus().Conditions, "Ready"); ready != nil {
		return ready.Reason
	}
	return ""
}

// Delete deletes the resource named ResourceName and reconciles its deletion.
func Delete[T zabbixsync.Object[S], S zabbixsync.Target[S]](
	t testing.TB, kubeClient client.Client, reconciler reconcile.Reconciler, obj T,
) {
	t.Helper()
	if err := kubeClient.Delete(context.Background(), Get[T, S](t, kubeClient, obj)); err != nil {
		t.Fatal(err)
	}
	if err := Reconcile(t, reconciler); err != nil {
		t.Fatal(err)
	}
}

// Created returns the parameters of the only create call of a method namespace.
func (s *Server) Created(t testing.TB, method string) map[string]any {
	t.Helper()
	calls := s.Calls(method + ".create")
	if len(calls) != 1 {
		t.Fatalf("got %d %s.create calls, want 1", len(calls), method)
	}
	return calls[0].Params.([]any)[0].(map[string]any)
}
