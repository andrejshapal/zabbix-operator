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
	templateFinalizer = "zabbix.swisscom.com/template-cleanup"

	// templateGroupRefIndex indexes templates by the names of the referenced ZabbixTemplateGroups.
	templateGroupRefIndex = "spec.templateGroupRefs.name"
	// templateRefIndex indexes templates by the names of the referenced ZabbixTemplates.
	templateRefIndex = "spec.templateRefs.name"
	// hostGroupRefIndex indexes templates by the names of the ZabbixHostGroups referenced by host prototypes.
	hostGroupRefIndex = "spec.discovery_rules.host_prototypes.hostGroupRefs.name"
	// macroSecretIndex indexes templates by the names of the macro Secrets in the operator namespace.
	macroSecretIndex = "spec.macros.valueFrom.secretKeyRef.name"
)

// ZabbixTemplateReconciler reconciles a ZabbixTemplate object.
// The reconciliation is shared with the Zabbix group resources, see package zabbixsync.
type ZabbixTemplateReconciler struct {
	client.Client
	Scheme                 *runtime.Scheme
	DefaultResyncPeriod    *time.Duration
	MaxConcurrentInstances int
	ResyncJitter           int
	// OperatorNamespace is the namespace of the macro Secrets.
	OperatorNamespace string
	// NewAPI overrides the Zabbix API client, e.g. in tests.
	NewAPI func(apiURL, token string) (API, error)
}

func NewReconciler(o zabbixsync.Options) *ZabbixTemplateReconciler {
	return &ZabbixTemplateReconciler{Client: o.Client, Scheme: o.Scheme, OperatorNamespace: o.OperatorNamespace,
		DefaultResyncPeriod: o.DefaultResyncPeriod, MaxConcurrentInstances: o.MaxConcurrentInstances, ResyncJitter: o.ResyncJitter}
}

// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixtemplates,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixtemplates/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixtemplates/finalizers,verbs=update
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixtemplategroups,verbs=get;list;watch
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixhostgroups,verbs=get;list;watch
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixinstances,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch

func (r *ZabbixTemplateReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	return r.templateReconciler().Reconcile(ctx, req)
}

// SetupWithManager sets up the controller with the Manager.
func (r *ZabbixTemplateReconciler) SetupWithManager(mgr ctrl.Manager) error {
	ctx := context.Background()
	indexer := mgr.GetFieldIndexer()
	for index, extract := range indexes {
		if err := indexer.IndexField(ctx, &zabbixv1.ZabbixTemplate{}, index, extract); err != nil {
			return err
		}
	}
	return r.templateReconciler().SetupWithManager(mgr)
}

// indexes extract the names of the resources referenced by templates.
var indexes = map[string]client.IndexerFunc{
	templateGroupRefIndex: indexSpec(func(spec *zabbixv1.ZabbixTemplateSpec) []string {
		names := make([]string, 0, len(spec.TemplateGroupRefs))
		for _, ref := range spec.TemplateGroupRefs {
			names = append(names, ref.Name)
		}
		return names
	}),
	templateRefIndex:  indexSpec(TemplateRefNames),
	hostGroupRefIndex: indexSpec(HostGroupRefNames),
	macroSecretIndex:  indexSpec(MacroSecretNames),
}

func indexSpec(extract func(*zabbixv1.ZabbixTemplateSpec) []string) client.IndexerFunc {
	return func(object client.Object) []string {
		template, ok := object.(*zabbixv1.ZabbixTemplate)
		if !ok {
			return nil
		}
		return extract(&template.Spec)
	}
}

func (r *ZabbixTemplateReconciler) templateReconciler() *zabbixsync.Reconciler[*zabbixv1.ZabbixTemplate, zabbixv1.ZabbixTemplateTargetStatus] {
	return &zabbixsync.Reconciler[*zabbixv1.ZabbixTemplate, zabbixv1.ZabbixTemplateTargetStatus]{
		Client:                 r.Client,
		Name:                   "zabbixtemplate",
		Description:            "template",
		Finalizer:              templateFinalizer,
		NewObject:              func() *zabbixv1.ZabbixTemplate { return &zabbixv1.ZabbixTemplate{} },
		NewList:                func() client.ObjectList { return &zabbixv1.ZabbixTemplateList{} },
		DefaultResyncPeriod:    r.DefaultResyncPeriod,
		MaxConcurrentInstances: r.MaxConcurrentInstances,
		ResyncJitter:           r.ResyncJitter,
		NewHandler:             r.newHandler,
		Validate:               func(template *zabbixv1.ZabbixTemplate) error { return Validate(&template.Spec) },
		Watches: func(b *builder.Builder) *builder.Builder {
			return b.
				Watches(&zabbixv1.ZabbixTemplateGroup{}, r.enqueueReferencing(templateGroupRefIndex)).
				Watches(&zabbixv1.ZabbixHostGroup{}, r.enqueueReferencing(hostGroupRefIndex)).
				Watches(&zabbixv1.ZabbixTemplate{}, r.enqueueReferencing(templateRefIndex)).
				Watches(&corev1.Secret{}, handler.EnqueueRequestsFromMapFunc(r.mapMacroSecret))
		},
	}
}

func (r *ZabbixTemplateReconciler) newHandler(
	instance *zabbixv1.ZabbixInstance, apiURL, token string,
) (zabbixsync.Handler[*zabbixv1.ZabbixTemplate, zabbixv1.ZabbixTemplateTargetStatus], error) {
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
	return &templateHandler{
		api: api, reader: r.Client, instance: instance, operatorNamespace: r.OperatorNamespace, checksumKey: token,
	}, nil
}

// enqueueReferencing enqueues the templates that reference a changed resource by name.
func (r *ZabbixTemplateReconciler) enqueueReferencing(index string) handler.EventHandler {
	return handler.EnqueueRequestsFromMapFunc(func(ctx context.Context, object client.Object) []reconcile.Request {
		return r.listReferencing(ctx, index, object.GetName())
	})
}

// mapMacroSecret enqueues the templates that read macro values from a changed Secret in the operator namespace.
func (r *ZabbixTemplateReconciler) mapMacroSecret(ctx context.Context, object client.Object) []reconcile.Request {
	if r.OperatorNamespace == "" || object.GetNamespace() != r.OperatorNamespace {
		return nil
	}
	return r.listReferencing(ctx, macroSecretIndex, object.GetName())
}

func (r *ZabbixTemplateReconciler) listReferencing(ctx context.Context, index, name string) []reconcile.Request {
	templates := &zabbixv1.ZabbixTemplateList{}
	if err := r.List(ctx, templates, client.MatchingFields{index: name}); err != nil {
		log.FromContext(ctx).Error(err, "Failed to list ZabbixTemplates referencing a changed resource", "index", index, "name", name)
		return nil
	}
	requests := make([]reconcile.Request, 0, len(templates.Items))
	for i := range templates.Items {
		requests = append(requests, reconcile.Request{NamespacedName: client.ObjectKeyFromObject(&templates.Items[i])})
	}
	return requests
}
