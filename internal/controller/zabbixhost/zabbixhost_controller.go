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
	hostFinalizer = "zabbix.swisscom.com/host-cleanup"

	// hostGroupRefIndex indexes hosts by the names of the referenced ZabbixHostGroups.
	hostGroupRefIndex = "spec.hostGroupRefs.name"
	// templateRefIndex indexes hosts by the names of the referenced ZabbixTemplates.
	templateRefIndex = "spec.templateRefs.name"
	// proxyRefIndex indexes hosts by the name of the referenced ZabbixProxy.
	proxyRefIndex = "spec.proxyRef.name"
	// proxyGroupRefIndex indexes hosts by the name of the referenced ZabbixProxyGroup.
	proxyGroupRefIndex = "spec.proxyGroupRef.name"
	// secretIndex indexes hosts by the names of the Secrets in the operator namespace they read.
	secretIndex = "spec.secretKeyRef.name"
)

// ZabbixHostReconciler reconciles a ZabbixHost object.
// The reconciliation is shared with the Zabbix group resources, see package zabbixsync.
type ZabbixHostReconciler struct {
	client.Client
	Scheme                 *runtime.Scheme
	DefaultResyncPeriod    *time.Duration
	MaxConcurrentInstances int
	ResyncJitter           int
	// OperatorNamespace is the namespace of the macro, IPMI password and PSK Secrets.
	OperatorNamespace string
	// NewAPI overrides the Zabbix API client, e.g. in tests.
	NewAPI func(apiURL, token string) (API, error)
}

func NewReconciler(o zabbixsync.Options) *ZabbixHostReconciler {
	return &ZabbixHostReconciler{Client: o.Client, Scheme: o.Scheme, OperatorNamespace: o.OperatorNamespace,
		DefaultResyncPeriod: o.DefaultResyncPeriod, MaxConcurrentInstances: o.MaxConcurrentInstances, ResyncJitter: o.ResyncJitter}
}

// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixhosts,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixhosts/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixhosts/finalizers,verbs=update
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixhostgroups,verbs=get;list;watch
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixtemplates,verbs=get;list;watch
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixproxies,verbs=get;list;watch
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixproxygroups,verbs=get;list;watch
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixinstances,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch

func (r *ZabbixHostReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	return r.hostReconciler().Reconcile(ctx, req)
}

// SetupWithManager sets up the controller with the Manager.
func (r *ZabbixHostReconciler) SetupWithManager(mgr ctrl.Manager) error {
	ctx := context.Background()
	indexer := mgr.GetFieldIndexer()
	for index, extract := range indexes {
		if err := indexer.IndexField(ctx, &zabbixv1.ZabbixHost{}, index, extract); err != nil {
			return err
		}
	}
	return r.hostReconciler().SetupWithManager(mgr)
}

// indexes extract the names of the resources referenced by hosts.
var indexes = map[string]client.IndexerFunc{
	hostGroupRefIndex:  indexSpec(HostGroupRefNames),
	templateRefIndex:   indexSpec(TemplateRefNames),
	proxyRefIndex:      indexSpec(ProxyRefNames),
	proxyGroupRefIndex: indexSpec(ProxyGroupRefNames),
	secretIndex:        indexSpec(SecretNames),
}

func indexSpec(extract func(*zabbixv1.ZabbixHostSpec) []string) client.IndexerFunc {
	return func(object client.Object) []string {
		host, ok := object.(*zabbixv1.ZabbixHost)
		if !ok {
			return nil
		}
		return extract(&host.Spec)
	}
}

func (r *ZabbixHostReconciler) hostReconciler() *zabbixsync.Reconciler[*zabbixv1.ZabbixHost, zabbixv1.ZabbixHostTargetStatus] {
	return &zabbixsync.Reconciler[*zabbixv1.ZabbixHost, zabbixv1.ZabbixHostTargetStatus]{
		Client:                 r.Client,
		Name:                   "zabbixhost",
		Description:            keyHost,
		Finalizer:              hostFinalizer,
		NewObject:              func() *zabbixv1.ZabbixHost { return &zabbixv1.ZabbixHost{} },
		NewList:                func() client.ObjectList { return &zabbixv1.ZabbixHostList{} },
		DefaultResyncPeriod:    r.DefaultResyncPeriod,
		MaxConcurrentInstances: r.MaxConcurrentInstances,
		ResyncJitter:           r.ResyncJitter,
		NewHandler:             r.newHandler,
		Validate:               func(host *zabbixv1.ZabbixHost) error { return Validate(&host.Spec) },
		Watches: func(b *builder.Builder) *builder.Builder {
			return b.
				Watches(&zabbixv1.ZabbixHostGroup{}, r.enqueueReferencing(hostGroupRefIndex)).
				Watches(&zabbixv1.ZabbixTemplate{}, r.enqueueReferencing(templateRefIndex)).
				Watches(&zabbixv1.ZabbixProxy{}, r.enqueueReferencing(proxyRefIndex)).
				Watches(&zabbixv1.ZabbixProxyGroup{}, r.enqueueReferencing(proxyGroupRefIndex)).
				Watches(&corev1.Secret{}, handler.EnqueueRequestsFromMapFunc(r.mapSecret))
		},
	}
}

func (r *ZabbixHostReconciler) newHandler(
	instance *zabbixv1.ZabbixInstance, apiURL, token string,
) (zabbixsync.Handler[*zabbixv1.ZabbixHost, zabbixv1.ZabbixHostTargetStatus], error) {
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
	return &hostHandler{
		api: api, reader: r.Client, instance: instance, operatorNamespace: r.OperatorNamespace, checksumKey: token,
	}, nil
}

// enqueueReferencing enqueues the hosts that reference a changed resource by name.
func (r *ZabbixHostReconciler) enqueueReferencing(index string) handler.EventHandler {
	return handler.EnqueueRequestsFromMapFunc(func(ctx context.Context, object client.Object) []reconcile.Request {
		return r.listReferencing(ctx, index, object.GetName())
	})
}

// mapSecret enqueues the hosts that read values from a changed Secret in the operator namespace.
func (r *ZabbixHostReconciler) mapSecret(ctx context.Context, object client.Object) []reconcile.Request {
	if r.OperatorNamespace == "" || object.GetNamespace() != r.OperatorNamespace {
		return nil
	}
	return r.listReferencing(ctx, secretIndex, object.GetName())
}

func (r *ZabbixHostReconciler) listReferencing(ctx context.Context, index, name string) []reconcile.Request {
	hosts := &zabbixv1.ZabbixHostList{}
	if err := r.List(ctx, hosts, client.MatchingFields{index: name}); err != nil {
		log.FromContext(ctx).Error(err, "Failed to list ZabbixHosts referencing a changed resource", "index", index, "name", name)
		return nil
	}
	requests := make([]reconcile.Request, 0, len(hosts.Items))
	for i := range hosts.Items {
		requests = append(requests, reconcile.Request{NamespacedName: client.ObjectKeyFromObject(&hosts.Items[i])})
	}
	return requests
}
