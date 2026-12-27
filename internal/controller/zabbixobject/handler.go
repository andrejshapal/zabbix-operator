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
	"fmt"
	"maps"
	"slices"

	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixmacro"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixsync"
)

// Desired is the desired state of a Zabbix object.
type Desired struct {
	// Name is the unique name of the object.
	Name string
	// Params are the managed writable properties, normalized to the representation returned by
	// Zabbix and including defaults, so that any difference is detected.
	Params Object
	// CreateParams are only sent when the object is created, e.g. properties that cannot be changed.
	CreateParams Object
	// Secrets are write-only properties, e.g. passwords. Zabbix does not return them, so they
	// are written when the object is created or SecretChecksum changes.
	Secrets Object
	// Compare optionally replaces Diff to list the properties of Params that differ in observed.
	Compare func(want, observed Object) []string
}

// Context gives the functions of a Handler access to the instance and its dependencies.
type Context struct {
	// Caller calls the Zabbix API of the instance.
	Caller zabbixsync.Caller
	// Resolver resolves references in the instance.
	Resolver *Resolver
	// Reader reads Secrets and referenced resources.
	Reader client.Reader
	// Client writes Kubernetes resources managed alongside the Zabbix object, see AfterEnsure.
	Client client.Client
	// OperatorNamespace is the namespace of referenced Secrets.
	OperatorNamespace string
	// ChecksumKey keys the checksums of secret values.
	ChecksumKey string
}

// SecretValue reads a value from a Secret in the operator namespace.
func (c *Context) SecretValue(ctx context.Context, source *zabbixv1.ZabbixSecretValueSource) (string, error) {
	return zabbixsync.ReadSecretValue(ctx, c.Reader, c.OperatorNamespace, source.SecretKeyRef)
}

// Handler synchronizes one object type with the Zabbix API of an instance. It identifies
// objects by their last known ID, falling back to their unique name.
type Handler[T any, S any] struct {
	Kind Kind
	API  API
	Context
	// Desired returns the desired state of obj, resolving its references and Secrets. Return
	// a zabbixsync.DependencyError when a dependency is not ready.
	Desired func(ctx context.Context, c *Context, obj T) (*Desired, error)
	// Name returns the unique name of obj.
	Name func(obj T) string
	// ID returns the Zabbix ID recorded in target.
	ID func(target S) string
	// LastSecretChecksum returns the checksum of the secrets recorded in target.
	LastSecretChecksum func(target S) string
	// Observed records the ID and secret checksum in target.
	Observed func(target S, id, secretChecksum string) S
	// AfterEnsure optionally reconciles state that depends on the Zabbix object, e.g. objects
	// owned by it, after the object with the given ID matches obj.
	AfterEnsure func(ctx context.Context, c *Context, obj T, id string) error
	// AfterDelete optionally cleans up after the Zabbix object of obj was removed from the instance.
	AfterDelete func(ctx context.Context, c *Context, obj T) error
}

// Ensure creates or updates the Zabbix object of obj.
func (h *Handler[T, S]) Ensure(ctx context.Context, obj T, target S) (S, error) {
	observed, err := h.ensure(ctx, obj, target)
	if err != nil || h.AfterEnsure == nil {
		return observed, err
	}
	if err := h.AfterEnsure(ctx, &h.Context, obj, h.ID(observed)); err != nil {
		return observed, err
	}
	return observed, nil
}

func (h *Handler[T, S]) ensure(ctx context.Context, obj T, target S) (S, error) {
	desired, err := h.Desired(ctx, &h.Context, obj)
	if err != nil {
		return target, err
	}
	secretChecksum := ""
	if len(desired.Secrets) > 0 {
		secretChecksum = zabbixmacro.Checksum(h.ChecksumKey, String(Object{"secrets": desired.Secrets}))
	}
	current, err := h.find(ctx, desired.Name, h.ID(target))
	if err != nil {
		return target, fmt.Errorf("get %s: %w", h.Kind.Description, err)
	}
	logger := log.FromContext(ctx)
	var id string
	if current == nil {
		params := maps.Clone(desired.Params)
		maps.Copy(params, desired.CreateParams)
		maps.Copy(params, desired.Secrets)
		if id, err = h.API.Create(ctx, params); err != nil {
			return target, fmt.Errorf("create %s %q: %w", h.Kind.Description, desired.Name, err)
		}
		if _, err := h.confirm(ctx, id, "created"); err != nil {
			return h.Observed(target, id, secretChecksum), err
		}
		logger.Info("Created Zabbix "+h.Kind.Description, "name", desired.Name, h.Kind.IDField, id)
		return h.Observed(target, id, secretChecksum), nil
	}

	id = String(current[h.Kind.IDField])
	compare := desired.Compare
	if compare == nil {
		compare = Diff
	}
	changed := compare(desired.Params, current)
	writeSecrets := len(desired.Secrets) > 0 && secretChecksum != h.LastSecretChecksum(target)
	if len(changed) == 0 && !writeSecrets {
		return h.Observed(target, id, secretChecksum), nil
	}
	// All managed properties are sent, because Zabbix validates them against each other.
	params := maps.Clone(desired.Params)
	params[h.Kind.IDField] = id
	if writeSecrets {
		maps.Copy(params, desired.Secrets)
		changed = append(changed, slices.Sorted(maps.Keys(desired.Secrets))...)
	}
	if err := h.API.Update(ctx, params); err != nil {
		return target, fmt.Errorf("update %s %q: %w", h.Kind.Description, id, err)
	}
	if _, err := h.confirm(ctx, id, "updated"); err != nil {
		return h.Observed(target, id, secretChecksum), err
	}
	logger.Info("Updated Zabbix "+h.Kind.Description, "name", desired.Name, h.Kind.IDField, id, "fields", changed)
	return h.Observed(target, id, secretChecksum), nil
}

// Delete deletes the Zabbix object of obj and confirms that it is gone.
func (h *Handler[T, S]) Delete(ctx context.Context, obj T, target S) error {
	if err := h.delete(ctx, obj, target); err != nil || h.AfterDelete == nil {
		return err
	}
	return h.AfterDelete(ctx, &h.Context, obj)
}

func (h *Handler[T, S]) delete(ctx context.Context, obj T, target S) error {
	current, err := h.find(ctx, h.Name(obj), h.ID(target))
	if err != nil {
		return fmt.Errorf("get %s before delete: %w", h.Kind.Description, err)
	}
	if current == nil {
		return nil
	}
	id := String(current[h.Kind.IDField])
	if err := h.API.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete %s %q: %w", h.Kind.Description, id, err)
	}
	log.FromContext(ctx).Info("Deleted Zabbix "+h.Kind.Description,
		"name", String(current[h.Kind.NameField]), h.Kind.IDField, id)
	remaining, err := h.API.Get(ctx, id)
	if err != nil {
		return fmt.Errorf("confirm deletion of %s %q: %w", h.Kind.Description, id, err)
	}
	if remaining != nil {
		return fmt.Errorf("%s %q still exists after delete", h.Kind.Description, id)
	}
	return nil
}

func (h *Handler[T, S]) find(ctx context.Context, name, id string) (Object, error) {
	if id != "" {
		object, err := h.API.Get(ctx, id)
		if err != nil || object != nil {
			return object, err
		}
	}
	return h.API.GetByName(ctx, name)
}

func (h *Handler[T, S]) confirm(ctx context.Context, id, action string) (Object, error) {
	object, err := h.API.Get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("verify %s %s %q: %w", action, h.Kind.Description, id, err)
	}
	if object == nil {
		return nil, fmt.Errorf("%s %s %q could not be confirmed", action, h.Kind.Description, id)
	}
	return object, nil
}
