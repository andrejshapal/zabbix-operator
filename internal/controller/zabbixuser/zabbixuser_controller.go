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

package zabbixuser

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
	userFinalizer = "zabbix.swisscom.com/user-cleanup"

	roleRefIndex      = "spec.roleRef.name"
	userGroupRefIndex = "spec.userGroupRefs.name"
	mediaTypeRefIndex = "spec.medias.mediaTypeRef.name"
	secretIndex       = "spec.passwordFrom.secretKeyRef.name"
)

// ZabbixUserReconciler reconciles a ZabbixUser object.
// The reconciliation is shared with the other Zabbix objects, see package zabbixobject.
type ZabbixUserReconciler zabbixsync.Options

// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixusers,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixusers/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixusers/finalizers,verbs=update
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixroles,verbs=get;list;watch
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixusergroups,verbs=get;list;watch
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixmediatypes,verbs=get;list;watch
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixinstances,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch;create;update;delete

func (r *ZabbixUserReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	return controller.Reconciler(zabbixsync.Options(*r)).Reconcile(ctx, req)
}

// SetupWithManager sets up the controller with the Manager.
func (r *ZabbixUserReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return controller.SetupWithManager(mgr, zabbixsync.Options(*r))
}

var controller = &zabbixobject.Controller[*zabbixv1.ZabbixUser, zabbixv1.ZabbixUserTargetStatus]{
	Name:      "zabbixuser",
	Finalizer: userFinalizer,
	Kind:      kind,
	NewObject: func() *zabbixv1.ZabbixUser { return &zabbixv1.ZabbixUser{} },
	NewList:   func() client.ObjectList { return &zabbixv1.ZabbixUserList{} },
	Watches: []zabbixobject.Watch{
		{Object: &zabbixv1.ZabbixRole{}, Index: zabbixobject.Index{Name: roleRefIndex, Extract: indexRoleRef}},
		{Object: &zabbixv1.ZabbixUserGroup{}, Index: zabbixobject.Index{Name: userGroupRefIndex, Extract: indexUserGroupRefs}},
		{Object: &zabbixv1.ZabbixMediaType{}, Index: zabbixobject.Index{Name: mediaTypeRefIndex, Extract: indexMediaTypeRefs}},
		{Object: &corev1.Secret{}, Index: zabbixobject.Index{Name: secretIndex, Extract: indexSecret}},
	},
	Owns:       []client.Object{&corev1.Secret{}},
	Validate:   validate,
	Desired:    desired,
	ObjectName: func(user *zabbixv1.ZabbixUser) string { return user.Spec.Username },
	ID:         func(target zabbixv1.ZabbixUserTargetStatus) string { return target.UserID },
	LastSecretChecksum: func(target zabbixv1.ZabbixUserTargetStatus) string {
		return target.PasswordChecksum
	},
	Observed: func(target zabbixv1.ZabbixUserTargetStatus, id, checksum string) zabbixv1.ZabbixUserTargetStatus {
		target.UserID = id
		target.PasswordChecksum = checksum
		return target
	},
	AfterEnsure: reconcileAPITokens,
	AfterDelete: cleanupAPITokens,
}

func indexRoleRef(obj client.Object) []string {
	return zabbixobject.Unique(obj.(*zabbixv1.ZabbixUser).Spec.RoleRef.Name)
}

func indexUserGroupRefs(obj client.Object) []string {
	spec := &obj.(*zabbixv1.ZabbixUser).Spec
	names := make([]string, 0, len(spec.UserGroupRefs))
	for _, ref := range spec.UserGroupRefs {
		names = append(names, ref.Name)
	}
	return zabbixobject.Unique(names...)
}

func indexMediaTypeRefs(obj client.Object) []string {
	spec := &obj.(*zabbixv1.ZabbixUser).Spec
	names := make([]string, 0, len(spec.Medias))
	for _, media := range spec.Medias {
		names = append(names, media.MediaTypeRef.Name)
	}
	return zabbixobject.Unique(names...)
}

func indexSecret(obj client.Object) []string {
	if source := obj.(*zabbixv1.ZabbixUser).Spec.PasswordFrom; source != nil {
		return []string{source.SecretKeyRef.Name}
	}
	return nil
}
