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
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"sigs.k8s.io/yaml"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixexport"
)

const (
	samplePath       = "../../../config/samples/zabbix_v1_zabbixhost.yaml"
	sampleHostGroup  = "zabbixhostgroup-sample"
	sampleTemplate   = "example-service-by-http"
	sampleProxyGroup = "dev"
	samplePassword   = "s3cret"
	keyInventory     = "inventory"
	testProxy        = "proxy"
	unknownInterface = "if9"
	keyPSK           = "psk"
)

// loadSample decodes the sample strictly, so that every field must be part of the schema.
func loadSample(t *testing.T) *zabbixv1.ZabbixHost {
	t.Helper()
	host, err := readSample()
	if err != nil {
		t.Fatalf("sample is not a valid ZabbixHost: %v", err)
	}
	return host
}

func readSample() (*zabbixv1.ZabbixHost, error) {
	data, err := os.ReadFile(filepath.Clean(samplePath))
	if err != nil {
		return nil, err
	}
	host := &zabbixv1.ZabbixHost{}
	if err := yaml.UnmarshalStrict(data, host); err != nil {
		return nil, err
	}
	return host, nil
}

func sampleRefs() *zabbixexport.References {
	refs := zabbixexport.NewReferences()
	refs.HostGroups[sampleHostGroup] = "Linux servers"
	refs.Templates[sampleTemplate] = "Example service by HTTP"
	refs.ProxyGroups[sampleProxyGroup] = "Development proxies"
	refs.Proxies[testProxy] = "Proxy A"
	return refs
}

func resolveSecret(macro *zabbixv1.ZabbixMacro) (string, error) {
	if macro.ValueFrom != nil {
		return samplePassword, nil
	}
	return macro.Value, nil
}

// buildHost returns the host of the export document of the spec.
func buildHost(t *testing.T, spec *zabbixv1.ZabbixHostSpec) (map[string]any, map[string]any) {
	t.Helper()
	source, err := BuildExport(spec, sampleRefs(), resolveSecret)
	if err != nil {
		t.Fatal(err)
	}
	var document struct {
		Export map[string]any `json:"zabbix_export"`
	}
	if err := json.Unmarshal(source, &document); err != nil {
		t.Fatal(err)
	}
	hosts := zabbixexport.Objects(document.Export, "hosts")
	if len(hosts) != 1 {
		t.Fatalf("got hosts %v, want one", hosts)
	}
	return document.Export, hosts[0]
}

func TestBuildExport(t *testing.T) {
	host := loadSample(t)
	export, out := buildHost(t, &host.Spec)
	if export["version"] != zabbixexport.Version {
		t.Errorf("got version %v", export["version"])
	}
	for _, field := range operatorFields {
		if _, ok := out[field]; ok && field != "macros" {
			t.Errorf("operator field %s is part of the export", field)
		}
	}
	assertJSON(t, out["groups"], `[{"name":"Linux servers"}]`)
	assertJSON(t, out["templates"], `[{"name":"Example service by HTTP"}]`)
	assertJSON(t, out["proxy_group"], `{"name":"Development proxies"}`)
	assertJSON(t, out[keyInventory], `{"contact":"ops@example.com","location":"Data center 1"}`)
	if out["host"] != "example-service-01" || out["monitored_by"] != "PROXY_GROUP" {
		t.Errorf("got host %v", out)
	}
	macros, _ := json.Marshal(out["macros"])
	if !strings.Contains(string(macros), samplePassword) || strings.Contains(string(macros), "valueFrom") {
		t.Errorf("got macros %s, want resolved secret values", macros)
	}
}

func TestBuildExportProxyAndUUIDs(t *testing.T) {
	host := loadSample(t)
	spec := &host.Spec
	spec.MonitoredBy = zabbixv1.ZabbixHostMonitoredByProxy
	spec.ProxyGroupRef = nil
	spec.ProxyRef = &zabbixv1.ZabbixProxyReference{Name: testProxy}
	spec.InventoryMode = zabbixv1.ZabbixInventoryModeDisabled
	spec.Items[0].UUID = "0123456789abcdef0123456789abcdef"
	spec.Graphs = []zabbixv1.ZabbixGraph{{UUID: "0123456789abcdef0123456789abcdef", Name: "Graph"}}
	export, out := buildHost(t, spec)
	assertJSON(t, out["proxy"], `{"name":"Proxy A"}`)
	if _, ok := out["proxy_group"]; ok {
		t.Error("proxy_group is set without proxyGroupRef")
	}
	if _, ok := out[keyInventory]; ok {
		t.Error("inventory is exported although inventory_mode is DISABLED")
	}
	data, _ := json.Marshal(export)
	if strings.Contains(string(data), "uuid") {
		t.Errorf("got %s, want no UUIDs in host documents", data)
	}
}

func TestBuildExportUnresolvedReference(t *testing.T) {
	host := loadSample(t)
	host.Spec.TemplateRefs = append(host.Spec.TemplateRefs, zabbixv1.ZabbixTemplateReference{Name: "missing"})
	if _, err := BuildExport(&host.Spec, sampleRefs(), resolveSecret); err == nil {
		t.Fatal("got no error for an unresolved template")
	}
}

func TestValidate(t *testing.T) {
	for _, test := range []struct {
		name    string
		mutate  func(*zabbixv1.ZabbixHostSpec)
		message string
	}{
		{name: "sample", mutate: func(*zabbixv1.ZabbixHostSpec) {}},
		{name: "unknown item interface", mutate: func(s *zabbixv1.ZabbixHostSpec) { s.Items[0].InterfaceRef = "if2" },
			message: `items[0].interface_ref "if2"`},
		{name: "duplicate interface", mutate: func(s *zabbixv1.ZabbixHostSpec) {
			s.Interfaces = append(s.Interfaces, s.Interfaces[0])
		}, message: "is not unique"},
		{name: "unknown discovery rule interface", mutate: func(s *zabbixv1.ZabbixHostSpec) {
			s.DiscoveryRules = []zabbixv1.ZabbixDiscoveryRule{{}}
			s.DiscoveryRules[0].InterfaceRef = unknownInterface
		}, message: "discovery_rules[0].interface_ref"},
		{name: "unknown item prototype interface", mutate: func(s *zabbixv1.ZabbixHostSpec) {
			s.DiscoveryRules = []zabbixv1.ZabbixDiscoveryRule{{}}
			s.DiscoveryRules[0].ItemPrototypes = make([]zabbixv1.ZabbixItemPrototype, 1)
			s.DiscoveryRules[0].ItemPrototypes[0].InterfaceRef = unknownInterface
		}, message: "item_prototypes[0].interface_ref"},
	} {
		t.Run(test.name, func(t *testing.T) {
			host := loadSample(t)
			test.mutate(&host.Spec)
			err := Validate(&host.Spec)
			if test.message == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), test.message) {
				t.Fatalf("got %v, want %q", err, test.message)
			}
		})
	}
}

func TestExportFilter(t *testing.T) {
	host := loadSample(t)
	if filter, err := ExportFilter(&host.Spec); err != nil || filter != nil {
		t.Fatalf("got filter %v, %v, want none for MANUAL inventory", filter != nil, err)
	}
	host.Spec.InventoryMode = zabbixv1.ZabbixInventoryModeAutomatic
	filter, err := ExportFilter(&host.Spec)
	if err != nil || filter == nil {
		t.Fatalf("got %v, want a filter for AUTOMATIC inventory", err)
	}
	var document map[string]any
	if err := json.Unmarshal([]byte(`{"zabbix_export":{"hosts":[{"inventory":{"location":"DC","os":"Linux"}}]}}`),
		&document); err != nil {
		t.Fatal(err)
	}
	filter(document)
	assertJSON(t, document, `{"zabbix_export":{"hosts":[{"inventory":{"location":"DC"}}]}}`)
}

func assertJSON(t *testing.T, got any, want string) {
	t.Helper()
	data, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != want {
		t.Errorf("got %s, want %s", data, want)
	}
}
