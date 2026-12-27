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
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"sigs.k8s.io/yaml"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixexport"
)

const (
	samplePath      = "../../../config/samples/zabbix_v1_zabbixtemplate.yaml"
	sampleGroup     = "linux-templates"
	sampleHostGroup = "zabbixhostgroup-sample"
	samplePassword  = "s3cret"
	keyUUID         = "uuid"
	keyMacros       = "macros"
	keyValue        = "value"
)

var uuidPattern = regexp.MustCompile(`^[0-9a-f]{12}4[0-9a-f]{3}[89ab][0-9a-f]{15}$`)

// loadSample decodes the sample strictly, so that every field must be part of the schema.
func loadSample(t *testing.T) *zabbixv1.ZabbixTemplate {
	t.Helper()
	template, err := readSample()
	if err != nil {
		t.Fatalf("sample is not a valid ZabbixTemplate: %v", err)
	}
	return template
}

func readSample() (*zabbixv1.ZabbixTemplate, error) {
	data, err := os.ReadFile(filepath.Clean(samplePath))
	if err != nil {
		return nil, err
	}
	template := &zabbixv1.ZabbixTemplate{}
	if err := yaml.UnmarshalStrict(data, template); err != nil {
		return nil, err
	}
	return template, nil
}

func sampleRefs() *zabbixexport.References {
	return &zabbixexport.References{
		TemplateGroups: map[string]string{sampleGroup: "Linux templates"},
		HostGroups:     map[string]string{sampleHostGroup: "Linux servers"},
		Templates:      map[string]string{linkedName: "Linked template"},
	}
}

func resolveSample(macro *zabbixv1.ZabbixMacro) (string, error) {
	if macro.ValueFrom != nil {
		return samplePassword, nil
	}
	return macro.Value, nil
}

func buildTemplate(t *testing.T, template *zabbixv1.ZabbixTemplate) (string, map[string]any) {
	t.Helper()
	source, err := BuildExport(&template.Spec, TemplateUUID(template), sampleRefs(), resolveSample)
	if err != nil {
		t.Fatal(err)
	}
	var document struct {
		Export map[string]any `json:"zabbix_export"`
	}
	if err := json.Unmarshal(source, &document); err != nil {
		t.Fatal(err)
	}
	if document.Export["version"] != zabbixexport.Version {
		t.Fatalf("got version %v, want %s", document.Export["version"], zabbixexport.Version)
	}
	templates, _ := document.Export["templates"].([]any)
	if len(templates) != 1 {
		t.Fatalf("got templates %v, want one", document.Export["templates"])
	}
	return string(source), templates[0].(map[string]any)
}

func TestBuildExportSample(t *testing.T) {
	sample := loadSample(t)
	source, template := buildTemplate(t, sample)

	for _, field := range []string{"zabbixInstanceSelector", "resyncPeriod", "templateGroupRefs", "templateRefs",
		"hostGroupRefs", "valueFrom"} {
		if strings.Contains(source, `"`+field+`"`) {
			t.Errorf("document contains operator field %s: %s", field, source)
		}
	}
	if got := mustJSON(t, template["groups"]); got != `[{"name":"Linux templates"}]` {
		t.Errorf("got groups %s", got)
	}
	if _, ok := template["templates"]; ok {
		t.Errorf("got templates %v, want none", template["templates"])
	}
	if !uuidPattern.MatchString(template[keyUUID].(string)) {
		t.Errorf("got template uuid %v, want a derived UUIDv4 without dashes", template[keyUUID])
	}
	items := zabbixexport.Objects(template, "items")
	for _, item := range items {
		if !uuidPattern.MatchString(item[keyUUID].(string)) {
			t.Errorf("got item uuid %v", item[keyUUID])
		}
	}
	if items[0][keyUUID] == items[1][keyUUID] {
		t.Error("items got the same derived uuid")
	}
	rule := zabbixexport.Objects(template, "discovery_rules")[0]
	prototype := zabbixexport.Objects(rule, "host_prototypes")[0]
	if got := mustJSON(t, prototype["group_links"]); got != `[{"group":{"name":"Linux servers"}}]` {
		t.Errorf("got group_links %s", got)
	}
	macros := zabbixexport.Objects(template, keyMacros)
	password := macros[len(macros)-1]
	if password[keyValue] != samplePassword || password["type"] != "SECRET_TEXT" {
		t.Errorf("got secret macro %v, want the resolved value", password)
	}
	if got := mustJSON(t, macros[3]["config"]); got != `{"label":"User","required":"YES","type":"TEXT"}` {
		t.Errorf("got macro config %s", got)
	}

	again, _ := buildTemplate(t, sample)
	if again != source {
		t.Error("document is not deterministic")
	}
	const exported = "0123456789abcdef0123456789abcdef"
	sample.Spec.UUID = "fedcba9876543210fedcba9876543210"
	sample.Spec.Items[0].UUID = exported
	_, changed := buildTemplate(t, sample)
	if changed[keyUUID] != sample.Spec.UUID {
		t.Errorf("got template uuid %v, want the spec uuid", changed[keyUUID])
	}
	if zabbixexport.Objects(changed, "items")[0][keyUUID] != exported {
		t.Error("explicit item uuid was not kept")
	}
	if zabbixexport.Objects(changed, "items")[1][keyUUID] == "" {
		t.Error("missing item uuid was not derived")
	}
	if sample.Spec.Items[1].UUID != "" {
		t.Error("BuildExport modified the spec")
	}
}

func TestBuildExportRejectsInterfaceRefs(t *testing.T) {
	sample := loadSample(t)
	sample.Spec.DiscoveryRules[0].ItemPrototypes[0].InterfaceRef = "if1"
	if _, err := BuildExport(&sample.Spec, TemplateUUID(sample), sampleRefs(), resolveSample); err == nil ||
		!strings.Contains(err.Error(), "discovery_rules[0].item_prototypes[0].interface_ref") {
		t.Fatalf("got %v, want an interface_ref error", err)
	}
}

func TestBuildExportReferences(t *testing.T) {
	sample := loadSample(t)
	sample.Spec.TemplateRefs = []zabbixv1.ZabbixTemplateReference{{Name: linkedName}}
	rule := &sample.Spec.DiscoveryRules[0]
	rule.HostPrototypes[0].TemplateRefs = []zabbixv1.ZabbixTemplateReference{{Name: linkedName}}
	rule.Overrides = []zabbixv1.ZabbixLLDOverride{{
		Name: "link", Step: "1",
		Operations: []zabbixv1.ZabbixLLDOverrideOperation{{
			OperationObject: "HOST_PROTOTYPE", TemplateRefs: []zabbixv1.ZabbixTemplateReference{{Name: linkedName}},
		}},
	}}
	sample.Spec.Triggers = []zabbixv1.ZabbixTrigger{{Expression: "last(/a/b)>0", Name: "multi-item"}}
	source, template := buildTemplate(t, sample)
	linked := `[{"name":"Linked template"}]`
	if got := mustJSON(t, template["templates"]); got != linked {
		t.Errorf("got templates %s", got)
	}
	ruleOut := zabbixexport.Objects(template, "discovery_rules")[0]
	if got := mustJSON(t, zabbixexport.Objects(ruleOut, "host_prototypes")[0]["templates"]); got != linked {
		t.Errorf("got host prototype templates %s", got)
	}
	operation := zabbixexport.Objects(zabbixexport.Objects(ruleOut, "overrides")[0], "operations")[0]
	if got := mustJSON(t, operation["templates"]); got != linked {
		t.Errorf("got override templates %s", got)
	}
	if !strings.Contains(source, `"triggers":[{"uuid":`) || strings.Contains(mustJSON(t, template), "multi-item") {
		t.Errorf("multi-item triggers must be top-level export triggers: %s", source)
	}

	if _, err := BuildExport(&sample.Spec, TemplateUUID(sample), &zabbixexport.References{}, resolveSample); err == nil ||
		!strings.Contains(err.Error(), "is not resolved") {
		t.Fatalf("got %v, want an unresolved reference error", err)
	}
}

func TestReferenceNames(t *testing.T) {
	sample := loadSample(t)
	sample.Spec.TemplateRefs = []zabbixv1.ZabbixTemplateReference{{Name: "a"}, {Name: "b"}}
	sample.Spec.DiscoveryRules[0].HostPrototypes[0].TemplateRefs = []zabbixv1.ZabbixTemplateReference{{Name: "a"}, {Name: "c"}}
	if got := strings.Join(TemplateRefNames(&sample.Spec), ","); got != "a,b,c" {
		t.Errorf("got template refs %s", got)
	}
	if got := strings.Join(HostGroupRefNames(&sample.Spec), ","); got != sampleHostGroup {
		t.Errorf("got host group refs %s", got)
	}
	if got := strings.Join(MacroSecretNames(&sample.Spec), ","); got != "example-service" {
		t.Errorf("got macro Secrets %s", got)
	}
}

func mustJSON(t *testing.T, value any) string {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
