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

package zabbixproxygroup

import (
	"context"
	"time"

	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixsync"
)

const proxyGroupFinalizer = "zabbix.swisscom.com/proxygroup-cleanup"

// ZabbixProxyGroupReconciler reconciles a ZabbixProxyGroup object.
// The reconciliation is shared with ZabbixHostGroup and ZabbixTemplateGroup, see package zabbixsync.
type ZabbixProxyGroupReconciler struct {
	client.Client
	Scheme                 *runtime.Scheme
	DefaultResyncPeriod    *time.Duration
	MaxConcurrentInstances int
	ResyncJitter           int
	// NewAPI overrides the Zabbix API client, e.g. in tests.
	NewAPI func(apiURL, token string) (API, error)
}

func NewReconciler(o zabbixsync.Options) *ZabbixProxyGroupReconciler {
	return &ZabbixProxyGroupReconciler{Client: o.Client, Scheme: o.Scheme,
		DefaultResyncPeriod: o.DefaultResyncPeriod, MaxConcurrentInstances: o.MaxConcurrentInstances, ResyncJitter: o.ResyncJitter}
}

// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixproxygroups,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixproxygroups/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixproxygroups/finalizers,verbs=update
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixinstances,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch

func (r *ZabbixProxyGroupReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	return r.groupReconciler().Reconcile(ctx, req)
}

// SetupWithManager sets up the controller with the Manager.
func (r *ZabbixProxyGroupReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return r.groupReconciler().SetupWithManager(mgr)
}

func (r *ZabbixProxyGroupReconciler) groupReconciler() *zabbixsync.Reconciler[*zabbixv1.ZabbixProxyGroup, zabbixv1.ZabbixGroupTargetStatus] {
	return &zabbixsync.Reconciler[*zabbixv1.ZabbixProxyGroup, zabbixv1.ZabbixGroupTargetStatus]{
		Client:                 r.Client,
		Name:                   "zabbixproxygroup",
		Description:            "proxy group",
		Finalizer:              proxyGroupFinalizer,
		NewObject:              func() *zabbixv1.ZabbixProxyGroup { return &zabbixv1.ZabbixProxyGroup{} },
		NewList:                func() client.ObjectList { return &zabbixv1.ZabbixProxyGroupList{} },
		DefaultResyncPeriod:    r.DefaultResyncPeriod,
		MaxConcurrentInstances: r.MaxConcurrentInstances,
		ResyncJitter:           r.ResyncJitter,
		NewHandler:             r.newHandler,
	}
}

func (r *ZabbixProxyGroupReconciler) newHandler(
	_ *zabbixv1.ZabbixInstance, apiURL, token string,
) (zabbixsync.Handler[*zabbixv1.ZabbixProxyGroup, zabbixv1.ZabbixGroupTargetStatus], error) {
	if r.NewAPI != nil {
		api, err := r.NewAPI(apiURL, token)
		if err != nil {
			return nil, err
		}
		return &handler{api: api}, nil
	}
	caller, err := zabbixsync.NewCaller(apiURL, token)
	if err != nil {
		return nil, err
	}
	return &handler{api: NewAPI(caller)}, nil
}
