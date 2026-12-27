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

package zabbixmediatype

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
	mediaTypeFinalizer = "zabbix.swisscom.com/mediatype-cleanup"

	// secretIndex indexes media types by the names of the Secrets in the operator namespace.
	secretIndex = "spec.secretRefs"
)

// ZabbixMediaTypeReconciler reconciles a ZabbixMediaType object.
// The reconciliation is shared with the other Zabbix objects, see package zabbixobject.
type ZabbixMediaTypeReconciler zabbixsync.Options

// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixmediatypes,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixmediatypes/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixmediatypes/finalizers,verbs=update
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixinstances,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch

func (r *ZabbixMediaTypeReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	return controller.Reconciler(zabbixsync.Options(*r)).Reconcile(ctx, req)
}

// SetupWithManager sets up the controller with the Manager.
func (r *ZabbixMediaTypeReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return controller.SetupWithManager(mgr, zabbixsync.Options(*r))
}

var controller = &zabbixobject.Controller[*zabbixv1.ZabbixMediaType, zabbixv1.ZabbixMediaTypeTargetStatus]{
	Name:      "zabbixmediatype",
	Finalizer: mediaTypeFinalizer,
	Kind:      kind,
	NewObject: func() *zabbixv1.ZabbixMediaType { return &zabbixv1.ZabbixMediaType{} },
	NewList:   func() client.ObjectList { return &zabbixv1.ZabbixMediaTypeList{} },
	Watches: []zabbixobject.Watch{
		{Object: &corev1.Secret{}, Index: zabbixobject.Index{Name: secretIndex, Extract: indexSecrets}},
	},
	Desired:    desired,
	ObjectName: func(mediaType *zabbixv1.ZabbixMediaType) string { return mediaType.Spec.Name },
	ID:         func(target zabbixv1.ZabbixMediaTypeTargetStatus) string { return target.MediaTypeID },
	LastSecretChecksum: func(target zabbixv1.ZabbixMediaTypeTargetStatus) string {
		return target.SecretChecksum
	},
	Observed: func(target zabbixv1.ZabbixMediaTypeTargetStatus, id, checksum string) zabbixv1.ZabbixMediaTypeTargetStatus {
		target.MediaTypeID = id
		target.SecretChecksum = checksum
		return target
	},
}

func indexSecrets(obj client.Object) []string {
	spec := &obj.(*zabbixv1.ZabbixMediaType).Spec
	var names []string
	for _, source := range []*zabbixv1.ZabbixSecretValueSource{spec.PasswordFrom, spec.ClientSecretFrom} {
		if source != nil {
			names = append(names, source.SecretKeyRef.Name)
		}
	}
	return zabbixobject.Unique(names...)
}
