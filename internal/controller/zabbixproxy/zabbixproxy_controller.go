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
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixsync"
)

const (
	proxyFinalizer = "zabbix.swisscom.com/proxy-cleanup"

	// proxyGroupRefIndex indexes proxies by the name of the referenced ZabbixProxyGroup.
	proxyGroupRefIndex = "spec.proxyGroupRef.name"
	// pskSecretIndex indexes proxies by the names of the PSK Secrets in the operator namespace.
	pskSecretIndex = "spec.tlsPSK.secretKeyRef.name"
)

// ZabbixProxyReconciler reconciles a ZabbixProxy object.
// The reconciliation is shared with the Zabbix group resources, see package zabbixsync.
type ZabbixProxyReconciler struct {
	client.Client
	Scheme                 *runtime.Scheme
	DefaultResyncPeriod    *time.Duration
	MaxConcurrentInstances int
	ResyncJitter           int
	// OperatorNamespace is the namespace of the PSK Secrets.
	OperatorNamespace string
	// NewAPI overrides the Zabbix API client, e.g. in tests.
	NewAPI func(apiURL, token string) (API, error)
}

func NewReconciler(o zabbixsync.Options) *ZabbixProxyReconciler {
	return &ZabbixProxyReconciler{Client: o.Client, Scheme: o.Scheme, OperatorNamespace: o.OperatorNamespace,
		DefaultResyncPeriod: o.DefaultResyncPeriod, MaxConcurrentInstances: o.MaxConcurrentInstances, ResyncJitter: o.ResyncJitter}
}

// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixproxies,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixproxies/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixproxies/finalizers,verbs=update
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixproxygroups,verbs=get;list;watch
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixinstances,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch

func (r *ZabbixProxyReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	return r.proxyReconciler().Reconcile(ctx, req)
}

// SetupWithManager sets up the controller with the Manager.
func (r *ZabbixProxyReconciler) SetupWithManager(mgr ctrl.Manager) error {
	ctx := context.Background()
	indexer := mgr.GetFieldIndexer()
	if err := indexer.IndexField(ctx, &zabbixv1.ZabbixProxy{}, proxyGroupRefIndex, indexProxyGroupRef); err != nil {
		return err
	}
	if err := indexer.IndexField(ctx, &zabbixv1.ZabbixProxy{}, pskSecretIndex, indexPSKSecrets); err != nil {
		return err
	}
	return r.proxyReconciler().SetupWithManager(mgr)
}

func (r *ZabbixProxyReconciler) proxyReconciler() *zabbixsync.Reconciler[*zabbixv1.ZabbixProxy, zabbixv1.ZabbixProxyTargetStatus] {
	return &zabbixsync.Reconciler[*zabbixv1.ZabbixProxy, zabbixv1.ZabbixProxyTargetStatus]{
		Client:                 r.Client,
		Name:                   "zabbixproxy",
		Description:            "proxy",
		Finalizer:              proxyFinalizer,
		NewObject:              func() *zabbixv1.ZabbixProxy { return &zabbixv1.ZabbixProxy{} },
		NewList:                func() client.ObjectList { return &zabbixv1.ZabbixProxyList{} },
		DefaultResyncPeriod:    r.DefaultResyncPeriod,
		MaxConcurrentInstances: r.MaxConcurrentInstances,
		ResyncJitter:           r.ResyncJitter,
		NewHandler:             r.newHandler,
		Watches: func(b *builder.Builder) *builder.Builder {
			return b.
				Watches(&zabbixv1.ZabbixProxyGroup{}, handler.EnqueueRequestsFromMapFunc(r.mapProxyGroup)).
				Watches(&corev1.Secret{}, handler.EnqueueRequestsFromMapFunc(r.mapPSKSecret))
		},
	}
}

func (r *ZabbixProxyReconciler) newHandler(
	instance *zabbixv1.ZabbixInstance, apiURL, token string,
) (zabbixsync.Handler[*zabbixv1.ZabbixProxy, zabbixv1.ZabbixProxyTargetStatus], error) {
	var api API
	if r.NewAPI != nil {
		var err error
		if api, err = r.NewAPI(apiURL, token); err != nil {
			return nil, err
		}
	} else {
		caller, err := zabbixsync.NewCaller(apiURL, token)
		if err != nil {
			return nil, err
		}
		api = NewAPI(caller)
	}
	return &proxyHandler{api: api, reader: r.Client, instance: instance, operatorNamespace: r.OperatorNamespace}, nil
}

func indexProxyGroupRef(object client.Object) []string {
	proxy, ok := object.(*zabbixv1.ZabbixProxy)
	if !ok || proxy.Spec.ProxyGroupRef == nil {
		return nil
	}
	return []string{proxy.Spec.ProxyGroupRef.Name}
}

func indexPSKSecrets(object client.Object) []string {
	proxy, ok := object.(*zabbixv1.ZabbixProxy)
	if !ok {
		return nil
	}
	var names []string
	for _, source := range []*zabbixv1.ZabbixSecretValueSource{proxy.Spec.TLSPSKIdentity, proxy.Spec.TLSPSK} {
		if source != nil && (len(names) == 0 || names[0] != source.SecretKeyRef.Name) {
			names = append(names, source.SecretKeyRef.Name)
		}
	}
	return names
}

// mapProxyGroup enqueues the proxies that reference a changed ZabbixProxyGroup.
func (r *ZabbixProxyReconciler) mapProxyGroup(ctx context.Context, object client.Object) []reconcile.Request {
	return r.listReferencing(ctx, proxyGroupRefIndex, object.GetName())
}

// mapPSKSecret enqueues the proxies that read their PSK from a changed Secret in the operator namespace.
func (r *ZabbixProxyReconciler) mapPSKSecret(ctx context.Context, object client.Object) []reconcile.Request {
	if r.OperatorNamespace == "" || object.GetNamespace() != r.OperatorNamespace {
		return nil
	}
	return r.listReferencing(ctx, pskSecretIndex, object.GetName())
}

func (r *ZabbixProxyReconciler) listReferencing(ctx context.Context, index, name string) []reconcile.Request {
	proxies := &zabbixv1.ZabbixProxyList{}
	if err := r.List(ctx, proxies, client.MatchingFields{index: name}); err != nil {
		log.FromContext(ctx).Error(err, "Failed to list ZabbixProxies referencing a changed resource", "index", index, "name", name)
		return nil
	}
	requests := make([]reconcile.Request, 0, len(proxies.Items))
	for i := range proxies.Items {
		requests = append(requests, reconcile.Request{NamespacedName: client.ObjectKeyFromObject(&proxies.Items[i])})
	}
	return requests
}
