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

package zabbixhostgroup

import (
	"context"
	"time"

	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixsync"
)

const hostGroupFinalizer = "zabbix.swisscom.com/hostgroup-cleanup"

// ZabbixHostGroupReconciler reconciles a ZabbixHostGroup object.
// The reconciliation is shared with ZabbixTemplateGroup, see package zabbixsync.
type ZabbixHostGroupReconciler struct {
	client.Client
	Scheme                 *runtime.Scheme
	DefaultResyncPeriod    *time.Duration
	MaxConcurrentInstances int
	ResyncJitter           int
	// NewAPI overrides the Zabbix API client, e.g. in tests.
	NewAPI func(apiURL, token string) (zabbixsync.API, error)
}

func NewReconciler(o zabbixsync.Options) *ZabbixHostGroupReconciler {
	return &ZabbixHostGroupReconciler{Client: o.Client, Scheme: o.Scheme,
		DefaultResyncPeriod: o.DefaultResyncPeriod, MaxConcurrentInstances: o.MaxConcurrentInstances, ResyncJitter: o.ResyncJitter}
}

// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixhostgroups,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixhostgroups/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixhostgroups/finalizers,verbs=update
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixinstances,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch

func (r *ZabbixHostGroupReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	return r.groupReconciler().Reconcile(ctx, req)
}

// SetupWithManager sets up the controller with the Manager.
func (r *ZabbixHostGroupReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return r.groupReconciler().SetupWithManager(mgr)
}

func (r *ZabbixHostGroupReconciler) groupReconciler() *zabbixsync.Reconciler[*zabbixv1.ZabbixHostGroup, zabbixv1.ZabbixGroupTargetStatus] {
	return &zabbixsync.Reconciler[*zabbixv1.ZabbixHostGroup, zabbixv1.ZabbixGroupTargetStatus]{
		Client:                 r.Client,
		Name:                   "zabbixhostgroup",
		Description:            zabbixsync.HostGroups.Description,
		Finalizer:              hostGroupFinalizer,
		NewObject:              func() *zabbixv1.ZabbixHostGroup { return &zabbixv1.ZabbixHostGroup{} },
		NewList:                func() client.ObjectList { return &zabbixv1.ZabbixHostGroupList{} },
		DefaultResyncPeriod:    r.DefaultResyncPeriod,
		MaxConcurrentInstances: r.MaxConcurrentInstances,
		ResyncJitter:           r.ResyncJitter,
		NewHandler:             zabbixsync.NewGroupHandler[*zabbixv1.ZabbixHostGroup](zabbixsync.HostGroups, r.NewAPI),
	}
}
