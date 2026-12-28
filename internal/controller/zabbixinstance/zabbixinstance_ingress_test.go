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

package zabbixinstance

import (
	"testing"

	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
)

const (
	testIngressHost = "zabbix.example.com"
	testWebName     = "zabbix-web"
)

func ingressTestInstance(ingress *zabbixv1.ZabbixIngress) *zabbixv1.ZabbixInstance {
	return &zabbixv1.ZabbixInstance{
		ObjectMeta: metav1.ObjectMeta{Name: "zabbix", Namespace: "monitoring"},
		Spec: zabbixv1.ZabbixInstanceSpec{
			ZabbixWebServer: &zabbixv1.ZabbixWebServer{ZabbixIngress: ingress},
		},
	}
}

func TestWebIngressSpecDisabled(t *testing.T) {
	for name, ingress := range map[string]*zabbixv1.ZabbixIngress{
		"nil":      nil,
		"disabled": {Enabled: false, Hosts: []zabbixv1.ZabbixIngressHost{{Host: testIngressHost}}},
	} {
		if webIngressSpec(ingressTestInstance(ingress)) != nil {
			t.Errorf("%s: expected no ingress", name)
		}
	}
	if webIngressSpec(&zabbixv1.ZabbixInstance{}) != nil {
		t.Error("instance without web server: expected no ingress")
	}
}

func TestGenerateWebIngressDefaults(t *testing.T) {
	className := "nginx"
	z := ingressTestInstance(&zabbixv1.ZabbixIngress{
		Enabled:          true,
		IngressClassName: &className,
		Annotations:      map[string]string{"a": "b"},
		TLS:              []networkingv1.IngressTLS{{Hosts: []string{testIngressHost}, SecretName: "tls"}},
		Hosts: []zabbixv1.ZabbixIngressHost{
			{Host: testIngressHost},
			{Paths: []networkingv1.HTTPIngressPath{{Path: "/zabbix"}}},
		},
	})
	z.Spec.ZabbixWebServer.Service = &zabbixv1.ZabbixService{Port: 8080}

	ingress := (&ZabbixInstanceReconciler{}).generateWebIngress(z)

	if ingress.Name != testWebName || ingress.Namespace != "monitoring" {
		t.Fatalf("unexpected ingress key %s/%s", ingress.Namespace, ingress.Name)
	}
	if ingress.Spec.IngressClassName == nil || *ingress.Spec.IngressClassName != className {
		t.Errorf("ingressClassName not set")
	}
	if ingress.Annotations["a"] != "b" {
		t.Errorf("annotations not set: %v", ingress.Annotations)
	}
	if len(ingress.Spec.TLS) != 1 || ingress.Spec.TLS[0].SecretName != "tls" {
		t.Errorf("unexpected TLS: %v", ingress.Spec.TLS)
	}
	if ingress.Labels[appNameLabel] != testWebName {
		t.Errorf("unexpected labels: %v", ingress.Labels)
	}
	if len(ingress.Spec.Rules) != 2 {
		t.Fatalf("got %d rules, want 2", len(ingress.Spec.Rules))
	}
	wantPaths := []string{"/", "/zabbix"}
	for i, rule := range ingress.Spec.Rules {
		paths := rule.HTTP.Paths
		if len(paths) != 1 {
			t.Fatalf("rule %d: got %d paths, want 1", i, len(paths))
		}
		path := paths[0]
		if path.Path != wantPaths[i] {
			t.Errorf("rule %d: got path %q, want %q", i, path.Path, wantPaths[i])
		}
		if path.PathType == nil || *path.PathType != networkingv1.PathTypePrefix {
			t.Errorf("rule %d: path type not defaulted to Prefix", i)
		}
		if path.Backend.Service == nil || path.Backend.Service.Name != testWebName ||
			path.Backend.Service.Port.Number != 8080 {
			t.Errorf("rule %d: unexpected backend %+v", i, path.Backend)
		}
	}
	if ingress.Spec.Rules[0].Host != testIngressHost {
		t.Errorf("unexpected host %q", ingress.Spec.Rules[0].Host)
	}
}

func TestGenerateWebIngressKeepsExplicitBackendAndAddsDefaultRule(t *testing.T) {
	exact := networkingv1.PathTypeExact
	z := ingressTestInstance(&zabbixv1.ZabbixIngress{
		Enabled: true,
		Hosts: []zabbixv1.ZabbixIngressHost{{Paths: []networkingv1.HTTPIngressPath{{
			Path:     "/custom",
			PathType: &exact,
			Backend: networkingv1.IngressBackend{Service: &networkingv1.IngressServiceBackend{
				Name: "other", Port: networkingv1.ServiceBackendPort{Name: "http"},
			}},
		}}}},
	})
	path := (&ZabbixInstanceReconciler{}).generateWebIngress(z).Spec.Rules[0].HTTP.Paths[0]
	if *path.PathType != networkingv1.PathTypeExact || path.Backend.Service.Name != "other" {
		t.Errorf("explicit path settings were overridden: %+v", path)
	}

	z = ingressTestInstance(&zabbixv1.ZabbixIngress{Enabled: true})
	rules := (&ZabbixInstanceReconciler{}).generateWebIngress(z).Spec.Rules
	if len(rules) != 1 || rules[0].HTTP.Paths[0].Path != "/" ||
		rules[0].HTTP.Paths[0].Backend.Service.Port.Number != 80 {
		t.Errorf("unexpected default rules: %+v", rules)
	}
}
