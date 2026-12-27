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
	"context"
	"fmt"
	"maps"
	"slices"

	networkingv1 "k8s.io/api/networking/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
)

// webIngressName returns the name of the Ingress exposing the Zabbix web frontend.
func webIngressName(z *zabbixv1.ZabbixInstance) string {
	return z.Name + "-" + componentWeb
}

// webIngressSpec returns the ingress configuration of the web frontend when it is enabled.
func webIngressSpec(z *zabbixv1.ZabbixInstance) *zabbixv1.ZabbixIngress {
	if z.Spec.ZabbixWebServer == nil || z.Spec.ZabbixWebServer.ZabbixIngress == nil ||
		!z.Spec.ZabbixWebServer.ZabbixIngress.Enabled {
		return nil
	}
	return z.Spec.ZabbixWebServer.ZabbixIngress
}

// reconcileWebIngress creates or updates the web Ingress when it is enabled and deletes the
// operator-owned Ingress otherwise.
func (r *ZabbixInstanceReconciler) reconcileWebIngress(ctx context.Context, z *zabbixv1.ZabbixInstance) error {
	if webIngressSpec(z) == nil {
		return r.deleteWebIngress(ctx, z)
	}
	if err := r.apply(ctx, z, r.generateWebIngress(z)); err != nil {
		return fmt.Errorf("reconcile web Ingress: %w", err)
	}
	return nil
}

// generateWebIngress builds the Ingress of the web frontend. Paths without a backend are routed
// to the web Service, paths without a path type use Prefix, and hosts without paths, as well as
// an ingress without hosts, route "/" to the web Service.
func (r *ZabbixInstanceReconciler) generateWebIngress(z *zabbixv1.ZabbixInstance) *networkingv1.Ingress {
	config := webIngressSpec(z)
	defaultBackend := networkingv1.IngressBackend{
		Service: &networkingv1.IngressServiceBackend{
			Name: z.Name + "-" + componentWeb,
			Port: networkingv1.ServiceBackendPort{Number: zabbixServicePort(z.Spec.ZabbixWebServer.Service, 80)},
		},
	}

	hosts := config.Hosts
	if len(hosts) == 0 {
		hosts = []zabbixv1.ZabbixIngressHost{{}}
	}
	rules := make([]networkingv1.IngressRule, 0, len(hosts))
	for _, host := range hosts {
		paths := make([]networkingv1.HTTPIngressPath, 0, len(host.Paths))
		for _, path := range host.Paths {
			paths = append(paths, defaultIngressPath(*path.DeepCopy(), defaultBackend))
		}
		if len(paths) == 0 {
			paths = append(paths, defaultIngressPath(networkingv1.HTTPIngressPath{}, defaultBackend))
		}
		rules = append(rules, networkingv1.IngressRule{
			Host: host.Host,
			IngressRuleValue: networkingv1.IngressRuleValue{
				HTTP: &networkingv1.HTTPIngressRuleValue{Paths: paths},
			},
		})
	}

	ingress := &networkingv1.Ingress{
		ObjectMeta: metav1.ObjectMeta{
			Name:        webIngressName(z),
			Namespace:   z.Namespace,
			Labels:      r.resourceLabels(z, componentWeb),
			Annotations: maps.Clone(config.Annotations),
		},
		Spec: networkingv1.IngressSpec{
			IngressClassName: config.IngressClassName,
			Rules:            rules,
		},
	}
	for _, tls := range config.TLS {
		ingress.Spec.TLS = append(ingress.Spec.TLS, networkingv1.IngressTLS{
			Hosts:      slices.Clone(tls.Hosts),
			SecretName: tls.SecretName,
		})
	}
	return ingress
}

func defaultIngressPath(path networkingv1.HTTPIngressPath, backend networkingv1.IngressBackend) networkingv1.HTTPIngressPath {
	if path.Path == "" {
		path.Path = "/"
	}
	if path.PathType == nil {
		pathType := networkingv1.PathTypePrefix
		path.PathType = &pathType
	}
	if path.Backend.Service == nil && path.Backend.Resource == nil {
		path.Backend = *backend.DeepCopy()
	}
	return path
}

// deleteWebIngress deletes the web Ingress if it is controlled by the instance.
func (r *ZabbixInstanceReconciler) deleteWebIngress(ctx context.Context, z *zabbixv1.ZabbixInstance) error {
	ingress := &networkingv1.Ingress{}
	key := client.ObjectKey{Namespace: z.Namespace, Name: webIngressName(z)}
	if err := r.Get(ctx, key, ingress); err != nil {
		if apierrors.IsNotFound(err) {
			return nil
		}
		return fmt.Errorf("get web Ingress %s: %w", key, err)
	}
	owner := metav1.GetControllerOf(ingress)
	if owner == nil || owner.UID != z.UID || owner.Name != z.Name {
		return nil
	}
	if err := r.Delete(ctx, ingress); err != nil && !apierrors.IsNotFound(err) {
		return fmt.Errorf("delete web Ingress %s: %w", key, err)
	}
	return nil
}
