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

package zabbixhost

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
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
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixsync"
	"github.com/andrejshapal/zabbix-operator/internal/zabbixapi"
)

const (
	testNamespace  = "monitoring"
	testOperatorNS = "zabbix-operator"
	testInstance   = "zabbix"
	testSecret     = "example-service"
	testPSKSecret  = "host-psk"
	testHostID     = "10600"
	testPSK        = "0123456789abcdef0123456789abcdef"
	conditionReady = "Ready"
	sampleHost     = "example-service-01"
)

// fakeAPI is an in-memory Zabbix host API of a single instance. It stores the last imported
// document and exports it without secret values, as Zabbix does.
type fakeAPI struct {
	hosts    map[string]*Host
	imported []byte
	imports  [][]byte
	updates  []map[string]any
	exports  int
	deletes  int
}

func newFakeAPI() *fakeAPI {
	return &fakeAPI{hosts: map[string]*Host{}}
}

func (a *fakeAPI) Export(_ context.Context, hostID string) ([]byte, error) {
	a.exports++
	if _, ok := a.hosts[hostID]; !ok {
		return nil, fmt.Errorf("host %s does not exist", hostID)
	}
	return stripSecrets(a.imported), nil
}

func (a *fakeAPI) Import(_ context.Context, source []byte) error {
	a.imports = append(a.imports, source)
	a.imported = source
	var document struct {
		Export struct {
			Hosts []Host `json:"hosts"`
		} `json:"zabbix_export"`
	}
	if err := json.Unmarshal(source, &document); err != nil {
		return err
	}
	for _, imported := range document.Export.Hosts {
		if existing, _ := a.GetByHost(context.Background(), imported.Host); existing == nil {
			id := strconv.Itoa(10600 + len(a.hosts))
			a.hosts[id] = &Host{HostID: id, Host: imported.Host, TLSConnect: "1", TLSAccept: "1"}
		}
	}
	return nil
}

// stripSecrets removes the values of secret macros, as Zabbix does not export them.
func stripSecrets(source []byte) []byte {
	var document any
	if err := json.Unmarshal(source, &document); err != nil {
		panic(err)
	}
	var strip func(any)
	strip = func(node any) {
		switch value := node.(type) {
		case map[string]any:
			if value["type"] == "SECRET_TEXT" && value["macro"] != nil {
				delete(value, "value")
			}
			for _, child := range value {
				strip(child)
			}
		case []any:
			for _, child := range value {
				strip(child)
			}
		}
	}
	strip(document)
	out, err := json.Marshal(document)
	if err != nil {
		panic(err)
	}
	return out
}

func (a *fakeAPI) Get(_ context.Context, hostID string) (*Host, error) {
	if host, ok := a.hosts[hostID]; ok {
		copied := *host
		return &copied, nil
	}
	return nil, nil
}

func (a *fakeAPI) GetByHost(ctx context.Context, name string) (*Host, error) {
	for id, host := range a.hosts {
		if host.Host == name {
			return a.Get(ctx, id)
		}
	}
	return nil, nil
}

func (a *fakeAPI) Update(_ context.Context, params map[string]any) error {
	a.updates = append(a.updates, params)
	host, ok := a.hosts[params[fieldHostID].(string)]
	if !ok {
		return fmt.Errorf("host %v does not exist", params[fieldHostID])
	}
	for field, target := range map[string]*string{
		"host": &host.Host, fieldTLSConnect: &host.TLSConnect, fieldTLSAccept: &host.TLSAccept,
		fieldTLSIssuer: &host.TLSIssuer, fieldTLSSubject: &host.TLSSubject,
	} {
		if value, ok := params[field]; ok {
			*target = value.(string)
		}
	}
	return nil
}

func (a *fakeAPI) Delete(_ context.Context, hostID string) error {
	a.deletes++
	if _, ok := a.hosts[hostID]; !ok {
		return fmt.Errorf("host %s does not exist", hostID)
	}
	delete(a.hosts, hostID)
	return nil
}

func secret(name string, data map[string]string) *corev1.Secret {
	s := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: testOperatorNS}, Data: map[string][]byte{}}
	for key, value := range data {
		s.Data[key] = []byte(value)
	}
	return s
}

func readyTarget() zabbixv1.ZabbixTargetStatus {
	return zabbixv1.ZabbixTargetStatus{Name: testInstance, Namespace: testNamespace, Ready: true}
}

func readyGroups() []zabbixv1.ZabbixGroupTargetStatus {
	return []zabbixv1.ZabbixGroupTargetStatus{{ZabbixTargetStatus: readyTarget(), GroupID: "4"}}
}

func hostGroup() *zabbixv1.ZabbixHostGroup {
	group := &zabbixv1.ZabbixHostGroup{ObjectMeta: metav1.ObjectMeta{Name: sampleHostGroup}}
	group.Spec.Name = "Linux servers"
	group.Status.Targets = readyGroups()
	return group
}

func proxyGroup(ready bool) *zabbixv1.ZabbixProxyGroup {
	group := &zabbixv1.ZabbixProxyGroup{ObjectMeta: metav1.ObjectMeta{Name: sampleProxyGroup}}
	group.Spec.Name = "Development proxies"
	if ready {
		group.Status.Targets = readyGroups()
	}
	return group
}

func proxy(ready bool) *zabbixv1.ZabbixProxy {
	p := &zabbixv1.ZabbixProxy{ObjectMeta: metav1.ObjectMeta{Name: testProxy}}
	p.Spec.Name = "Proxy A"
	if ready {
		p.Status.Targets = []zabbixv1.ZabbixProxyTargetStatus{{ZabbixTargetStatus: readyTarget(), ProxyID: "7"}}
	}
	return p
}

func template(ready bool) *zabbixv1.ZabbixTemplate {
	t := &zabbixv1.ZabbixTemplate{ObjectMeta: metav1.ObjectMeta{Name: sampleTemplate}}
	t.Spec.Template = "Example service by HTTP"
	if ready {
		t.Status.Targets = []zabbixv1.ZabbixTemplateTargetStatus{{ZabbixTargetStatus: readyTarget(), TemplateID: "10500"}}
	}
	return t
}

// dependencies returns the ready resources referenced by the sample.
func dependencies() []client.Object {
	return []client.Object{
		hostGroup(), template(true), proxyGroup(true), secret(testSecret, map[string]string{"password": samplePassword}),
	}
}

func testHost(t *testing.T, mutate ...func(*zabbixv1.ZabbixHost)) *zabbixv1.ZabbixHost {
	t.Helper()
	host := loadSample(t)
	host.Finalizers = []string{hostFinalizer}
	host.Spec.ZabbixInstanceSelector = metav1.LabelSelector{MatchLabels: map[string]string{"zabbix": "production"}}
	for _, m := range mutate {
		m(host)
	}
	return host
}

func usePSK(host *zabbixv1.ZabbixHost) {
	host.Spec.TLSConnect = zabbixv1.ZabbixProxyPSK
	host.Spec.TLSAccept = []zabbixv1.ZabbixProxyEncryption{zabbixv1.ZabbixProxyPSK}
	host.Spec.TLSPSKIdentity = &zabbixv1.ZabbixSecretValueSource{
		SecretKeyRef: zabbixv1.ZabbixSecretKeySelector{Name: testPSKSecret, Key: "identity"},
	}
	host.Spec.TLSPSK = &zabbixv1.ZabbixSecretValueSource{
		SecretKeyRef: zabbixv1.ZabbixSecretKeySelector{Name: testPSKSecret, Key: keyPSK},
	}
}

func baseObjects(objects ...client.Object) []client.Object {
	instance := &zabbixv1.ZabbixInstance{ObjectMeta: metav1.ObjectMeta{
		Name: testInstance, Namespace: testNamespace, Labels: map[string]string{"zabbix": "production"},
	}}
	tokenSecret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: zabbixapi.OperatorSecretName(testInstance), Namespace: testNamespace},
		Data: map[string][]byte{
			zabbixapi.OperatorAPITokenKey:   []byte("token"),
			zabbixapi.OperatorConfiguredKey: []byte("true"),
		},
	}
	return append([]client.Object{instance, tokenSecret}, objects...)
}

func newTestReconciler(t *testing.T, api *fakeAPI, objects ...client.Object) (*ZabbixHostReconciler, client.Client) {
	t.Helper()
	scheme := runtime.NewScheme()
	if err := corev1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	if err := zabbixv1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	builder := fake.NewClientBuilder().
		WithScheme(scheme).
		WithStatusSubresource(&zabbixv1.ZabbixHost{}, &zabbixv1.ZabbixHostGroup{}, &zabbixv1.ZabbixTemplate{},
			&zabbixv1.ZabbixProxy{}, &zabbixv1.ZabbixProxyGroup{}).
		WithObjects(objects...)
	for index, extract := range indexes {
		builder = builder.WithIndex(&zabbixv1.ZabbixHost{}, index, extract)
	}
	kubeClient := builder.Build()
	return &ZabbixHostReconciler{
		Client:            kubeClient,
		Scheme:            scheme,
		OperatorNamespace: testOperatorNS,
		NewAPI:            func(_, _ string) (API, error) { return api, nil },
	}, kubeClient
}

func reconcileHost(t *testing.T, reconciler *ZabbixHostReconciler) {
	t.Helper()
	_, err := reconciler.Reconcile(context.Background(), reconcile.Request{NamespacedName: client.ObjectKey{Name: sampleHost}})
	if err != nil {
		t.Fatal(err)
	}
}

func getHost(t *testing.T, kubeClient client.Client) *zabbixv1.ZabbixHost {
	t.Helper()
	host := &zabbixv1.ZabbixHost{}
	if err := kubeClient.Get(context.Background(), client.ObjectKey{Name: sampleHost}, host); err != nil {
		t.Fatal(err)
	}
	return host
}

func onlyTarget(t *testing.T, host *zabbixv1.ZabbixHost) zabbixv1.ZabbixHostTargetStatus {
	t.Helper()
	if len(host.Status.Targets) != 1 {
		t.Fatalf("got targets %+v, want one", host.Status.Targets)
	}
	return host.Status.Targets[0]
}

func assertNoSecrets(t *testing.T, host *zabbixv1.ZabbixHost, secrets ...string) {
	t.Helper()
	status, err := json.Marshal(host.Status)
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range secrets {
		if strings.Contains(string(status), value) {
			t.Fatalf("status %s contains a secret value", status)
		}
	}
}

func TestReconcileHost(t *testing.T) {
	api := newFakeAPI()
	reconciler, kubeClient := newTestReconciler(t, api, baseObjects(append(dependencies(), testHost(t))...)...)

	reconcileHost(t, reconciler)
	if len(api.imports) != 1 || !strings.Contains(string(api.imports[0]), samplePassword) {
		t.Fatalf("got %d imports, want one with the resolved secret value", len(api.imports))
	}
	host := getHost(t, kubeClient)
	target := onlyTarget(t, host)
	if !target.Ready || target.HostID != testHostID || target.DocumentChecksum == "" || target.ExportChecksum == "" {
		t.Fatalf("got target %+v, want ready with the host ID and checksums", target)
	}
	if ready := meta.FindStatusCondition(host.Status.Conditions, conditionReady); ready == nil ||
		ready.Status != metav1.ConditionTrue {
		t.Fatalf("got Ready condition %+v", ready)
	}
	if len(api.updates) != 0 {
		t.Fatalf("got updates %v, want none for unencrypted hosts", api.updates)
	}
	assertNoSecrets(t, host, samplePassword)

	// Unchanged: exported, not imported.
	exports := api.exports
	reconcileHost(t, reconciler)
	if len(api.imports) != 1 || api.exports != exports+1 {
		t.Fatalf("got %d imports and %d exports, want no import of an unchanged host", len(api.imports), api.exports-exports)
	}

	// Manual changes in Zabbix are reverted, including encryption.
	api.imported = []byte(`{"zabbix_export":{"version":"7.4","hosts":[]}}`)
	api.hosts[testHostID].TLSConnect = "4"
	reconcileHost(t, reconciler)
	if len(api.imports) != 2 {
		t.Fatalf("got %d imports, want the drifted host imported again", len(api.imports))
	}
	if len(api.updates) != 1 || api.hosts[testHostID].TLSConnect != "1" {
		t.Fatalf("got updates %v, want the encryption reverted", api.updates)
	}

	// A changed secret value is imported although Zabbix does not export it.
	if err := kubeClient.Update(context.Background(),
		secret(testSecret, map[string]string{"password": "rotated"})); err != nil {
		t.Fatal(err)
	}
	reconcileHost(t, reconciler)
	if len(api.imports) != 3 || !strings.Contains(string(api.imports[2]), "rotated") {
		t.Fatalf("got %d imports, want the rotated secret imported", len(api.imports))
	}
}

func TestReconcileHostFullDriftCheck(t *testing.T) {
	api := newFakeAPI()
	host := testHost(t)
	host.Spec.FullDriftCheckPeriod = &metav1.Duration{Duration: time.Hour}
	r, c := newTestReconciler(t, api, baseObjects(append(dependencies(), host)...)...)
	reconcileHost(t, r)
	first := onlyTarget(t, getHost(t, c)).LastDriftCheck
	if first.IsZero() || api.exports != 1 {
		t.Fatal("missing initial full check")
	}
	api.imported = []byte(`{"zabbix_export":{"hosts":[]}}`)
	reconcileHost(t, r)
	host = getHost(t, c)
	if api.exports != 1 || !first.Equal(onlyTarget(t, host).LastDriftCheck) {
		t.Fatal("early resync exported or advanced the check time")
	}
	host.Annotations = map[string]string{zabbixsync.ManualRequestAnnotation: "check"}
	if err := c.Update(t.Context(), host); err != nil {
		t.Fatal(err)
	}
	reconcileHost(t, r)
	reconcileHost(t, r)
	if api.exports != 3 || len(api.imports) != 2 {
		t.Fatalf("expected one forced repair, got %d exports and %d imports", api.exports, len(api.imports))
	}
	api.hosts[testHostID].TLSConnect = "4"
	reconcileHost(t, r)
	if api.hosts[testHostID].TLSConnect != "1" {
		t.Fatal("encryption drift ignored before next scheduled check")
	}
	delete(api.hosts, testHostID)
	reconcileHost(t, r)
	if len(api.imports) != 3 {
		t.Fatal("missing host not recreated")
	}
}

func TestReconcileHostZeroDriftPeriod(t *testing.T) {
	api := newFakeAPI()
	host := testHost(t)
	host.Spec.FullDriftCheckPeriod = &metav1.Duration{}
	r, c := newTestReconciler(t, api, baseObjects(append(dependencies(), host)...)...)
	reconcileHost(t, r)
	reconcileHost(t, r)
	if api.exports != 2 || onlyTarget(t, getHost(t, c)).LastDriftCheck != nil {
		t.Fatal("zero period should export every sync without recording a timestamp")
	}
}

func TestReconcileHostRename(t *testing.T) {
	api := newFakeAPI()
	api.hosts[testHostID] = &Host{HostID: testHostID, Host: "old-name", TLSConnect: "1", TLSAccept: "1"}
	host := testHost(t)
	host.Status.Targets = []zabbixv1.ZabbixHostTargetStatus{{
		ZabbixTargetStatus: zabbixv1.ZabbixTargetStatus{Name: testInstance, Namespace: testNamespace},
		HostID:             testHostID,
	}}
	reconciler, kubeClient := newTestReconciler(t, api, baseObjects(append(dependencies(), host)...)...)
	reconcileHost(t, reconciler)
	if len(api.updates) != 1 || api.updates[0]["host"] != sampleHost {
		t.Fatalf("got updates %v, want the host renamed before the import", api.updates)
	}
	if len(api.hosts) != 1 || api.hosts[testHostID].Host != sampleHost || len(api.imports) != 1 {
		t.Fatalf("got hosts %v and %d imports, want the renamed host imported", api.hosts, len(api.imports))
	}
	if target := onlyTarget(t, getHost(t, kubeClient)); target.HostID != testHostID {
		t.Fatalf("got target %+v", target)
	}
}

func TestReconcileHostPSK(t *testing.T) {
	api := newFakeAPI()
	pskSecret := secret(testPSKSecret, map[string]string{"identity": "host-01", keyPSK: testPSK + "\n"})
	reconciler, kubeClient := newTestReconciler(t, api,
		baseObjects(append(dependencies(), pskSecret, testHost(t, usePSK))...)...)

	reconcileHost(t, reconciler)
	if len(api.updates) != 1 || api.updates[0][fieldPSK] != testPSK || api.updates[0][fieldTLSConnect] != "2" ||
		api.updates[0][fieldPSKIdentity] != "host-01" {
		t.Fatalf("got updates %v, want the PSK written", api.updates)
	}
	host := getHost(t, kubeClient)
	if onlyTarget(t, host).TLSPSKChecksum == "" {
		t.Fatal("PSK checksum is not recorded")
	}
	assertNoSecrets(t, host, testPSK, "host-01")

	reconcileHost(t, reconciler)
	if len(api.updates) != 1 {
		t.Fatalf("got %d updates, want none for an unchanged PSK", len(api.updates))
	}

	pskSecret.Data[keyPSK] = []byte(strings.ToUpper(testPSK))
	if err := kubeClient.Update(context.Background(), pskSecret); err != nil {
		t.Fatal(err)
	}
	reconcileHost(t, reconciler)
	if len(api.updates) != 2 || api.updates[1][fieldPSK] != strings.ToUpper(testPSK) {
		t.Fatalf("got updates %v, want the rotated PSK written", api.updates)
	}
}

func TestReconcileHostProxy(t *testing.T) {
	api := newFakeAPI()
	host := testHost(t, func(h *zabbixv1.ZabbixHost) {
		h.Spec.MonitoredBy = zabbixv1.ZabbixHostMonitoredByProxy
		h.Spec.ProxyGroupRef = nil
		h.Spec.ProxyRef = &zabbixv1.ZabbixProxyReference{Name: testProxy}
	})
	reconciler, _ := newTestReconciler(t, api, baseObjects(append(dependencies(), proxy(true), host)...)...)
	reconcileHost(t, reconciler)
	if len(api.imports) != 1 || !strings.Contains(string(api.imports[0]), `"proxy":{"name":"Proxy A"}`) {
		t.Fatalf("got imports %s, want the proxy by its name", api.imports)
	}
}

func TestReconcileHostInvalidSpec(t *testing.T) {
	api := newFakeAPI()
	host := testHost(t, func(h *zabbixv1.ZabbixHost) { h.Spec.Items[0].InterfaceRef = unknownInterface })
	reconciler, kubeClient := newTestReconciler(t, api, baseObjects(append(dependencies(), host)...)...)
	reconcileHost(t, reconciler)
	ready := meta.FindStatusCondition(getHost(t, kubeClient).Status.Conditions, conditionReady)
	if ready == nil || ready.Reason != "InvalidSpec" || !strings.Contains(ready.Message, "interface_ref") {
		t.Fatalf("got Ready condition %+v", ready)
	}
	if len(api.imports) != 0 {
		t.Fatal("host with an invalid spec was imported")
	}
}

func TestReconcileHostDependencyNotReady(t *testing.T) {
	deps := dependencies()
	withProxy := func(h *zabbixv1.ZabbixHost) {
		h.Spec.MonitoredBy = zabbixv1.ZabbixHostMonitoredByProxy
		h.Spec.ProxyGroupRef = nil
		h.Spec.ProxyRef = &zabbixv1.ZabbixProxyReference{Name: testProxy}
	}
	tests := []struct {
		name        string
		mutate      func(*zabbixv1.ZabbixHost)
		objects     []client.Object
		wantMessage string
	}{
		{name: "missing host group", objects: deps[1:],
			wantMessage: `ZabbixHostGroup "zabbixhostgroup-sample" does not exist`},
		{name: "template not ready", objects: []client.Object{deps[0], template(false), deps[2], deps[3]},
			wantMessage: `ZabbixTemplate "example-service-by-http" is not ready`},
		{name: "proxy group not ready", objects: []client.Object{deps[0], deps[1], proxyGroup(false), deps[3]},
			wantMessage: `ZabbixProxyGroup "dev" is not ready`},
		{name: "proxy not ready", mutate: withProxy, objects: append(dependencies(), proxy(false)),
			wantMessage: `ZabbixProxy "proxy" is not ready`},
		{name: "missing macro Secret", objects: deps[:3],
			wantMessage: "Secret zabbix-operator/example-service does not exist"},
		{name: "missing PSK Secret", mutate: usePSK, objects: dependencies(),
			wantMessage: "Secret zabbix-operator/host-psk does not exist"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			api := newFakeAPI()
			var mutate []func(*zabbixv1.ZabbixHost)
			if test.mutate != nil {
				mutate = append(mutate, test.mutate)
			}
			reconciler, kubeClient := newTestReconciler(t, api, baseObjects(append(test.objects, testHost(t, mutate...))...)...)
			reconcileHost(t, reconciler)
			if len(api.imports) != 0 {
				t.Fatal("host was imported although a dependency is not ready")
			}
			got := getHost(t, kubeClient)
			target := onlyTarget(t, got)
			if target.Ready || !strings.Contains(target.Message, test.wantMessage) {
				t.Fatalf("got target %+v, want message %q", target, test.wantMessage)
			}
			ready := meta.FindStatusCondition(got.Status.Conditions, conditionReady)
			if ready == nil || ready.Status != metav1.ConditionFalse || ready.Reason != "DependencyNotReady" {
				t.Fatalf("got Ready condition %+v, want DependencyNotReady", ready)
			}
		})
	}
}

func TestReconcileHostDeletion(t *testing.T) {
	for _, test := range []struct {
		name   string
		hostID string
	}{
		{name: "by ID", hostID: testHostID},
		{name: "by host name after the ID was lost"},
	} {
		t.Run(test.name, func(t *testing.T) {
			api := newFakeAPI()
			api.hosts[testHostID] = &Host{HostID: testHostID, Host: sampleHost}
			host := testHost(t)
			host.Status.Targets = []zabbixv1.ZabbixHostTargetStatus{{
				ZabbixTargetStatus: zabbixv1.ZabbixTargetStatus{Name: testInstance, Namespace: testNamespace},
				HostID:             test.hostID,
			}}
			reconciler, kubeClient := newTestReconciler(t, api, baseObjects(host)...)
			if err := kubeClient.Delete(context.Background(), getHost(t, kubeClient)); err != nil {
				t.Fatal(err)
			}
			reconcileHost(t, reconciler)
			if api.deletes != 1 || len(api.hosts) != 0 {
				t.Fatalf("got %d deletes and hosts %v, want the host deleted", api.deletes, api.hosts)
			}
			err := kubeClient.Get(context.Background(), client.ObjectKey{Name: sampleHost}, &zabbixv1.ZabbixHost{})
			if !apierrors.IsNotFound(err) {
				t.Fatalf("got %v, want the ZabbixHost removed after its finalizer", err)
			}
		})
	}
}

func TestMapDependencies(t *testing.T) {
	host := testHost(t, usePSK)
	reconciler, _ := newTestReconciler(t, newFakeAPI(), host)
	ctx := context.Background()
	for _, test := range []struct {
		name  string
		index string
		ref   string
		want  int
	}{
		{name: "host group", index: hostGroupRefIndex, ref: sampleHostGroup, want: 1},
		{name: "template", index: templateRefIndex, ref: sampleTemplate, want: 1},
		{name: "proxy group", index: proxyGroupRefIndex, ref: sampleProxyGroup, want: 1},
		{name: "proxy", index: proxyRefIndex, ref: testProxy, want: 0},
		{name: "macro Secret", index: secretIndex, ref: testSecret, want: 1},
		{name: "PSK Secret", index: secretIndex, ref: testPSKSecret, want: 1},
	} {
		if got := reconciler.listReferencing(ctx, test.index, test.ref); len(got) != test.want {
			t.Errorf("%s: got %v, want %d requests", test.name, got, test.want)
		}
	}
	secretObject := secret(testPSKSecret, nil)
	if got := reconciler.mapSecret(ctx, secretObject); len(got) != 1 || got[0].Name != sampleHost {
		t.Errorf("got %v, want the host using the Secret", got)
	}
	secretObject.Namespace = "other"
	if got := reconciler.mapSecret(ctx, secretObject); len(got) != 0 {
		t.Errorf("got %v, want Secrets outside the operator namespace ignored", got)
	}
}
