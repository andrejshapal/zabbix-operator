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

package zabbixinstance

import (
	"context"
	"fmt"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/apiutil"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
)

// fieldOwner is the server-side apply field manager of the operator.
const fieldOwner = client.FieldOwner("zabbix-operator")

// apply server-side applies the desired state of obj owned by the instance.
//
// Only the fields set on obj are owned by the operator. Defaults filled in by the API server
// (strategy, revisionHistoryLimit, allocated nodePorts, ...) and fields set by other tools
// (annotations, labels, ...) are preserved, and a reconcile without changes is a no-op.
// A field set by a previous apply and omitted now is removed.
func (r *ZabbixInstanceReconciler) apply(ctx context.Context, instance *zabbixv1.ZabbixInstance, obj client.Object) error {
	if err := controllerutil.SetControllerReference(instance, obj, r.Scheme); err != nil {
		return err
	}
	gvk, err := apiutil.GVKForObject(obj, r.Scheme)
	if err != nil {
		return err
	}
	content, err := runtime.DefaultUnstructuredConverter.ToUnstructured(obj)
	if err != nil {
		return fmt.Errorf("convert %s %s to unstructured: %w", gvk.Kind, client.ObjectKeyFromObject(obj), err)
	}
	// Typed objects always serialize these fields; applying them would claim ownership of
	// values the operator does not manage.
	delete(content, "status")
	pruneUnmanagedFields(content)

	desired := &unstructured.Unstructured{Object: content}
	desired.SetGroupVersionKind(gvk)
	if err := r.Apply(ctx, client.ApplyConfigurationFromUnstructured(desired), fieldOwner, client.ForceOwnership); err != nil {
		return fmt.Errorf("apply %s %s: %w", gvk.Kind, client.ObjectKeyFromObject(obj), err)
	}
	return nil
}

// pruneUnmanagedFields removes null creationTimestamps and empty status objects, e.g. in pod and
// volume claim templates.
func pruneUnmanagedFields(value any) {
	switch typed := value.(type) {
	case map[string]any:
		for key, child := range typed {
			if key == "creationTimestamp" && child == nil {
				delete(typed, key)
				continue
			}
			if status, ok := child.(map[string]any); ok && key == "status" && len(status) == 0 {
				delete(typed, key)
				continue
			}
			pruneUnmanagedFields(child)
		}
	case []any:
		for _, child := range typed {
			pruneUnmanagedFields(child)
		}
	}
}
