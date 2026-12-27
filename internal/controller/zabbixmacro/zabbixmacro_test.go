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

package zabbixmacro

import (
	"context"
	"encoding/json"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixsync"
)

const (
	testMacro     = "{$MACRO}"
	testNamespace = "zabbix-operator"
	testKey       = "token"
	testLabel     = "Label"
	testName      = "MACRO"
	testCtxKey    = "MACRO:context:ctx"
	testChecksum  = "sum"
)

func TestParse(t *testing.T) {
	tests := []struct {
		macro   string
		wantKey string
		wantErr bool
	}{
		{macro: testMacro, wantKey: testName},
		{macro: "{$A.B_1}", wantKey: "A.B_1"},
		{macro: "{$MACRO:}", wantKey: "MACRO:context:"},
		{macro: "{$MACRO:ctx}", wantKey: testCtxKey},
		{macro: `{$MACRO:"ctx"}`, wantKey: testCtxKey},
		{macro: `{$MACRO:  "ctx"  }`, wantKey: testCtxKey},
		{macro: "{$MACRO:  ctx  }", wantKey: "MACRO:context:ctx  "},
		{macro: `{$MACRO:"a\"b}c"}`, wantKey: `MACRO:context:a"b}c`},
		{macro: `{$MACRO:a"b}`, wantKey: `MACRO:context:a"b`},
		{macro: `{$MACRO:regex:"^/var"}`, wantKey: "MACRO:regex:^/var"},
		{macro: "{$MACRO: regex:^/var}", wantKey: "MACRO:regex:^/var"},
		{macro: "{$MACRO:regex:}", wantKey: "MACRO:regex:"},
		{macro: "{$MACRO:xregex:a}", wantKey: "MACRO:context:xregex:a"},
		{macro: "{$}", wantErr: true},
		{macro: "{$macro}", wantErr: true},
		{macro: "{$MACRO", wantErr: true},
		{macro: "{$MACRO}x", wantErr: true},
		{macro: "{$MACRO:ctx}}", wantErr: true},
		{macro: `{$MACRO:"ctx"x}`, wantErr: true},
		{macro: `{$MACRO:"ctx}`, wantErr: true},
		{macro: "{MACRO}", wantErr: true},
		{macro: "{$MACRO-1}", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.macro, func(t *testing.T) {
			key, err := Key(tt.macro)
			if (err != nil) != tt.wantErr || key != tt.wantKey {
				t.Fatalf("Key(%q) = %q, %v; want %q, error %t", tt.macro, key, err, tt.wantKey, tt.wantErr)
			}
		})
	}
}

func TestResolve(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := corev1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	reader := fake.NewClientBuilder().WithScheme(scheme).WithObjects(&corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "macros", Namespace: testNamespace},
		Data:       map[string][]byte{"value": []byte("secret\n"), "invalid": {0xff}},
	}).Build()
	ref := func(key string) *zabbixv1.ZabbixSecretValueSource {
		return &zabbixv1.ZabbixSecretValueSource{SecretKeyRef: zabbixv1.ZabbixSecretKeySelector{Name: "macros", Key: key}}
	}
	ctx := context.Background()

	desired, err := Resolve(ctx, reader, testNamespace, testKey, &zabbixv1.ZabbixMacro{
		Macro: testMacro, Type: zabbixv1.ZabbixMacroSecret, ValueFrom: ref("value"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if desired.Type != TypeSecret || desired.Value != "secret\n" || desired.Checksum != Checksum(testKey, "secret\n") {
		t.Fatalf("got %+v, want the untrimmed Secret value with a checksum", desired)
	}

	desired, err = Resolve(ctx, reader, testNamespace, testKey, &zabbixv1.ZabbixMacro{Macro: testMacro, Value: "v"})
	if err != nil || desired.Type != TypeText || desired.Value != "v" || desired.Checksum != "" {
		t.Fatalf("got %+v, %v, want a text macro without checksum", desired, err)
	}

	for name, macro := range map[string]*zabbixv1.ZabbixMacro{
		"invalid UTF-8": {Macro: testMacro, ValueFrom: ref("invalid")},
		"missing key":   {Macro: testMacro, ValueFrom: ref("missing")},
		"invalid macro": {Macro: "{$MACRO", Value: "v"},
	} {
		if _, err := Resolve(ctx, reader, testNamespace, testKey, macro); !zabbixsync.IsDependencyError(err) {
			t.Fatalf("%s: got %v, want a dependency error", name, err)
		}
	}
	if _, err := Resolve(ctx, reader, "", testKey, &zabbixv1.ZabbixMacro{Macro: testMacro, ValueFrom: ref("value")}); !zabbixsync.IsDependencyError(err) {
		t.Fatalf("got %v, want a dependency error without operator namespace", err)
	}
}

func TestChecksum(t *testing.T) {
	if Checksum("a", "v") == Checksum("b", "v") || Checksum("a", "v") == Checksum("a", "w") {
		t.Fatal("checksums must depend on the key and value")
	}
}

func TestChangedFields(t *testing.T) {
	text := &Desired{Name: Name{Macro: testName, Context: "ctx", HasContext: true}, Macro: `{$MACRO:"ctx"}`,
		Type: TypeText, Value: "v", Description: "d"}
	secret := &Desired{Name: Name{Macro: testName}, Macro: testMacro, Type: TypeSecret, Value: "v", Checksum: testChecksum}
	tests := []struct {
		name     string
		desired  *Desired
		observed Observed
		checksum string
		want     []string
	}{
		{name: "equivalent context", desired: text, observed: Observed{Macro: "{$MACRO:ctx}", Type: TypeText, Value: "v", Description: "d"}},
		{
			name: "all text properties", desired: text, observed: Observed{Macro: "{$MACRO:other}", Type: TypeVault, Value: "x"},
			want: []string{FieldMacro, FieldType, FieldValue, FieldDescription},
		},
		{name: "unchanged secret", desired: secret, observed: Observed{Macro: testMacro, Type: TypeSecret}, checksum: testChecksum},
		{name: "changed secret", desired: secret, observed: Observed{Macro: testMacro, Type: TypeSecret}, checksum: "old", want: []string{FieldValue}},
		{
			name: "text changed to secret", desired: secret, observed: Observed{Macro: testMacro, Type: TypeText, Value: "v"}, checksum: testChecksum,
			want: []string{FieldType, FieldValue},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.desired.ChangedFields(tt.observed, tt.checksum)
			if len(got) != len(tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Fatalf("got %v, want %v", got, tt.want)
				}
			}
		})
	}
}

func TestConfig(t *testing.T) {
	str := func(value string) *string { return &value }
	tests := []struct {
		name     string
		spec     *zabbixv1.ZabbixMacroConfig
		observed string
		equal    bool
	}{
		{name: "no config", observed: `{"type":"0","priority":"0","options":[]}`, equal: true},
		{name: "missing config", observed: ``, equal: true},
		{
			name: "textbox with priority chosen by Zabbix",
			spec: &zabbixv1.ZabbixMacroConfig{
				Type: zabbixv1.ZabbixMacroConfigTextbox, Label: testLabel, Required: zabbixv1.ZabbixExportBooleanYes, Regex: "^[0-9]+$",
			},
			observed: `{"type":"1","priority":"5","label":"Label","required":"1","regex":"^[0-9]+$","options":[]}`,
			equal:    true,
		},
		{
			name: "changed priority",
			spec: &zabbixv1.ZabbixMacroConfig{
				Type: zabbixv1.ZabbixMacroConfigTextbox, Label: testLabel, Priority: "3",
			},
			observed: `{"type":"1","priority":"5","label":"Label","required":"0","options":[]}`,
		},
		{
			name: "list options",
			spec: &zabbixv1.ZabbixMacroConfig{
				Type: zabbixv1.ZabbixMacroConfigList, Label: testLabel,
				Options: []zabbixv1.ZabbixMacroConfigOption{{Value: str("1"), Text: "One"}, {Value: str("2"), Text: "Two"}},
			},
			observed: `{"type":"2","priority":"0","label":"Label","options":[{"value":"1","text":"One"},{"value":"2","text":"Two"}]}`,
			equal:    true,
		},
		{
			name: "reordered list options",
			spec: &zabbixv1.ZabbixMacroConfig{
				Type: zabbixv1.ZabbixMacroConfigList, Label: testLabel,
				Options: []zabbixv1.ZabbixMacroConfigOption{{Value: str("1"), Text: "One"}, {Value: str("2"), Text: "Two"}},
			},
			observed: `{"type":"2","priority":"0","label":"Label","options":[{"value":"2","text":"Two"},{"value":"1","text":"One"}]}`,
		},
		{
			name: "checkbox",
			spec: &zabbixv1.ZabbixMacroConfig{
				Type: zabbixv1.ZabbixMacroConfigCheckbox, Label: testLabel,
				Options: []zabbixv1.ZabbixMacroConfigOption{{Checked: str("1"), Unchecked: str("0")}},
			},
			observed: `{"type":3,"priority":0,"label":"Label","required":0,"options":[{"checked":"1","unchecked":"0"}]}`,
			equal:    true,
		},
		{
			name:     "config removed from the spec",
			observed: `{"type":"1","priority":"0","label":"Label","options":[]}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			observed, err := ParseConfig(json.RawMessage(tt.observed))
			if err != nil {
				t.Fatal(err)
			}
			if got := DesiredConfig(tt.spec).Equal(observed); got != tt.equal {
				t.Fatalf("Equal() = %t, want %t for observed %+v", got, tt.equal, observed)
			}
		})
	}

	params := DesiredConfig(nil).Params()
	if params["type"] != ConfigNoConfig || params["priority"] != int32(0) || params["required"] != 0 {
		t.Fatalf("got %v, want NoConfig with defaults", params)
	}
	params = DesiredConfig(&zabbixv1.ZabbixMacroConfig{Type: zabbixv1.ZabbixMacroConfigTextbox, Label: testLabel}).Params()
	if _, ok := params["priority"]; ok {
		t.Fatalf("got %v, want priority omitted", params)
	}
}

func TestHostMacro(t *testing.T) {
	reader := fake.NewClientBuilder().Build()
	ctx := context.Background()
	macro := &zabbixv1.ZabbixHostMacro{
		ZabbixMacro: zabbixv1.ZabbixMacro{Macro: testMacro, Value: "v"},
		Config:      &zabbixv1.ZabbixMacroConfig{Type: zabbixv1.ZabbixMacroConfigTextbox, Label: testLabel},
	}
	host, err := ResolveHostMacro(ctx, reader, testNamespace, testKey, macro, false)
	if err != nil || host.Config != nil {
		t.Fatalf("got %+v, %v, want no config for host macros", host, err)
	}
	changed, err := host.ChangedFields(ObservedHostMacro{
		Observed: Observed{Macro: testMacro, Type: TypeText, Value: "v"}, Automatic: "1",
	}, "")
	if err != nil || len(changed) != 1 || changed[0] != FieldAutomatic {
		t.Fatalf("got %v, %v, want discovered macro converted to manual", changed, err)
	}
	if params := host.Params(true); params[FieldAutomatic] != AutomaticManual {
		t.Fatalf("got %v, want automatic reset", params)
	}

	template, err := ResolveHostMacro(ctx, reader, testNamespace, testKey, macro, true)
	if err != nil {
		t.Fatal(err)
	}
	changed, err = template.ChangedFields(ObservedHostMacro{
		Observed: Observed{Macro: testMacro, Type: TypeText, Value: "v"},
		Config:   json.RawMessage(`{"type":"0"}`),
	}, "")
	if err != nil || len(changed) != 1 || changed[0] != FieldConfig {
		t.Fatalf("got %v, %v, want config changed", changed, err)
	}
	if params := template.Params(false); params[FieldConfig] == nil || params[FieldAutomatic] != nil {
		t.Fatalf("got %v, want config without automatic", params)
	}
}
