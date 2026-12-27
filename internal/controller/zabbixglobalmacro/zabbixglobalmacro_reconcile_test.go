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

package zabbixglobalmacro

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"strconv"
	"strings"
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
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixmacro"
	"github.com/andrejshapal/zabbix-operator/internal/zabbixapi"
)

const (
	testNamespace   = "monitoring"
	testOperatorNS  = "zabbix-operator"
	testInstance    = "zabbix"
	testToken       = "token"
	testSecret      = "macros"
	testSecretKey   = "community"
	testSecretValue = "s3cr3t-community"
	testMacro       = "{$SNMP_COMMUNITY}"
	testValue       = "public"
	testDescription = "SNMP community"
	testMacroID     = "42"
	conditionReady  = "Ready"
)

// fakeAPI is an in-memory Zabbix global macro API of a single instance. Like Zabbix, it does not
// return the values of secret macros.
type fakeAPI struct {
	macros  map[string]GlobalMacro
	nextID  int
	creates []map[string]any
	updates []map[string]any
	deletes int
}

func newFakeAPI(macros ...GlobalMacro) *fakeAPI {
	api := &fakeAPI{macros: make(map[string]GlobalMacro), nextID: 100}
	for _, macro := range macros {
		api.macros[macro.GlobalMacroID] = macro
	}
	return api
}

func (a *fakeAPI) read(macro GlobalMacro) GlobalMacro {
	if macro.Type == zabbixmacro.TypeSecret {
		macro.Value = ""
	}
	return macro
}

func (a *fakeAPI) Get(_ context.Context, globalMacroID string) (*GlobalMacro, error) {
	if macro, ok := a.macros[globalMacroID]; ok {
		macro = a.read(macro)
		return &macro, nil
	}
	return nil, nil
}

func (a *fakeAPI) List(_ context.Context, name string) ([]GlobalMacro, error) {
	var macros []GlobalMacro
	for _, macro := range a.macros {
		if strings.HasPrefix(macro.Macro, "{$"+name) {
			macros = append(macros, a.read(macro))
		}
	}
	return macros, nil
}

func (a *fakeAPI) store(id string, params map[string]any) {
	a.macros[id] = GlobalMacro{GlobalMacroID: id, Observed: zabbixmacro.Observed{
		Macro:       params[zabbixmacro.FieldMacro].(string),
		Type:        params[zabbixmacro.FieldType].(string),
		Value:       params[zabbixmacro.FieldValue].(string),
		Description: params[zabbixmacro.FieldDescription].(string),
	}}
}

func (a *fakeAPI) Create(_ context.Context, params map[string]any) (string, error) {
	a.creates = append(a.creates, maps.Clone(params))
	a.nextID++
	id := strconv.Itoa(a.nextID)
	a.store(id, params)
	return id, nil
}

func (a *fakeAPI) Update(_ context.Context, globalMacroID string, params map[string]any) error {
	a.updates = append(a.updates, maps.Clone(params))
	if _, ok := a.macros[globalMacroID]; !ok {
		return fmt.Errorf("global macro %s does not exist", globalMacroID)
	}
	a.store(globalMacroID, params)
	return nil
}

func (a *fakeAPI) Delete(_ context.Context, globalMacroID string) error {
	a.deletes++
	delete(a.macros, globalMacroID)
	return nil
}

func observed(id, macro, macroType, value string) GlobalMacro {
	return GlobalMacro{GlobalMacroID: id, Observed: zabbixmacro.Observed{
		Macro: macro, Type: macroType, Value: value, Description: testDescription,
	}}
}

func testGlobalMacro(mutate ...func(*zabbixv1.ZabbixGlobalMacro)) *zabbixv1.ZabbixGlobalMacro {
	macro := &zabbixv1.ZabbixGlobalMacro{
		ObjectMeta: metav1.ObjectMeta{Name: "a", Finalizers: []string{globalMacroFinalizer}},
		Spec: zabbixv1.ZabbixGlobalMacroSpec{
			ZabbixSyncSpec: zabbixv1.ZabbixSyncSpec{
				ZabbixInstanceSelector: metav1.LabelSelector{MatchLabels: map[string]string{"zabbix": "production"}},
			},
			ZabbixMacro: zabbixv1.ZabbixMacro{
				Macro: testMacro, Type: zabbixv1.ZabbixMacroText, Value: testValue, Description: testDescription,
			},
		},
	}
	for _, m := range mutate {
		m(macro)
	}
	return macro
}

func withSecretValue(macro *zabbixv1.ZabbixGlobalMacro) {
	macro.Spec.Type, macro.Spec.Value = zabbixv1.ZabbixMacroSecret, ""
	macro.Spec.ValueFrom = &zabbixv1.ZabbixSecretValueSource{
		SecretKeyRef: zabbixv1.ZabbixSecretKeySelector{Name: testSecret, Key: testSecretKey},
	}
}

func withTarget(checksum string) func(*zabbixv1.ZabbixGlobalMacro) {
	return func(macro *zabbixv1.ZabbixGlobalMacro) {
		macro.Status.Targets = []zabbixv1.ZabbixGlobalMacroTargetStatus{{
			ZabbixTargetStatus: zabbixv1.ZabbixTargetStatus{Name: testInstance, Namespace: testNamespace},
			GlobalMacroID:      testMacroID,
			ValueChecksum:      checksum,
		}}
	}
}

func valueSecret(value string) *corev1.Secret {
	return &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: testSecret, Namespace: testOperatorNS},
		Data:       map[string][]byte{testSecretKey: []byte(value)},
	}
}

func baseObjects(objects ...client.Object) []client.Object {
	instance := &zabbixv1.ZabbixInstance{ObjectMeta: metav1.ObjectMeta{
		Name: testInstance, Namespace: testNamespace, Labels: map[string]string{"zabbix": "production"},
	}}
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: zabbixapi.OperatorSecretName(testInstance), Namespace: testNamespace},
		Data: map[string][]byte{
			zabbixapi.OperatorAPITokenKey:   []byte(testToken),
			zabbixapi.OperatorConfiguredKey: []byte("true"),
		},
	}
	return append([]client.Object{instance, secret}, objects...)
}

func newTestReconciler(t *testing.T, api *fakeAPI, objects ...client.Object) (*ZabbixGlobalMacroReconciler, client.Client) {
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
		WithStatusSubresource(&zabbixv1.ZabbixGlobalMacro{}).
		WithObjects(objects...).
		WithIndex(&zabbixv1.ZabbixGlobalMacro{}, valueSecretIndex, indexValueSecret).
		Build()
	return &ZabbixGlobalMacroReconciler{
		Client:            kubeClient,
		Scheme:            scheme,
		OperatorNamespace: testOperatorNS,
		NewAPI:            func(_, _ string) (API, error) { return api, nil },
	}, kubeClient
}

func reconcileGlobalMacro(t *testing.T, reconciler *ZabbixGlobalMacroReconciler) error {
	t.Helper()
	_, err := reconciler.Reconcile(context.Background(), reconcile.Request{NamespacedName: client.ObjectKey{Name: "a"}})
	return err
}

func getGlobalMacro(t *testing.T, kubeClient client.Client) *zabbixv1.ZabbixGlobalMacro {
	t.Helper()
	macro := &zabbixv1.ZabbixGlobalMacro{}
	if err := kubeClient.Get(context.Background(), client.ObjectKey{Name: "a"}, macro); err != nil {
		t.Fatal(err)
	}
	return macro
}

func onlyTarget(t *testing.T, macro *zabbixv1.ZabbixGlobalMacro) zabbixv1.ZabbixGlobalMacroTargetStatus {
	t.Helper()
	if len(macro.Status.Targets) != 1 {
		t.Fatalf("got targets %+v, want one", macro.Status.Targets)
	}
	return macro.Status.Targets[0]
}

func params(macro, macroType, value string) map[string]any {
	return map[string]any{
		zabbixmacro.FieldMacro: macro, zabbixmacro.FieldType: macroType,
		zabbixmacro.FieldValue: value, zabbixmacro.FieldDescription: testDescription,
	}
}

func TestReconcileGlobalMacro(t *testing.T) {
	secretChecksum := zabbixmacro.Checksum(testToken, testSecretValue)
	tests := []struct {
		name         string
		macro        *zabbixv1.ZabbixGlobalMacro
		existing     []GlobalMacro
		objects      []client.Object
		wantCreate   map[string]any
		wantUpdate   map[string]any
		wantID       string
		wantChecksum string
	}{
		{
			name:       "missing macro is created",
			macro:      testGlobalMacro(),
			wantCreate: params(testMacro, zabbixmacro.TypeText, testValue),
			wantID:     "101",
		},
		{
			name:     "unchanged macro is not written",
			macro:    testGlobalMacro(),
			existing: []GlobalMacro{observed(testMacroID, testMacro, zabbixmacro.TypeText, testValue)},
			wantID:   testMacroID,
		},
		{
			name: "macro with an equivalent context is found and not written",
			macro: testGlobalMacro(func(m *zabbixv1.ZabbixGlobalMacro) {
				m.Spec.Macro = `{$SNMP_COMMUNITY:"switch"}`
			}),
			existing: []GlobalMacro{
				observed("7", "{$SNMP_COMMUNITY_V3}", zabbixmacro.TypeText, testValue),
				observed(testMacroID, "{$SNMP_COMMUNITY:switch}", zabbixmacro.TypeText, testValue),
			},
			wantID: testMacroID,
		},
		{
			name:       "manual changes are overwritten with all properties",
			macro:      testGlobalMacro(),
			existing:   []GlobalMacro{observed(testMacroID, testMacro, zabbixmacro.TypeVault, "secret/path:key")},
			wantUpdate: params(testMacro, zabbixmacro.TypeText, testValue),
			wantID:     testMacroID,
		},
		{
			name:  "macro renamed in the spec is updated by ID",
			macro: testGlobalMacro(withTarget("")),
			existing: []GlobalMacro{
				observed(testMacroID, "{$OLD_NAME}", zabbixmacro.TypeText, testValue),
			},
			wantUpdate: params(testMacro, zabbixmacro.TypeText, testValue),
			wantID:     testMacroID,
		},
		{
			name:         "secret macro is created from the Secret",
			macro:        testGlobalMacro(withSecretValue),
			objects:      []client.Object{valueSecret(testSecretValue)},
			wantCreate:   params(testMacro, zabbixmacro.TypeSecret, testSecretValue),
			wantID:       "101",
			wantChecksum: secretChecksum,
		},
		{
			name:         "unchanged secret macro is not written",
			macro:        testGlobalMacro(withSecretValue, withTarget(secretChecksum)),
			existing:     []GlobalMacro{observed(testMacroID, testMacro, zabbixmacro.TypeSecret, testSecretValue)},
			objects:      []client.Object{valueSecret(testSecretValue)},
			wantID:       testMacroID,
			wantChecksum: secretChecksum,
		},
		{
			name:         "changed Secret value is written",
			macro:        testGlobalMacro(withSecretValue, withTarget(zabbixmacro.Checksum(testToken, "old"))),
			existing:     []GlobalMacro{observed(testMacroID, testMacro, zabbixmacro.TypeSecret, "old")},
			objects:      []client.Object{valueSecret(testSecretValue)},
			wantUpdate:   params(testMacro, zabbixmacro.TypeSecret, testSecretValue),
			wantID:       testMacroID,
			wantChecksum: secretChecksum,
		},
		{
			name:         "text macro changed to secret is written",
			macro:        testGlobalMacro(withSecretValue, withTarget("")),
			existing:     []GlobalMacro{observed(testMacroID, testMacro, zabbixmacro.TypeText, testSecretValue)},
			objects:      []client.Object{valueSecret(testSecretValue)},
			wantUpdate:   params(testMacro, zabbixmacro.TypeSecret, testSecretValue),
			wantID:       testMacroID,
			wantChecksum: secretChecksum,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := newFakeAPI(tt.existing...)
			reconciler, kubeClient := newTestReconciler(t, api, baseObjects(append(tt.objects, tt.macro)...)...)
			if err := reconcileGlobalMacro(t, reconciler); err != nil {
				t.Fatal(err)
			}
			assertWrites(t, "create", api.creates, tt.wantCreate)
			assertWrites(t, "update", api.updates, tt.wantUpdate)

			macro := getGlobalMacro(t, kubeClient)
			target := onlyTarget(t, macro)
			if !target.Ready || target.GlobalMacroID != tt.wantID || target.ValueChecksum != tt.wantChecksum {
				t.Fatalf("got target %+v, want ready with ID %s and checksum %q", target, tt.wantID, tt.wantChecksum)
			}
			if !meta.IsStatusConditionTrue(macro.Status.Conditions, conditionReady) {
				t.Fatalf("got conditions %+v, want Ready", macro.Status.Conditions)
			}
			status, err := json.Marshal(macro.Status)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(status), testSecretValue) {
				t.Fatalf("status %s contains the secret value", status)
			}
		})
	}
}

func assertWrites(t *testing.T, action string, got []map[string]any, want map[string]any) {
	t.Helper()
	if want == nil {
		if len(got) != 0 {
			t.Fatalf("got %s %v, want none", action, got)
		}
		return
	}
	if len(got) != 1 || !maps.Equal(got[0], want) {
		t.Fatalf("got %s %v, want %v", action, got, want)
	}
}

func TestReconcileGlobalMacroDependencyNotReady(t *testing.T) {
	tests := []struct {
		name    string
		macro   *zabbixv1.ZabbixGlobalMacro
		objects []client.Object
		want    string
	}{
		{name: "missing Secret", macro: testGlobalMacro(withSecretValue), want: "does not exist"},
		{
			name:    "missing Secret key",
			macro:   testGlobalMacro(withSecretValue),
			objects: []client.Object{&corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: testSecret, Namespace: testOperatorNS}}},
			want:    "has no key",
		},
		{
			name:    "Secret value too long",
			macro:   testGlobalMacro(withSecretValue),
			objects: []client.Object{valueSecret(strings.Repeat("a", zabbixmacro.MaxValueLength+1))},
			want:    "at most 2048 characters",
		},
		{
			name: "invalid macro syntax",
			macro: testGlobalMacro(func(m *zabbixv1.ZabbixGlobalMacro) {
				m.Spec.Macro = `{$MACRO:"context"trailing}`
			}),
			want: "invalid user macro",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := newFakeAPI()
			reconciler, kubeClient := newTestReconciler(t, api, baseObjects(append(tt.objects, tt.macro)...)...)
			if err := reconcileGlobalMacro(t, reconciler); err != nil {
				t.Fatalf("got %v, want the dependency reported in status without an error", err)
			}
			macro := getGlobalMacro(t, kubeClient)
			target := onlyTarget(t, macro)
			if target.Ready || !strings.Contains(target.Message, tt.want) {
				t.Fatalf("got target %+v, want not ready with %q", target, tt.want)
			}
			ready := meta.FindStatusCondition(macro.Status.Conditions, conditionReady)
			if ready == nil || ready.Reason != "DependencyNotReady" {
				t.Fatalf("got Ready condition %+v, want DependencyNotReady", ready)
			}
			if len(api.creates)+len(api.updates) != 0 {
				t.Fatalf("got writes %v %v, want none", api.creates, api.updates)
			}
		})
	}
}

func TestReconcileGlobalMacroDeletion(t *testing.T) {
	tests := []struct {
		name  string
		macro *zabbixv1.ZabbixGlobalMacro
	}{
		{name: "by ID", macro: testGlobalMacro(withTarget(""))},
		{name: "by macro name", macro: testGlobalMacro()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := newFakeAPI(
				observed(testMacroID, testMacro, zabbixmacro.TypeText, testValue),
				observed("7", "{$SNMP_COMMUNITY:switch}", zabbixmacro.TypeText, testValue),
			)
			reconciler, kubeClient := newTestReconciler(t, api, baseObjects(tt.macro)...)
			if err := kubeClient.Delete(context.Background(), getGlobalMacro(t, kubeClient)); err != nil {
				t.Fatal(err)
			}
			if err := reconcileGlobalMacro(t, reconciler); err != nil {
				t.Fatal(err)
			}
			if _, ok := api.macros[testMacroID]; ok || api.deletes != 1 || len(api.macros) != 1 {
				t.Fatalf("got %d deletes and macros %v, want only %s deleted", api.deletes, api.macros, testMacro)
			}
			err := kubeClient.Get(context.Background(), client.ObjectKey{Name: "a"}, &zabbixv1.ZabbixGlobalMacro{})
			if !apierrors.IsNotFound(err) {
				t.Fatalf("got %v, want the ZabbixGlobalMacro to be removed after its finalizer", err)
			}
		})
	}
}

func TestMapValueSecret(t *testing.T) {
	other := testGlobalMacro()
	other.Name = "other"
	reconciler, _ := newTestReconciler(t, newFakeAPI(), testGlobalMacro(withSecretValue), other)
	ctx := context.Background()
	want := reconcile.Request{NamespacedName: client.ObjectKey{Name: "a"}}

	if got := reconciler.mapValueSecret(ctx, valueSecret("")); len(got) != 1 || got[0] != want {
		t.Fatalf("mapValueSecret() = %v, want %v", got, want)
	}
	elsewhere := valueSecret("")
	elsewhere.Namespace = testNamespace
	if got := reconciler.mapValueSecret(ctx, elsewhere); len(got) != 0 {
		t.Fatalf("mapValueSecret() for another namespace = %v, want none", got)
	}
}

// fakeCaller records JSON-RPC calls and returns a fixed result.
type fakeCaller struct {
	method string
	params any
	result string
}

func (c *fakeCaller) Call(_ context.Context, method string, params, out any) error {
	c.method, c.params = method, params
	return json.Unmarshal([]byte(c.result), out)
}

func TestJSONRPCAPI(t *testing.T) {
	ctx := context.Background()
	caller := &fakeCaller{result: `[{"globalmacroid":"42","macro":"{$A}","type":"1","description":"d"}]`}
	macro, err := NewAPI(caller).Get(ctx, testMacroID)
	if err != nil {
		t.Fatal(err)
	}
	want := observed(testMacroID, "{$A}", zabbixmacro.TypeSecret, "")
	want.Description = "d"
	sent := caller.params.(map[string]any)
	if caller.method != "usermacro.get" || macro == nil || *macro != want || sent["globalmacro"] != true {
		t.Fatalf("got %s %v %+v, want usermacro.get of global macros %+v", caller.method, sent, macro, want)
	}

	if _, err := NewAPI(caller).List(ctx, "A"); err != nil {
		t.Fatal(err)
	}
	search := caller.params.(map[string]any)["search"].(map[string]any)
	if search[zabbixmacro.FieldMacro] != "{$A" {
		t.Fatalf("got search %v, want the macro prefix", search)
	}

	caller = &fakeCaller{result: `{"globalmacroids":["42"]}`}
	if id, err := NewAPI(caller).Create(ctx, params("{$A}", "0", "v")); err != nil || id != testMacroID ||
		caller.method != "usermacro.createglobal" {
		t.Fatalf("Create() = %q, %v via %s", id, err, caller.method)
	}
	if err := NewAPI(caller).Update(ctx, testMacroID, params("{$A}", "0", "v")); err != nil {
		t.Fatal(err)
	}
	if sent := caller.params.([]map[string]any); caller.method != "usermacro.updateglobal" ||
		sent[0][fieldGlobalMacroID] != testMacroID {
		t.Fatalf("got %s %v, want globalmacroid in update", caller.method, caller.params)
	}
	if err := NewAPI(caller).Delete(ctx, testMacroID); err != nil || caller.method != "usermacro.deleteglobal" {
		t.Fatalf("Delete() = %v via %s", err, caller.method)
	}
}
