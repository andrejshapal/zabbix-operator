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

	corev1 "k8s.io/api/core/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/handler"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixsync"
)

// Watch is a field index of references from the reconciled resources to another resource kind,
// which is watched to reconcile the referencing resources when it changes.
type Watch struct {
	Index
	// Object is the referenced kind, e.g. &zabbixv1.ZabbixRole{}. Secrets are only watched in the
	// operator namespace.
	Object client.Object
}

// Controller describes the controller of a resource kind synchronized with a Handler.
type Controller[T zabbixsync.Object[S], S zabbixsync.Target[S]] struct {
	// Name is the controller name, e.g. "zabbixrole".
	Name string
	// Finalizer guards the deletion of the object from Zabbix.
	Finalizer string
	Kind      Kind
	NewObject func() T
	NewList   func() client.ObjectList
	// Watches are the references of the resources.
	Watches []Watch
	// Owns are the Kubernetes resource kinds controlled by the resources, e.g. generated Secrets.
	Owns []client.Object
	// Validate optionally rejects specs that cannot be reconciled, see zabbixsync.Reconciler.
	Validate func(obj T) error

	// Handler functions, see Handler.
	Desired            func(ctx context.Context, c *Context, obj T) (*Desired, error)
	ObjectName         func(obj T) string
	ID                 func(target S) string
	LastSecretChecksum func(target S) string
	Observed           func(target S, id, secretChecksum string) S
	AfterEnsure        func(ctx context.Context, c *Context, obj T, id string) error
	AfterDelete        func(ctx context.Context, c *Context, obj T) error
}

// Reconciler returns the reconciler of the resource kind.
func (c *Controller[T, S]) Reconciler(options zabbixsync.Options) *zabbixsync.Reconciler[T, S] {
	return &zabbixsync.Reconciler[T, S]{
		Client:                 options.Client,
		Name:                   c.Name,
		Description:            c.Kind.Description,
		Finalizer:              c.Finalizer,
		NewObject:              c.NewObject,
		NewList:                c.NewList,
		DefaultResyncPeriod:    options.DefaultResyncPeriod,
		MaxConcurrentInstances: options.MaxConcurrentInstances,
		ResyncJitter:           options.ResyncJitter,
		Validate:               c.Validate,
		InstanceGone: func(ctx context.Context, obj T, key client.ObjectKey) error {
			if c.AfterDelete == nil {
				return nil
			}
			instance := &zabbixv1.ZabbixInstance{}
			instance.Name, instance.Namespace = key.Name, key.Namespace
			return c.AfterDelete(ctx, &Context{
				Reader: options.Client, Client: options.Client,
				Resolver: &Resolver{Reader: options.Client, Instance: instance},
			}, obj)
		},
		NewHandler: func(instance *zabbixv1.ZabbixInstance, apiURL, token string) (zabbixsync.Handler[T, S], error) {
			newCaller := options.NewCaller
			if newCaller == nil {
				newCaller = zabbixsync.NewCaller
			}
			caller, err := newCaller(apiURL, token)
			if err != nil {
				return nil, err
			}
			return &Handler[T, S]{
				Kind: c.Kind,
				API:  NewAPI(caller, c.Kind),
				Context: Context{
					Caller:            caller,
					Resolver:          &Resolver{Reader: options.Client, Instance: instance},
					Reader:            options.Client,
					Client:            options.Client,
					OperatorNamespace: options.OperatorNamespace,
					ChecksumKey:       token,
				},
				Desired:            c.Desired,
				Name:               c.ObjectName,
				ID:                 c.ID,
				LastSecretChecksum: c.LastSecretChecksum,
				Observed:           c.Observed,
				AfterEnsure:        c.AfterEnsure,
				AfterDelete:        c.AfterDelete,
			}, nil
		},
		Watches: func(b *builder.Builder) *builder.Builder {
			for _, watch := range c.Watches {
				var mapFunc handler.MapFunc
				if _, ok := watch.Object.(*corev1.Secret); ok {
					mapFunc = EnqueueSecretReferencing(options.Client, c.NewList, watch.Name, options.OperatorNamespace)
				} else {
					mapFunc = EnqueueReferencing(options.Client, c.NewList, watch.Name)
				}
				b = b.Watches(watch.Object, handler.EnqueueRequestsFromMapFunc(mapFunc))
			}
			for _, owned := range c.Owns {
				b = b.Owns(owned)
			}
			return b
		},
	}
}

// SetupWithManager registers the field indexes and the controller with the manager.
func (c *Controller[T, S]) SetupWithManager(mgr ctrl.Manager, options zabbixsync.Options) error {
	ctx := context.Background()
	for _, watch := range c.Watches {
		if err := mgr.GetFieldIndexer().IndexField(ctx, c.NewObject(), watch.Name, watch.Extract); err != nil {
			return err
		}
	}
	return c.Reconciler(options).SetupWithManager(mgr)
}
