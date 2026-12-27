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

package zabbixobject

import (
	"context"

	"k8s.io/apimachinery/pkg/api/meta"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

// Index is a field index of the resources that reference other resources by name.
type Index struct {
	// Name is the field index name, e.g. "spec.roleRef.name".
	Name string
	// Extract returns the referenced names of a resource.
	Extract func(obj client.Object) []string
}

// EnqueueReferencing returns a map function that enqueues the resources of newList that
// reference a changed resource through index.
func EnqueueReferencing(reader client.Reader, newList func() client.ObjectList, index string) handler.MapFunc {
	return func(ctx context.Context, object client.Object) []reconcile.Request {
		return listReferencing(ctx, reader, newList, index, object.GetName())
	}
}

// EnqueueSecretReferencing is EnqueueReferencing for Secrets, which are only read from namespace.
func EnqueueSecretReferencing(
	reader client.Reader, newList func() client.ObjectList, index, namespace string,
) handler.MapFunc {
	return func(ctx context.Context, object client.Object) []reconcile.Request {
		if namespace == "" || object.GetNamespace() != namespace {
			return nil
		}
		return listReferencing(ctx, reader, newList, index, object.GetName())
	}
}

func listReferencing(
	ctx context.Context, reader client.Reader, newList func() client.ObjectList, index, name string,
) []reconcile.Request {
	list := newList()
	if err := reader.List(ctx, list, client.MatchingFields{index: name}); err != nil {
		log.FromContext(ctx).Error(err, "Failed to list resources referencing a changed resource", "index", index, "name", name)
		return nil
	}
	items, err := meta.ExtractList(list)
	if err != nil {
		log.FromContext(ctx).Error(err, "Failed to extract resources referencing a changed resource", "index", index)
		return nil
	}
	requests := make([]reconcile.Request, 0, len(items))
	for _, item := range items {
		if obj, ok := item.(client.Object); ok {
			requests = append(requests, reconcile.Request{NamespacedName: client.ObjectKeyFromObject(obj)})
		}
	}
	return requests
}

// Unique returns names without duplicates and empty names, keeping their order.
func Unique(names ...string) []string {
	seen := make(map[string]bool, len(names))
	unique := make([]string, 0, len(names))
	for _, name := range names {
		if name != "" && !seen[name] {
			seen[name] = true
			unique = append(unique, name)
		}
	}
	return unique
}
