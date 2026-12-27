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

package zabbixrole

import (
	"context"

	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixobject"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixsync"
)

const roleFinalizer = "zabbix.swisscom.com/role-cleanup"

// ZabbixRoleReconciler reconciles a ZabbixRole object.
// The reconciliation is shared with the other Zabbix objects, see package zabbixobject.
type ZabbixRoleReconciler zabbixsync.Options

// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixroles,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixroles/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixroles/finalizers,verbs=update
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixinstances,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch

func (r *ZabbixRoleReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	return controller.Reconciler(zabbixsync.Options(*r)).Reconcile(ctx, req)
}

// SetupWithManager sets up the controller with the Manager.
func (r *ZabbixRoleReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return controller.SetupWithManager(mgr, zabbixsync.Options(*r))
}

var controller = &zabbixobject.Controller[*zabbixv1.ZabbixRole, zabbixv1.ZabbixRoleTargetStatus]{
	Name:               "zabbixrole",
	Finalizer:          roleFinalizer,
	Kind:               kind,
	NewObject:          func() *zabbixv1.ZabbixRole { return &zabbixv1.ZabbixRole{} },
	NewList:            func() client.ObjectList { return &zabbixv1.ZabbixRoleList{} },
	Desired:            desired,
	ObjectName:         func(role *zabbixv1.ZabbixRole) string { return role.Spec.Name },
	ID:                 func(target zabbixv1.ZabbixRoleTargetStatus) string { return target.RoleID },
	LastSecretChecksum: func(zabbixv1.ZabbixRoleTargetStatus) string { return "" },
	Observed: func(target zabbixv1.ZabbixRoleTargetStatus, id, _ string) zabbixv1.ZabbixRoleTargetStatus {
		target.RoleID = id
		return target
	},
}
