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

package zabbixproxy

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
	"github.com/andrejshapal/zabbix-operator/internal/zabbixapi"
)

const (
	testName          = "proxy-a"
	testNamespace     = "monitoring"
	testOperatorNS    = "zabbix-operator"
	testInstance      = "zabbix"
	testProxyGroup    = "eu"
	testPSKSecret     = "proxy-psk"
	testPSKIdentity   = "proxy-a-identity"
	testPSK           = "0123456789abcdef0123456789abcdef"
	testLocalAddress  = "10.0.0.5"
	testProxyID       = "42"
	testZabbixGroupID = "7"
	keyIdentity       = "identity"
	keyPSK            = "psk"
	conditionReady    = "Ready"
	testDescription   = "EU proxy"
	testAllowed       = "10.0.0.0/24"
	testAddress       = "proxy.example.com"
	testIssuer        = "CN=CA"
	testSubject       = "CN=proxy"
	testPeerAddress   = "10.0.0.1"
)

// fakeAPI is an in-memory Zabbix proxy API of a single instance.
type fakeAPI struct {
	proxies map[string]Proxy
	nextID  int
	creates []Proxy
	updates []Proxy
	deletes int
}

func newFakeAPI(proxies ...Proxy) *fakeAPI {
	api := &fakeAPI{proxies: make(map[string]Proxy), nextID: 100}
	for _, proxy := range proxies {
		api.proxies[proxy[fieldProxyID]] = proxy
	}
	return api
}

func (a *fakeAPI) Get(_ context.Context, proxyID string) (Proxy, error) {
	if proxy, ok := a.proxies[proxyID]; ok {
		return maps.Clone(proxy), nil
	}
	return nil, nil
}

func (a *fakeAPI) GetByName(_ context.Context, name string) (Proxy, error) {
	for _, proxy := range a.proxies {
		if proxy[fieldName] == name {
			return maps.Clone(proxy), nil
		}
	}
	return nil, nil
}

// stored drops write-only properties, as Zabbix never returns them.
func stored(proxy Proxy) Proxy {
	proxy = writable(proxy)
	delete(proxy, fieldPSKIdentity)
	delete(proxy, fieldPSK)
	return proxy
}

func (a *fakeAPI) Create(_ context.Context, proxy Proxy) (string, error) {
	a.creates = append(a.creates, maps.Clone(proxy))
	a.nextID++
	created := stored(proxy)
	created[fieldProxyID], created[fieldState], created[fieldLastAccess] = strconv.Itoa(a.nextID), "0", "0"
	a.proxies[created[fieldProxyID]] = created
	return created[fieldProxyID], nil
}

func (a *fakeAPI) Update(_ context.Context, proxy Proxy) error {
	a.updates = append(a.updates, maps.Clone(proxy))
	current, ok := a.proxies[proxy[fieldProxyID]]
	if !ok {
		return fmt.Errorf("proxy %s does not exist", proxy[fieldProxyID])
	}
	maps.Copy(current, stored(proxy))
	return nil
}

func (a *fakeAPI) Delete(_ context.Context, proxyID string) error {
	a.deletes++
	delete(a.proxies, proxyID)
	return nil
}

func testProxy(mutate ...func(*zabbixv1.ZabbixProxy)) *zabbixv1.ZabbixProxy {
	proxy := &zabbixv1.ZabbixProxy{
		ObjectMeta: metav1.ObjectMeta{Name: "a", Finalizers: []string{proxyFinalizer}},
		Spec: zabbixv1.ZabbixProxySpec{
			ZabbixSyncSpec: zabbixv1.ZabbixSyncSpec{
				ZabbixInstanceSelector: metav1.LabelSelector{MatchLabels: map[string]string{"zabbix": "production"}},
			},
			Name:             testName,
			OperatingMode:    zabbixv1.ZabbixProxyActive,
			Description:      testDescription,
			AllowedAddresses: testAllowed,
		},
	}
	for _, m := range mutate {
		m(proxy)
	}
	return proxy
}

func withPSK(proxy *zabbixv1.ZabbixProxy) {
	proxy.Spec.TLSAccept = []zabbixv1.ZabbixProxyEncryption{zabbixv1.ZabbixProxyPSK}
	proxy.Spec.TLSPSKIdentity = &zabbixv1.ZabbixSecretValueSource{
		SecretKeyRef: zabbixv1.ZabbixSecretKeySelector{Name: testPSKSecret, Key: keyIdentity}}
	proxy.Spec.TLSPSK = &zabbixv1.ZabbixSecretValueSource{
		SecretKeyRef: zabbixv1.ZabbixSecretKeySelector{Name: testPSKSecret, Key: keyPSK}}
}

func withProxyGroup(proxy *zabbixv1.ZabbixProxy) {
	proxy.Spec.ProxyGroupRef = &zabbixv1.ZabbixProxyGroupReference{Name: testProxyGroup}
	proxy.Spec.LocalAddress = testLocalAddress
}

func pskSecret(identity, psk string) *corev1.Secret {
	return &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: testPSKSecret, Namespace: testOperatorNS},
		Data:       map[string][]byte{keyIdentity: []byte(identity), keyPSK: []byte(psk)},
	}
}

func readyProxyGroup(groupID string) *zabbixv1.ZabbixProxyGroup {
	group := &zabbixv1.ZabbixProxyGroup{ObjectMeta: metav1.ObjectMeta{Name: testProxyGroup}}
	if groupID != "" {
		group.Status.Targets = []zabbixv1.ZabbixGroupTargetStatus{{
			ZabbixTargetStatus: zabbixv1.ZabbixTargetStatus{Name: testInstance, Namespace: testNamespace, Ready: true},
			GroupID:            groupID,
		}}
	}
	return group
}

func baseObjects(objects ...client.Object) []client.Object {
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
	return append([]client.Object{instance, secret}, objects...)
}

func newTestReconciler(t *testing.T, api *fakeAPI, objects ...client.Object) (*ZabbixProxyReconciler, client.Client) {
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
		WithStatusSubresource(&zabbixv1.ZabbixProxy{}, &zabbixv1.ZabbixProxyGroup{}).
		WithObjects(objects...).
		WithIndex(&zabbixv1.ZabbixProxy{}, proxyGroupRefIndex, indexProxyGroupRef).
		WithIndex(&zabbixv1.ZabbixProxy{}, pskSecretIndex, indexPSKSecrets).
		Build()
	return &ZabbixProxyReconciler{
		Client:            kubeClient,
		Scheme:            scheme,
		OperatorNamespace: testOperatorNS,
		NewAPI:            func(_, _ string) (API, error) { return api, nil },
	}, kubeClient
}

func reconcileProxy(t *testing.T, reconciler *ZabbixProxyReconciler) error {
	t.Helper()
	_, err := reconciler.Reconcile(context.Background(), reconcile.Request{NamespacedName: client.ObjectKey{Name: "a"}})
	return err
}

func getProxy(t *testing.T, kubeClient client.Client) *zabbixv1.ZabbixProxy {
	t.Helper()
	proxy := &zabbixv1.ZabbixProxy{}
	if err := kubeClient.Get(context.Background(), client.ObjectKey{Name: "a"}, proxy); err != nil {
		t.Fatal(err)
	}
	return proxy
}

func onlyTarget(t *testing.T, proxy *zabbixv1.ZabbixProxy) zabbixv1.ZabbixProxyTargetStatus {
	t.Helper()
	if len(proxy.Status.Targets) != 1 {
		t.Fatalf("got targets %+v, want one", proxy.Status.Targets)
	}
	return proxy.Status.Targets[0]
}

func assertNoSecrets(t *testing.T, proxy *zabbixv1.ZabbixProxy) {
	t.Helper()
	status, err := json.Marshal(proxy.Status)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{testPSK, testPSKIdentity} {
		if strings.Contains(string(status), secret) {
			t.Fatalf("status %s contains a secret value", status)
		}
	}
}

func activeProxy(mutate func(Proxy)) Proxy {
	proxy := Proxy{
		fieldProxyID: testProxyID, fieldName: testName, fieldProxyGroupID: "0", "local_address": "", "local_port": "10051",
		fieldOperatingMode: modeActive, fieldDescription: testDescription, fieldAllowed: testAllowed,
		"address": "127.0.0.1", "port": "10051", fieldTLSConnect: "1", fieldTLSAccept: "1", "tls_issuer": "",
		"tls_subject": "", fieldCustomTimeouts: "0", fieldState: "2", fieldVersion: "70400", fieldCompatibility: "1",
		fieldLastAccess: "1700000000",
	}
	if mutate != nil {
		mutate(proxy)
	}
	return proxy
}

func TestReconcileProxy(t *testing.T) {
	tests := []struct {
		name        string
		proxy       *zabbixv1.ZabbixProxy
		existing    []Proxy
		objects     []client.Object
		wantCreate  Proxy
		wantUpdate  Proxy
		wantProxyID string
	}{
		{
			name:  "missing active proxy is created without passive and proxy group properties",
			proxy: testProxy(),
			wantCreate: Proxy{
				fieldName: testName, fieldProxyGroupID: "0", fieldOperatingMode: modeActive, fieldDescription: testDescription,
				fieldAllowed: testAllowed, fieldTLSAccept: "1", fieldCustomTimeouts: "0",
			},
			wantProxyID: "101",
		},
		{
			name: "missing passive proxy is created with certificate and custom timeouts",
			proxy: testProxy(func(p *zabbixv1.ZabbixProxy) {
				p.Spec.OperatingMode, p.Spec.AllowedAddresses = zabbixv1.ZabbixProxyPassive, ""
				p.Spec.Address, p.Spec.TLSConnect = testAddress, zabbixv1.ZabbixProxyCertificate
				p.Spec.TLSIssuer, p.Spec.TLSSubject = testIssuer, testSubject
				p.Spec.CustomTimeouts = &zabbixv1.ZabbixProxyTimeouts{
					ZabbixAgent: "3s", SimpleCheck: "3s", SNMPAgent: "3s", ExternalCheck: "3s", DBMonitor: "3s",
					HTTPAgent: "3s", SSHAgent: "3s", TelnetAgent: "3s", Script: "3s", Browser: "60s",
				}
			}),
			wantCreate: Proxy{
				fieldName: testName, fieldProxyGroupID: "0", fieldOperatingMode: modePassive, fieldDescription: testDescription,
				"address": testAddress, "port": "10051", fieldTLSConnect: "4", "tls_issuer": testIssuer,
				"tls_subject": testSubject, fieldCustomTimeouts: "1", "timeout_zabbix_agent": "3s",
				"timeout_simple_check": "3s", "timeout_snmp_agent": "3s", "timeout_external_check": "3s",
				"timeout_db_monitor": "3s", "timeout_http_agent": "3s", "timeout_ssh_agent": "3s",
				"timeout_telnet_agent": "3s", "timeout_script": "3s", "timeout_browser": "60s",
			},
			wantProxyID: "101",
		},
		{
			name:        "unchanged proxy is not written",
			proxy:       testProxy(),
			existing:    []Proxy{activeProxy(nil)},
			wantProxyID: testProxyID,
		},
		{
			name:  "manual changes are overwritten with all desired properties",
			proxy: testProxy(),
			existing: []Proxy{activeProxy(func(p Proxy) {
				p[fieldDescription], p[fieldTLSAccept] = "changed", "3"
			})},
			wantUpdate: Proxy{
				fieldProxyID: testProxyID, fieldName: testName, fieldProxyGroupID: "0", fieldOperatingMode: modeActive,
				fieldDescription: testDescription, fieldAllowed: testAllowed, fieldTLSAccept: "1", fieldCustomTimeouts: "0",
			},
			wantProxyID: testProxyID,
		},
		{
			name:     "proxy group reference is resolved to the Zabbix ID in the instance",
			proxy:    testProxy(withProxyGroup),
			existing: []Proxy{activeProxy(nil)},
			objects:  []client.Object{readyProxyGroup(testZabbixGroupID)},
			wantUpdate: Proxy{
				fieldProxyID: testProxyID, fieldName: testName, fieldProxyGroupID: testZabbixGroupID,
				"local_address": testLocalAddress, "local_port": "10051", fieldOperatingMode: modeActive,
				fieldDescription: testDescription, fieldAllowed: testAllowed, fieldTLSAccept: "1", fieldCustomTimeouts: "0",
			},
			wantProxyID: testProxyID,
		},
		{
			name:  "PSK is read from the operator namespace when the proxy is created",
			proxy: testProxy(withPSK),
			objects: []client.Object{pskSecret(testPSKIdentity, testPSK+"\n"),
				// A Secret with the same name in another namespace is ignored.
				&corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: testPSKSecret, Namespace: testNamespace}}},
			wantCreate: Proxy{
				fieldName: testName, fieldProxyGroupID: "0", fieldOperatingMode: modeActive, fieldDescription: testDescription,
				fieldAllowed: testAllowed, fieldTLSAccept: "2", fieldCustomTimeouts: "0",
				fieldPSKIdentity: testPSKIdentity, fieldPSK: testPSK,
			},
			wantProxyID: "101",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			api := newFakeAPI(test.existing...)
			if test.wantProxyID == testProxyID {
				test.proxy.Status.Targets = []zabbixv1.ZabbixProxyTargetStatus{{
					ZabbixTargetStatus: zabbixv1.ZabbixTargetStatus{Name: testInstance, Namespace: testNamespace},
					ProxyID:            testProxyID,
				}}
			}
			reconciler, kubeClient := newTestReconciler(t, api, baseObjects(append(test.objects, test.proxy)...)...)
			if err := reconcileProxy(t, reconciler); err != nil {
				t.Fatalf("Reconcile() error = %v", err)
			}
			assertWrites(t, api.creates, test.wantCreate, "create")
			assertWrites(t, api.updates, test.wantUpdate, "update")

			proxy := getProxy(t, kubeClient)
			target := onlyTarget(t, proxy)
			if !target.Ready || target.ProxyID != test.wantProxyID {
				t.Fatalf("got target %+v, want ready proxy %s", target, test.wantProxyID)
			}
			if test.proxy.Spec.ProxyGroupRef != nil && target.ProxyGroupID != testZabbixGroupID {
				t.Fatalf("got proxy group ID %q, want %q", target.ProxyGroupID, testZabbixGroupID)
			}
			assertNoSecrets(t, proxy)

			// A second reconciliation finds the proxy in sync.
			creates, updates := len(api.creates), len(api.updates)
			if err := reconcileProxy(t, reconciler); err != nil {
				t.Fatalf("second Reconcile() error = %v", err)
			}
			if len(api.creates) != creates || len(api.updates) != updates {
				t.Fatalf("second reconciliation wrote to Zabbix: creates %v, updates %v", api.creates, api.updates)
			}
		})
	}
}

func assertWrites(t *testing.T, got []Proxy, want Proxy, action string) {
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

func TestReconcileProxyObservedStatus(t *testing.T) {
	api := newFakeAPI(activeProxy(nil))
	proxy := testProxy()
	reconciler, kubeClient := newTestReconciler(t, api, baseObjects(proxy)...)
	if err := reconcileProxy(t, reconciler); err != nil {
		t.Fatal(err)
	}
	target := onlyTarget(t, getProxy(t, kubeClient))
	if target.ProxyID != testProxyID || target.ProxyGroupID != "0" || target.State != "2" ||
		target.Version != "70400" || target.Compatibility != "1" || target.LastAccess == nil ||
		target.LastAccess.Unix() != 1700000000 || target.TLSPSKChecksum != "" {
		t.Fatalf("got target %+v", target)
	}
}

func TestReconcileProxyPSKChanges(t *testing.T) {
	api := newFakeAPI()
	reconciler, kubeClient := newTestReconciler(t, api, baseObjects(testProxy(withPSK), pskSecret(testPSKIdentity, testPSK))...)
	if err := reconcileProxy(t, reconciler); err != nil {
		t.Fatal(err)
	}
	checksum := onlyTarget(t, getProxy(t, kubeClient)).TLSPSKChecksum
	if checksum == "" {
		t.Fatal("got no PSK checksum")
	}

	// A changed Secret is written even though Zabbix reports no difference.
	secret := pskSecret(testPSKIdentity, strings.Repeat("f", 64))
	if err := kubeClient.Update(context.Background(), secret); err != nil {
		t.Fatal(err)
	}
	if err := reconcileProxy(t, reconciler); err != nil {
		t.Fatal(err)
	}
	if len(api.updates) != 1 || api.updates[0][fieldPSK] != strings.Repeat("f", 64) ||
		api.updates[0][fieldPSKIdentity] != testPSKIdentity {
		t.Fatalf("got updates %v, want one PSK update", api.updates)
	}
	proxy := getProxy(t, kubeClient)
	if got := onlyTarget(t, proxy).TLSPSKChecksum; got == checksum || got == "" {
		t.Fatalf("got checksum %q, want a new checksum", got)
	}
	assertNoSecrets(t, proxy)

	// PSK is written again when it was disabled in Zabbix, which clears it.
	api.proxies["101"][fieldTLSAccept] = "1"
	if err := reconcileProxy(t, reconciler); err != nil {
		t.Fatal(err)
	}
	if len(api.updates) != 2 || api.updates[1][fieldPSK] == "" || api.updates[1][fieldTLSAccept] != "2" {
		t.Fatalf("got updates %v, want PSK to be written again", api.updates)
	}
}

func TestReconcileProxyDependencyNotReady(t *testing.T) {
	notReadyGroup := readyProxyGroup(testZabbixGroupID)
	notReadyGroup.Status.Targets[0].Ready = false
	tests := []struct {
		name        string
		proxy       *zabbixv1.ZabbixProxy
		objects     []client.Object
		wantMessage string
	}{
		{name: "missing proxy group", proxy: testProxy(withProxyGroup),
			wantMessage: `ZabbixProxyGroup "eu" does not exist`},
		{name: "proxy group not reconciled to the instance", proxy: testProxy(withProxyGroup),
			objects: []client.Object{readyProxyGroup("")}, wantMessage: `ZabbixProxyGroup "eu" is not ready`},
		{name: "proxy group failing in the instance", proxy: testProxy(withProxyGroup),
			objects: []client.Object{notReadyGroup}, wantMessage: `ZabbixProxyGroup "eu" is not ready`},
		{name: "missing PSK Secret", proxy: testProxy(withPSK), wantMessage: "Secret zabbix-operator/proxy-psk does not exist"},
		{name: "missing PSK key", proxy: testProxy(withPSK),
			objects:     []client.Object{&corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: testPSKSecret, Namespace: testOperatorNS}}},
			wantMessage: `has no key "identity"`},
		{name: "invalid PSK", proxy: testProxy(withPSK), objects: []client.Object{pskSecret(testPSKIdentity, "not-hex")},
			wantMessage: "must have 32-512 hexadecimal digits"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			api := newFakeAPI()
			reconciler, kubeClient := newTestReconciler(t, api, baseObjects(append(test.objects, test.proxy)...)...)
			// Dependency errors are not retried with backoff; watches trigger the next attempt.
			if err := reconcileProxy(t, reconciler); err != nil {
				t.Fatalf("Reconcile() error = %v, want nil", err)
			}
			if len(api.creates)+len(api.updates) != 0 {
				t.Fatal("proxy was written although a dependency is not ready")
			}
			proxy := getProxy(t, kubeClient)
			target := onlyTarget(t, proxy)
			if target.Ready || !strings.Contains(target.Message, test.wantMessage) {
				t.Fatalf("got target %+v, want message %q", target, test.wantMessage)
			}
			ready := meta.FindStatusCondition(proxy.Status.Conditions, conditionReady)
			if ready == nil || ready.Status != metav1.ConditionFalse || ready.Reason != "DependencyNotReady" {
				t.Fatalf("got Ready condition %+v, want DependencyNotReady", ready)
			}
			assertNoSecrets(t, proxy)
		})
	}
}

func TestReconcileProxyDeletion(t *testing.T) {
	api := newFakeAPI(activeProxy(nil))
	proxy := testProxy()
	proxy.Status.Targets = []zabbixv1.ZabbixProxyTargetStatus{{
		ZabbixTargetStatus: zabbixv1.ZabbixTargetStatus{Name: testInstance, Namespace: testNamespace},
		ProxyID:            testProxyID,
	}}
	reconciler, kubeClient := newTestReconciler(t, api, baseObjects(proxy)...)
	if err := kubeClient.Delete(context.Background(), getProxy(t, kubeClient)); err != nil {
		t.Fatal(err)
	}
	if err := reconcileProxy(t, reconciler); err != nil {
		t.Fatal(err)
	}
	if api.deletes != 1 || len(api.proxies) != 0 {
		t.Fatalf("got %d deletes and proxies %v, want the proxy deleted", api.deletes, api.proxies)
	}
	err := kubeClient.Get(context.Background(), client.ObjectKey{Name: "a"}, &zabbixv1.ZabbixProxy{})
	if !apierrors.IsNotFound(err) {
		t.Fatalf("got %v, want the ZabbixProxy to be removed after its finalizer", err)
	}
}

func TestMapDependencies(t *testing.T) {
	other := testProxy()
	other.Name = "other"
	reconciler, _ := newTestReconciler(t, newFakeAPI(), testProxy(withProxyGroup, withPSK), other)
	ctx := context.Background()
	want := []reconcile.Request{{NamespacedName: client.ObjectKey{Name: "a"}}}

	if got := reconciler.mapProxyGroup(ctx, readyProxyGroup("")); len(got) != 1 || got[0] != want[0] {
		t.Fatalf("mapProxyGroup() = %v, want %v", got, want)
	}
	if got := reconciler.mapPSKSecret(ctx, pskSecret("", "")); len(got) != 1 || got[0] != want[0] {
		t.Fatalf("mapPSKSecret() = %v, want %v", got, want)
	}
	elsewhere := pskSecret("", "")
	elsewhere.Namespace = testNamespace
	if got := reconciler.mapPSKSecret(ctx, elsewhere); len(got) != 0 {
		t.Fatalf("mapPSKSecret() for another namespace = %v, want none", got)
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
	caller := &fakeCaller{result: `[{"proxyid":"42","name":"p","proxy_groupid":null,"state":2,"version":70400}]`}
	proxy, err := NewAPI(caller).Get(ctx, testProxyID)
	if err != nil {
		t.Fatal(err)
	}
	want := Proxy{fieldProxyID: testProxyID, fieldName: "p", fieldProxyGroupID: "", fieldState: "2", fieldVersion: "70400"}
	if caller.method != "proxy.get" || !maps.Equal(proxy, want) {
		t.Fatalf("got %s %v, want proxy.get %v", caller.method, proxy, want)
	}

	caller = &fakeCaller{result: `{"proxyids":["42"]}`}
	params := Proxy{fieldName: "p", fieldState: "2", fieldProxyID: "1"}
	if id, err := NewAPI(caller).Create(ctx, params); err != nil || id != testProxyID {
		t.Fatalf("Create() = %q, %v", id, err)
	}
	if sent := caller.params.([]Proxy); caller.method != "proxy.create" || !maps.Equal(sent[0], Proxy{fieldName: "p"}) {
		t.Fatalf("got %s %v, want read-only properties removed", caller.method, caller.params)
	}
	if err := NewAPI(caller).Update(ctx, params); err != nil {
		t.Fatal(err)
	}
	if sent := caller.params.([]Proxy); caller.method != "proxy.update" ||
		!maps.Equal(sent[0], Proxy{fieldName: "p", fieldProxyID: "1"}) {
		t.Fatalf("got %s %v, want proxyid kept for update", caller.method, caller.params)
	}
	if err := NewAPI(caller).Delete(ctx, testProxyID); err != nil || caller.method != "proxy.delete" {
		t.Fatalf("Delete() = %v via %s", err, caller.method)
	}
}
