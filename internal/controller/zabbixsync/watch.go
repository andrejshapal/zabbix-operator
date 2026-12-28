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

package zabbixsync

import (
	"bytes"
	"maps"
	"slices"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/zabbixapi"
)

const (
	instanceIndex      = "zabbix.swisscom.com/instance-candidate"
	complexSelectorKey = "expressions"
)

func lifecycleChanged(old, current client.Object) bool {
	before, had := old.GetAnnotations()[ManualRequestAnnotation]
	after, has := current.GetAnnotations()[ManualRequestAnnotation]
	return had != has || before != after || old.GetUID() != current.GetUID() ||
		old.GetGeneration() != current.GetGeneration() ||
		!old.GetDeletionTimestamp().Equal(current.GetDeletionTimestamp()) ||
		!slices.Equal(old.GetFinalizers(), current.GetFinalizers())
}

func primaryPredicate() predicate.Funcs {
	return predicate.Funcs{UpdateFunc: func(e event.UpdateEvent) bool {
		// Reconcile returns immediately after adding the finalizer and relies on this event.
		return lifecycleChanged(e.ObjectOld, e.ObjectNew)
	}}
}

func instancePredicate() predicate.Funcs {
	return predicate.Funcs{UpdateFunc: func(e event.UpdateEvent) bool {
		old := e.ObjectOld.(*zabbixv1.ZabbixInstance)
		current := e.ObjectNew.(*zabbixv1.ZabbixInstance)
		if lifecycleChanged(old, current) || !maps.Equal(old.Labels, current.Labels) {
			return true
		}
		// User groups refer to LDAP user directories by name.
		if !slices.EqualFunc(old.Status.LDAPUserDirectories, current.Status.LDAPUserDirectories,
			func(a, b zabbixv1.ZabbixUserDirectoryStatus) bool {
				return a.Name == b.Name && a.UserDirectoryID == b.UserDirectoryID
			}) {
			return true
		}
		for _, name := range []string{"Available", "Ready"} {
			a := meta.FindStatusCondition(old.Status.Conditions, name)
			b := meta.FindStatusCondition(current.Status.Conditions, name)
			if (a == nil) != (b == nil) || (a != nil && a.Status != b.Status) {
				return true
			}
		}
		return false
	}}
}

func credentialOwner(obj client.Object) *metav1.OwnerReference {
	owner := metav1.GetControllerOf(obj)
	if owner == nil || owner.APIVersion != zabbixv1.GroupVersion.String() || owner.Kind != "ZabbixInstance" ||
		obj.GetName() != zabbixapi.OperatorSecretName(owner.Name) {
		return nil
	}
	return owner
}

func credentialPredicate() predicate.Funcs {
	return predicate.Funcs{
		CreateFunc: func(e event.CreateEvent) bool { return credentialOwner(e.Object) != nil },
		DeleteFunc: func(e event.DeleteEvent) bool { return credentialOwner(e.Object) != nil },
		UpdateFunc: func(e event.UpdateEvent) bool {
			old, current := e.ObjectOld.(*corev1.Secret), e.ObjectNew.(*corev1.Secret)
			a, b := credentialOwner(old), credentialOwner(current)
			if a == nil || b == nil {
				return a != b
			}
			return a.UID != b.UID || a.Name != b.Name || lifecycleChanged(old, current) ||
				!maps.EqualFunc(old.Data, current.Data, bytes.Equal)
		},
	}
}

func (r *Reconciler[T, S]) instanceIndexKeys(object client.Object) []string {
	obj := object.(T)
	selector := obj.GetSyncSpec().ZabbixInstanceSelector
	var keys []string
	switch {
	case len(selector.MatchExpressions) != 0:
		// Negative expressions can match even an instance without labels.
		keys = append(keys, complexSelectorKey)
	case len(selector.MatchLabels) != 0:
		// All labels are required. Index one stable pair and verify the rest in mapInstance.
		var anchor string
		for key := range selector.MatchLabels {
			if anchor == "" || key < anchor {
				anchor = key
			}
		}
		keys = append(keys, "label:"+anchor+"="+selector.MatchLabels[anchor])
	}
	for _, target := range *obj.GetTargets() {
		status := target.GetTargetStatus()
		keys = append(keys, "target:"+status.Namespace+"/"+status.Name)
	}
	return keys
}

func instanceLookupKeys(instance *zabbixv1.ZabbixInstance) []string {
	keys := make([]string, 0, 2+len(instance.Labels))
	keys = append(keys, "target:"+instance.Namespace+"/"+instance.Name, complexSelectorKey)
	for key, value := range instance.Labels {
		keys = append(keys, "label:"+key+"="+value)
	}
	return keys
}
