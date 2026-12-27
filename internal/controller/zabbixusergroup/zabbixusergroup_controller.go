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

package zabbixusergroup

import (
	"context"

	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixobject"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixsync"
)

const (
	userGroupFinalizer = "zabbix.swisscom.com/usergroup-cleanup"

	// hostGroupRefIndex indexes user groups by the names of the referenced ZabbixHostGroups.
	hostGroupRefIndex = "spec.hostGroupRefs"
	// templateGroupRefIndex indexes user groups by the names of the referenced ZabbixTemplateGroups.
	templateGroupRefIndex = "spec.templateGroupRights.templateGroupRef.name"
)

// ZabbixUserGroupReconciler reconciles a ZabbixUserGroup object.
// The reconciliation is shared with the other Zabbix objects, see package zabbixobject.
type ZabbixUserGroupReconciler zabbixsync.Options

// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixusergroups,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixusergroups/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixusergroups/finalizers,verbs=update
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixhostgroups,verbs=get;list;watch
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixtemplategroups,verbs=get;list;watch
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixinstances,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch

func (r *ZabbixUserGroupReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	return controller.Reconciler(zabbixsync.Options(*r)).Reconcile(ctx, req)
}

// SetupWithManager sets up the controller with the Manager.
func (r *ZabbixUserGroupReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return controller.SetupWithManager(mgr, zabbixsync.Options(*r))
}

var controller = &zabbixobject.Controller[*zabbixv1.ZabbixUserGroup, zabbixv1.ZabbixUserGroupTargetStatus]{
	Name:      "zabbixusergroup",
	Finalizer: userGroupFinalizer,
	Kind:      kind,
	NewObject: func() *zabbixv1.ZabbixUserGroup { return &zabbixv1.ZabbixUserGroup{} },
	NewList:   func() client.ObjectList { return &zabbixv1.ZabbixUserGroupList{} },
	Watches: []zabbixobject.Watch{
		{Object: &zabbixv1.ZabbixHostGroup{}, Index: zabbixobject.Index{Name: hostGroupRefIndex, Extract: indexHostGroupRefs}},
		{Object: &zabbixv1.ZabbixTemplateGroup{}, Index: zabbixobject.Index{Name: templateGroupRefIndex, Extract: indexTemplateGroupRefs}},
	},
	Desired:            desired,
	ObjectName:         func(group *zabbixv1.ZabbixUserGroup) string { return group.Spec.Name },
	ID:                 func(target zabbixv1.ZabbixUserGroupTargetStatus) string { return target.UserGroupID },
	LastSecretChecksum: func(zabbixv1.ZabbixUserGroupTargetStatus) string { return "" },
	Observed: func(target zabbixv1.ZabbixUserGroupTargetStatus, id, _ string) zabbixv1.ZabbixUserGroupTargetStatus {
		target.UserGroupID = id
		return target
	},
}

func indexHostGroupRefs(obj client.Object) []string {
	group := obj.(*zabbixv1.ZabbixUserGroup)
	names := make([]string, 0, len(group.Spec.HostGroupRights)+len(group.Spec.TagFilters))
	for _, right := range group.Spec.HostGroupRights {
		names = append(names, right.HostGroupRef.Name)
	}
	for _, filter := range group.Spec.TagFilters {
		names = append(names, filter.HostGroupRef.Name)
	}
	return zabbixobject.Unique(names...)
}

func indexTemplateGroupRefs(obj client.Object) []string {
	group := obj.(*zabbixv1.ZabbixUserGroup)
	names := make([]string, 0, len(group.Spec.TemplateGroupRights))
	for _, right := range group.Spec.TemplateGroupRights {
		names = append(names, right.TemplateGroupRef.Name)
	}
	return zabbixobject.Unique(names...)
}
