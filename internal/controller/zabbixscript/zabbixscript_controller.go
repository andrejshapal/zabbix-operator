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

package zabbixscript

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixobject"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixsync"
)

const (
	scriptFinalizer = "zabbix.swisscom.com/script-cleanup"

	hostGroupRefIndex = "spec.hostGroupRef.name"
	userGroupRefIndex = "spec.userGroupRef.name"
	secretIndex       = "spec.passwordFrom.secretKeyRef.name"
)

// ZabbixScriptReconciler reconciles a ZabbixScript object.
// The reconciliation is shared with the other Zabbix objects, see package zabbixobject.
type ZabbixScriptReconciler zabbixsync.Options

// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixscripts,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixscripts/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixscripts/finalizers,verbs=update
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixhostgroups,verbs=get;list;watch
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixusergroups,verbs=get;list;watch
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixinstances,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch

func (r *ZabbixScriptReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	return controller.Reconciler(zabbixsync.Options(*r)).Reconcile(ctx, req)
}

// SetupWithManager sets up the controller with the Manager.
func (r *ZabbixScriptReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return controller.SetupWithManager(mgr, zabbixsync.Options(*r))
}

var controller = &zabbixobject.Controller[*zabbixv1.ZabbixScript, zabbixv1.ZabbixScriptTargetStatus]{
	Name:      "zabbixscript",
	Finalizer: scriptFinalizer,
	Kind:      kind,
	NewObject: func() *zabbixv1.ZabbixScript { return &zabbixv1.ZabbixScript{} },
	NewList:   func() client.ObjectList { return &zabbixv1.ZabbixScriptList{} },
	Watches: []zabbixobject.Watch{
		{Object: &zabbixv1.ZabbixHostGroup{}, Index: zabbixobject.Index{Name: hostGroupRefIndex, Extract: indexHostGroupRef}},
		{Object: &zabbixv1.ZabbixUserGroup{}, Index: zabbixobject.Index{Name: userGroupRefIndex, Extract: indexUserGroupRef}},
		{Object: &corev1.Secret{}, Index: zabbixobject.Index{Name: secretIndex, Extract: indexSecret}},
	},
	Desired:    desired,
	ObjectName: func(script *zabbixv1.ZabbixScript) string { return script.Spec.Name },
	ID:         func(target zabbixv1.ZabbixScriptTargetStatus) string { return target.ScriptID },
	LastSecretChecksum: func(target zabbixv1.ZabbixScriptTargetStatus) string {
		return target.PasswordChecksum
	},
	Observed: func(target zabbixv1.ZabbixScriptTargetStatus, id, checksum string) zabbixv1.ZabbixScriptTargetStatus {
		target.ScriptID = id
		target.PasswordChecksum = checksum
		return target
	},
}

func indexHostGroupRef(obj client.Object) []string {
	if ref := obj.(*zabbixv1.ZabbixScript).Spec.HostGroupRef; ref != nil {
		return []string{ref.Name}
	}
	return nil
}

func indexUserGroupRef(obj client.Object) []string {
	if ref := obj.(*zabbixv1.ZabbixScript).Spec.UserGroupRef; ref != nil {
		return []string{ref.Name}
	}
	return nil
}

func indexSecret(obj client.Object) []string {
	if source := obj.(*zabbixv1.ZabbixScript).Spec.PasswordFrom; source != nil {
		return []string{source.SecretKeyRef.Name}
	}
	return nil
}
