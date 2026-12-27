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

package zabbixglobalmacro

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
	globalMacroFinalizer = "zabbix.swisscom.com/globalmacro-cleanup"

	// valueSecretIndex indexes global macros by the name of the value Secret in the operator namespace.
	valueSecretIndex = "spec.valueFrom.secretKeyRef.name"
)

// ZabbixGlobalMacroReconciler reconciles a ZabbixGlobalMacro object.
// The reconciliation is shared with the other cluster-scoped Zabbix resources, see package zabbixsync.
type ZabbixGlobalMacroReconciler struct {
	client.Client
	Scheme                 *runtime.Scheme
	DefaultResyncPeriod    *time.Duration
	MaxConcurrentInstances int
	ResyncJitter           int
	// OperatorNamespace is the namespace of the value Secrets.
	OperatorNamespace string
	// NewAPI overrides the Zabbix API client, e.g. in tests.
	NewAPI func(apiURL, token string) (API, error)
}

func NewReconciler(o zabbixsync.Options) *ZabbixGlobalMacroReconciler {
	return &ZabbixGlobalMacroReconciler{Client: o.Client, Scheme: o.Scheme, OperatorNamespace: o.OperatorNamespace,
		DefaultResyncPeriod: o.DefaultResyncPeriod, MaxConcurrentInstances: o.MaxConcurrentInstances, ResyncJitter: o.ResyncJitter}
}

// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixglobalmacros,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixglobalmacros/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixglobalmacros/finalizers,verbs=update
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixinstances,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch

func (r *ZabbixGlobalMacroReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	return r.globalMacroReconciler().Reconcile(ctx, req)
}

// SetupWithManager sets up the controller with the Manager.
func (r *ZabbixGlobalMacroReconciler) SetupWithManager(mgr ctrl.Manager) error {
	err := mgr.GetFieldIndexer().IndexField(context.Background(), &zabbixv1.ZabbixGlobalMacro{}, valueSecretIndex, indexValueSecret)
	if err != nil {
		return err
	}
	return r.globalMacroReconciler().SetupWithManager(mgr)
}

func (r *ZabbixGlobalMacroReconciler) globalMacroReconciler() *zabbixsync.Reconciler[
	*zabbixv1.ZabbixGlobalMacro, zabbixv1.ZabbixGlobalMacroTargetStatus,
] {
	return &zabbixsync.Reconciler[*zabbixv1.ZabbixGlobalMacro, zabbixv1.ZabbixGlobalMacroTargetStatus]{
		Client:                 r.Client,
		Name:                   "zabbixglobalmacro",
		Description:            "global macro",
		Finalizer:              globalMacroFinalizer,
		NewObject:              func() *zabbixv1.ZabbixGlobalMacro { return &zabbixv1.ZabbixGlobalMacro{} },
		NewList:                func() client.ObjectList { return &zabbixv1.ZabbixGlobalMacroList{} },
		DefaultResyncPeriod:    r.DefaultResyncPeriod,
		MaxConcurrentInstances: r.MaxConcurrentInstances,
		ResyncJitter:           r.ResyncJitter,
		NewHandler:             r.newHandler,
		Watches: func(b *builder.Builder) *builder.Builder {
			return b.Watches(&corev1.Secret{}, handler.EnqueueRequestsFromMapFunc(r.mapValueSecret))
		},
	}
}

func (r *ZabbixGlobalMacroReconciler) newHandler(
	_ *zabbixv1.ZabbixInstance, apiURL, token string,
) (zabbixsync.Handler[*zabbixv1.ZabbixGlobalMacro, zabbixv1.ZabbixGlobalMacroTargetStatus], error) {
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
	return &globalMacroHandler{
		api:               api,
		reader:            r.Client,
		operatorNamespace: r.OperatorNamespace,
		checksumKey:       token,
	}, nil
}

func indexValueSecret(object client.Object) []string {
	macro, ok := object.(*zabbixv1.ZabbixGlobalMacro)
	if !ok || macro.Spec.ValueFrom == nil {
		return nil
	}
	return []string{macro.Spec.ValueFrom.SecretKeyRef.Name}
}

// mapValueSecret enqueues the global macros that read their value from a changed Secret in the
// operator namespace.
func (r *ZabbixGlobalMacroReconciler) mapValueSecret(ctx context.Context, object client.Object) []reconcile.Request {
	if r.OperatorNamespace == "" || object.GetNamespace() != r.OperatorNamespace {
		return nil
	}
	macros := &zabbixv1.ZabbixGlobalMacroList{}
	if err := r.List(ctx, macros, client.MatchingFields{valueSecretIndex: object.GetName()}); err != nil {
		log.FromContext(ctx).Error(err, "Failed to list ZabbixGlobalMacros referencing a changed Secret", "name", object.GetName())
		return nil
	}
	requests := make([]reconcile.Request, 0, len(macros.Items))
	for i := range macros.Items {
		requests = append(requests, reconcile.Request{NamespacedName: client.ObjectKeyFromObject(&macros.Items[i])})
	}
	return requests
}
