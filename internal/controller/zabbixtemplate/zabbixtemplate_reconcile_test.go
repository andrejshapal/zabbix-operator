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

package zabbixtemplate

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
	testTemplateID = "10500"
	conditionReady = "Ready"
	linkedName     = "linked"
	linkedTemplate = "Linked template"
)

// fakeAPI is an in-memory Zabbix template API of a single instance. It stores the last imported
// document and exports it without secret values, as Zabbix does.
type fakeAPI struct {
	templates map[string]*Template
	imported  []byte
	imports   [][]byte
	exports   int
	deletes   int
}

func newFakeAPI() *fakeAPI {
	return &fakeAPI{templates: map[string]*Template{}}
}

func (a *fakeAPI) Export(_ context.Context, templateID string) ([]byte, error) {
	a.exports++
	if _, ok := a.templates[templateID]; !ok {
		return nil, fmt.Errorf("template %s does not exist", templateID)
	}
	return stripSecrets(a.imported), nil
}

func (a *fakeAPI) Import(_ context.Context, source []byte) error {
	a.imports = append(a.imports, source)
	a.imported = source
	var document struct {
		Export struct {
			Templates []struct {
				UUID string `json:"uuid"`
				Host string `json:"template"`
			} `json:"templates"`
		} `json:"zabbix_export"`
	}
	if err := json.Unmarshal(source, &document); err != nil {
		return err
	}
	for _, imported := range document.Export.Templates {
		existing, _ := a.GetByUUID(context.Background(), imported.UUID)
		if existing == nil {
			existing = &Template{TemplateID: strconv.Itoa(10500 + len(a.templates))}
			a.templates[existing.TemplateID] = existing
		}
		existing.UUID = imported.UUID
		existing.Host = imported.Host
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
				delete(value, keyValue)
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

func (a *fakeAPI) Get(_ context.Context, templateID string) (*Template, error) {
	if template, ok := a.templates[templateID]; ok {
		copied := *template
		return &copied, nil
	}
	return nil, nil
}

func (a *fakeAPI) GetByUUID(ctx context.Context, uuid string) (*Template, error) {
	return a.lookup(ctx, func(t *Template) bool { return t.UUID == uuid })
}

func (a *fakeAPI) GetByHost(ctx context.Context, host string) (*Template, error) {
	return a.lookup(ctx, func(t *Template) bool { return t.Host == host })
}

func (a *fakeAPI) lookup(ctx context.Context, match func(*Template) bool) (*Template, error) {
	for id, template := range a.templates {
		if match(template) {
			return a.Get(ctx, id)
		}
	}
	return nil, nil
}

func (a *fakeAPI) Delete(_ context.Context, templateID string) error {
	a.deletes++
	if _, ok := a.templates[templateID]; !ok {
		return fmt.Errorf("template %s does not exist", templateID)
	}
	delete(a.templates, templateID)
	return nil
}

func secret(password string) *corev1.Secret {
	return &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: testSecret, Namespace: testOperatorNS},
		Data:       map[string][]byte{"password": []byte(password)},
	}
}

func readyTarget() zabbixv1.ZabbixTargetStatus {
	return zabbixv1.ZabbixTargetStatus{Name: testInstance, Namespace: testNamespace, Ready: true}
}

func templateGroup(zabbixName string, ready bool) *zabbixv1.ZabbixTemplateGroup {
	group := &zabbixv1.ZabbixTemplateGroup{ObjectMeta: metav1.ObjectMeta{Name: sampleGroup}}
	group.Spec.Name = zabbixName
	if ready {
		group.Status.Targets = []zabbixv1.ZabbixGroupTargetStatus{{ZabbixTargetStatus: readyTarget(), GroupID: "3"}}
	}
	return group
}

func hostGroup(zabbixName string) *zabbixv1.ZabbixHostGroup {
	group := &zabbixv1.ZabbixHostGroup{ObjectMeta: metav1.ObjectMeta{Name: sampleHostGroup}}
	group.Spec.Name = zabbixName
	group.Status.Targets = []zabbixv1.ZabbixGroupTargetStatus{{ZabbixTargetStatus: readyTarget(), GroupID: "4"}}
	return group
}

func linked(ready bool) *zabbixv1.ZabbixTemplate {
	template := &zabbixv1.ZabbixTemplate{ObjectMeta: metav1.ObjectMeta{Name: linkedName}}
	template.Spec.Template = linkedTemplate
	template.Spec.TemplateGroupRefs = []zabbixv1.ZabbixTemplateGroupReference{{Name: sampleGroup}}
	if ready {
		template.Status.Targets = []zabbixv1.ZabbixTemplateTargetStatus{{ZabbixTargetStatus: readyTarget(), TemplateID: "10400"}}
	}
	return template
}

// dependencies returns the ready resources referenced by the sample.
func dependencies() []client.Object {
	return []client.Object{
		templateGroup("Linux templates", true),
		hostGroup("Linux servers"),
		secret(samplePassword),
	}
}

func testTemplate(t *testing.T, mutate ...func(*zabbixv1.ZabbixTemplate)) *zabbixv1.ZabbixTemplate {
	t.Helper()
	template := loadSample(t)
	template.Finalizers = []string{templateFinalizer}
	template.Spec.ZabbixInstanceSelector = metav1.LabelSelector{MatchLabels: map[string]string{"zabbix": "production"}}
	for _, m := range mutate {
		m(template)
	}
	return template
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

func newTestReconciler(t *testing.T, api *fakeAPI, objects ...client.Object) (*ZabbixTemplateReconciler, client.Client) {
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
		WithStatusSubresource(&zabbixv1.ZabbixTemplate{}, &zabbixv1.ZabbixTemplateGroup{}, &zabbixv1.ZabbixHostGroup{}).
		WithObjects(objects...)
	for index, extract := range indexes {
		builder = builder.WithIndex(&zabbixv1.ZabbixTemplate{}, index, extract)
	}
	kubeClient := builder.Build()
	return &ZabbixTemplateReconciler{
		Client:            kubeClient,
		Scheme:            scheme,
		OperatorNamespace: testOperatorNS,
		NewAPI:            func(_, _ string) (API, error) { return api, nil },
	}, kubeClient
}

func reconcileTemplate(t *testing.T, reconciler *ZabbixTemplateReconciler, name string) error {
	t.Helper()
	_, err := reconciler.Reconcile(context.Background(), reconcile.Request{NamespacedName: client.ObjectKey{Name: name}})
	return err
}

func getTemplate(t *testing.T, kubeClient client.Client, name string) *zabbixv1.ZabbixTemplate {
	t.Helper()
	template := &zabbixv1.ZabbixTemplate{}
	if err := kubeClient.Get(context.Background(), client.ObjectKey{Name: name}, template); err != nil {
		t.Fatal(err)
	}
	return template
}

func onlyTarget(t *testing.T, template *zabbixv1.ZabbixTemplate) zabbixv1.ZabbixTemplateTargetStatus {
	t.Helper()
	if len(template.Status.Targets) != 1 {
		t.Fatalf("got targets %+v, want one", template.Status.Targets)
	}
	return template.Status.Targets[0]
}

func assertNoSecrets(t *testing.T, template *zabbixv1.ZabbixTemplate) {
	t.Helper()
	status, err := json.Marshal(template.Status)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(status), samplePassword) {
		t.Fatalf("status %s contains a secret value", status)
	}
}

func TestReconcileTemplate(t *testing.T) {
	api := newFakeAPI()
	reconciler, kubeClient := newTestReconciler(t, api, baseObjects(append(dependencies(), testTemplate(t))...)...)
	name := testTemplate(t).Name

	if err := reconcileTemplate(t, reconciler, name); err != nil {
		t.Fatal(err)
	}
	if len(api.imports) != 1 || !strings.Contains(string(api.imports[0]), samplePassword) {
		t.Fatalf("got %d imports, want one with the resolved secret value", len(api.imports))
	}
	template := getTemplate(t, kubeClient, name)
	target := onlyTarget(t, template)
	if !target.Ready || target.TemplateID != testTemplateID || target.DocumentChecksum == "" || target.ExportChecksum == "" {
		t.Fatalf("got target %+v, want ready with the template ID and checksums", target)
	}
	if ready := meta.FindStatusCondition(template.Status.Conditions, conditionReady); ready == nil ||
		ready.Status != metav1.ConditionTrue {
		t.Fatalf("got Ready condition %+v", ready)
	}
	assertNoSecrets(t, template)

	// Unchanged: exported, not imported.
	exports := api.exports
	if err := reconcileTemplate(t, reconciler, name); err != nil {
		t.Fatal(err)
	}
	if len(api.imports) != 1 || api.exports != exports+1 {
		t.Fatalf("got %d imports and %d exports, want no import of an unchanged template", len(api.imports), api.exports-exports)
	}

	// Manual changes in Zabbix are reverted.
	api.imported = []byte(`{"zabbix_export":{"version":"7.4","templates":[]}}`)
	if err := reconcileTemplate(t, reconciler, name); err != nil {
		t.Fatal(err)
	}
	if len(api.imports) != 2 {
		t.Fatalf("got %d imports, want the drifted template imported again", len(api.imports))
	}

	// A changed secret value is imported although Zabbix does not export it.
	checksum := onlyTarget(t, getTemplate(t, kubeClient, name)).DocumentChecksum
	updated := secret("rotated")
	if err := kubeClient.Update(context.Background(), updated); err != nil {
		t.Fatal(err)
	}
	if err := reconcileTemplate(t, reconciler, name); err != nil {
		t.Fatal(err)
	}
	if len(api.imports) != 3 || !strings.Contains(string(api.imports[2]), "rotated") {
		t.Fatalf("got %d imports, want the rotated secret imported", len(api.imports))
	}
	if onlyTarget(t, getTemplate(t, kubeClient, name)).DocumentChecksum == checksum {
		t.Fatal("checksum did not change with the secret value")
	}
}

func TestReconcileTemplateFullDriftCheck(t *testing.T) {
	api := newFakeAPI()
	obj := testTemplate(t)
	obj.Spec.FullDriftCheckPeriod = &metav1.Duration{Duration: time.Hour}
	r, c := newTestReconciler(t, api, baseObjects(append(dependencies(), obj)...)...)
	check := func(exports, imports int) {
		t.Helper()
		if err := reconcileTemplate(t, r, obj.Name); err != nil {
			t.Fatal(err)
		}
		obj = getTemplate(t, c, obj.Name)
		if api.exports != exports || len(api.imports) != imports || onlyTarget(t, obj).LastDriftCheck.IsZero() {
			t.Fatalf("got %d exports, %d imports, target %+v", api.exports, len(api.imports), onlyTarget(t, obj))
		}
	}
	check(1, 1)
	check(1, 1)
	if err := c.Update(t.Context(), secret("rotated")); err != nil {
		t.Fatal(err)
	}
	check(2, 2)
	obj.Annotations = map[string]string{zabbixsync.ManualRequestAnnotation: "check"}
	if err := c.Update(t.Context(), obj); err != nil {
		t.Fatal(err)
	}
	check(3, 2)
	check(3, 2)
	obj.Status.Targets[0].Ready = false
	if err := c.Status().Update(t.Context(), obj); err != nil {
		t.Fatal(err)
	}
	check(4, 2)
	old := metav1.NewTime(time.Now().Add(-2 * time.Hour))
	obj.Status.Targets[0].LastDriftCheck = &old
	if err := c.Status().Update(t.Context(), obj); err != nil {
		t.Fatal(err)
	}
	api.imported = []byte(`{"zabbix_export":{"templates":[]}}`)
	check(6, 3)
	check(6, 3)
	replacement := api.templates[testTemplateID]
	delete(api.templates, testTemplateID)
	replacement.TemplateID = "10501"
	api.templates[replacement.TemplateID] = replacement
	check(7, 3)
	if onlyTarget(t, obj).TemplateID != replacement.TemplateID {
		t.Fatal("replacement template ID not recorded")
	}
}

func TestReconcileTemplateLinkedTemplate(t *testing.T) {
	api := newFakeAPI()
	template := testTemplate(t, func(tmpl *zabbixv1.ZabbixTemplate) {
		tmpl.Spec.TemplateRefs = []zabbixv1.ZabbixTemplateReference{{Name: linkedName}}
	})
	reconciler, _ := newTestReconciler(t, api, baseObjects(append(dependencies(), linked(true), template)...)...)
	if err := reconcileTemplate(t, reconciler, template.Name); err != nil {
		t.Fatal(err)
	}
	if len(api.imports) != 1 || !strings.Contains(string(api.imports[0]), `"templates":[{"name":"`+linkedTemplate+`"}]`) {
		t.Fatalf("got imports %s, want the linked template by its technical name", api.imports)
	}
}

func TestReconcileTemplateInvalidSpec(t *testing.T) {
	api := newFakeAPI()
	template := testTemplate(t, func(tmpl *zabbixv1.ZabbixTemplate) {
		tmpl.Spec.Items[0].InterfaceRef = "if1"
	})
	reconciler, kubeClient := newTestReconciler(t, api, baseObjects(append(dependencies(), template)...)...)
	if err := reconcileTemplate(t, reconciler, template.Name); err != nil {
		t.Fatalf("got %v, want an invalid spec reported in the status without a retry", err)
	}
	ready := meta.FindStatusCondition(getTemplate(t, kubeClient, template.Name).Status.Conditions, conditionReady)
	if ready == nil || ready.Reason != "InvalidSpec" || !strings.Contains(ready.Message, "interface_ref") {
		t.Fatalf("got Ready condition %+v", ready)
	}
	if len(api.imports) != 0 {
		t.Fatal("template with an invalid spec was imported")
	}
}

func TestReconcileTemplateDependencyNotReady(t *testing.T) {
	notReadyGroup := templateGroup("Linux templates", true)
	notReadyGroup.Generation = 2
	tests := []struct {
		name        string
		mutate      func(*zabbixv1.ZabbixTemplate)
		objects     []client.Object
		wantMessage string
	}{
		{name: "missing template group", objects: []client.Object{hostGroup("x"), secret("x")},
			wantMessage: `ZabbixTemplateGroup "linux-templates" does not exist`},
		{name: "template group not ready",
			objects:     []client.Object{templateGroup("x", false), hostGroup("x"), secret("x")},
			wantMessage: `ZabbixTemplateGroup "linux-templates" is not ready`},
		{name: "template group spec not yet synchronized",
			objects:     []client.Object{notReadyGroup, hostGroup("x"), secret("x")},
			wantMessage: `ZabbixTemplateGroup "linux-templates" is not ready`},
		{name: "missing host group", objects: []client.Object{templateGroup("x", true), secret("x")},
			wantMessage: `ZabbixHostGroup "zabbixhostgroup-sample" does not exist`},
		{name: "linked template not ready",
			mutate: func(tmpl *zabbixv1.ZabbixTemplate) {
				tmpl.Spec.TemplateRefs = []zabbixv1.ZabbixTemplateReference{{Name: linkedName}}
			},
			objects:     append(dependencies(), linked(false)),
			wantMessage: `ZabbixTemplate "linked" is not ready`},
		{name: "self reference",
			mutate: func(tmpl *zabbixv1.ZabbixTemplate) {
				tmpl.Spec.TemplateRefs = []zabbixv1.ZabbixTemplateReference{{Name: tmpl.Name}}
			},
			objects: dependencies(), wantMessage: "cannot reference itself"},
		{name: "missing macro Secret", objects: dependencies()[:2],
			wantMessage: "Secret zabbix-operator/example-service does not exist"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			api := newFakeAPI()
			var mutate []func(*zabbixv1.ZabbixTemplate)
			if test.mutate != nil {
				mutate = append(mutate, test.mutate)
			}
			template := testTemplate(t, mutate...)
			reconciler, kubeClient := newTestReconciler(t, api, baseObjects(append(test.objects, template)...)...)
			if err := reconcileTemplate(t, reconciler, template.Name); err != nil {
				t.Fatalf("Reconcile() error = %v, want nil", err)
			}
			if len(api.imports) != 0 {
				t.Fatal("template was imported although a dependency is not ready")
			}
			got := getTemplate(t, kubeClient, template.Name)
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

func TestReconcileTemplateDeletion(t *testing.T) {
	for _, test := range []struct {
		name       string
		templateID string
	}{
		{name: "by ID", templateID: testTemplateID},
		{name: "by UUID after the ID was lost"},
	} {
		t.Run(test.name, func(t *testing.T) {
			api := newFakeAPI()
			template := testTemplate(t)
			api.templates[testTemplateID] = &Template{TemplateID: testTemplateID, UUID: TemplateUUID(template), Host: "renamed"}
			template.Status.Targets = []zabbixv1.ZabbixTemplateTargetStatus{{
				ZabbixTargetStatus: zabbixv1.ZabbixTargetStatus{Name: testInstance, Namespace: testNamespace},
				TemplateID:         test.templateID,
			}}
			reconciler, kubeClient := newTestReconciler(t, api, baseObjects(template)...)
			if err := kubeClient.Delete(context.Background(), getTemplate(t, kubeClient, template.Name)); err != nil {
				t.Fatal(err)
			}
			if err := reconcileTemplate(t, reconciler, template.Name); err != nil {
				t.Fatal(err)
			}
			if api.deletes != 1 || len(api.templates) != 0 {
				t.Fatalf("got %d deletes and templates %v, want the template deleted", api.deletes, api.templates)
			}
			err := kubeClient.Get(context.Background(), client.ObjectKey{Name: template.Name}, &zabbixv1.ZabbixTemplate{})
			if !apierrors.IsNotFound(err) {
				t.Fatalf("got %v, want the ZabbixTemplate removed after its finalizer", err)
			}
		})
	}
}

func TestMapDependencies(t *testing.T) {
	other := linked(true)
	template := testTemplate(t, func(tmpl *zabbixv1.ZabbixTemplate) {
		tmpl.Spec.TemplateRefs = []zabbixv1.ZabbixTemplateReference{{Name: linkedName}}
	})
	reconciler, _ := newTestReconciler(t, newFakeAPI(), template, other)
	ctx := context.Background()
	for _, test := range []struct {
		name  string
		index string
		ref   string
		want  int
	}{
		{name: "template group", index: templateGroupRefIndex, ref: sampleGroup, want: 2},
		{name: "host group", index: hostGroupRefIndex, ref: sampleHostGroup, want: 1},
		{name: "linked template", index: templateRefIndex, ref: linkedName, want: 1},
		{name: "unreferenced", index: templateRefIndex, ref: "other", want: 0},
	} {
		if got := reconciler.listReferencing(ctx, test.index, test.ref); len(got) != test.want {
			t.Errorf("%s: got %v, want %d requests", test.name, got, test.want)
		}
	}
	secretObject := secret("x")
	if got := reconciler.mapMacroSecret(ctx, secretObject); len(got) != 1 || got[0].Name != template.Name {
		t.Errorf("got %v, want the template using the Secret", got)
	}
	secretObject.Namespace = "other"
	if got := reconciler.mapMacroSecret(ctx, secretObject); len(got) != 0 {
		t.Errorf("got %v, want Secrets outside the operator namespace ignored", got)
	}
}
