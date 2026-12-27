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
	"context"
	"fmt"

	"sigs.k8s.io/controller-runtime/pkg/log"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
)

// GroupObject is a host group or template group resource.
type GroupObject interface {
	Object[zabbixv1.ZabbixGroupTargetStatus]
	GetGroupSpec() *zabbixv1.ZabbixGroupSpec
}

// NewGroupHandler returns a Reconciler.NewHandler for host groups or template groups.
// newAPI overrides the Zabbix API client, e.g. in tests; nil uses JSON-RPC calls of the given kind.
func NewGroupHandler[T GroupObject](
	kind Kind,
	newAPI func(apiURL, token string) (API, error),
) func(instance *zabbixv1.ZabbixInstance, apiURL, token string) (Handler[T, zabbixv1.ZabbixGroupTargetStatus], error) {
	return func(_ *zabbixv1.ZabbixInstance, apiURL, token string) (Handler[T, zabbixv1.ZabbixGroupTargetStatus], error) {
		if newAPI == nil {
			caller, err := NewCaller(apiURL, token)
			if err != nil {
				return nil, err
			}
			return &groupHandler[T]{api: NewAPI(caller, kind), description: kind.Description}, nil
		}
		api, err := newAPI(apiURL, token)
		if err != nil {
			return nil, err
		}
		return &groupHandler[T]{api: api, description: kind.Description}, nil
	}
}

// groupHandler identifies groups by UUID and manages their names.
type groupHandler[T GroupObject] struct {
	api         API
	description string
}

// Ensure creates or renames the group.
func (h *groupHandler[T]) Ensure(
	ctx context.Context,
	obj T,
	target zabbixv1.ZabbixGroupTargetStatus,
) (zabbixv1.ZabbixGroupTargetStatus, error) {
	spec := obj.GetGroupSpec()
	group, err := h.find(ctx, spec.UUID, target.GroupID)
	if err != nil {
		return target, fmt.Errorf("get %s: %w", h.description, err)
	}
	logger := log.FromContext(ctx)
	switch {
	case group == nil:
		groupID, err := h.api.Create(ctx, spec.Name, spec.UUID)
		if err != nil {
			return target, fmt.Errorf("create %s %q: %w", h.description, spec.Name, err)
		}
		target.GroupID = groupID
		if group, err = h.api.Get(ctx, groupID); err != nil {
			return target, fmt.Errorf("verify created %s %q: %w", h.description, groupID, err)
		}
		if group == nil {
			return target, fmt.Errorf("created %s %q could not be confirmed", h.description, groupID)
		}
		logger.Info("Created Zabbix "+h.description, "name", group.Name, "uuid", group.UUID, "groupID", group.GroupID)
	case group.UUID != spec.UUID:
		return target, fmt.Errorf("%s UUID is immutable: Zabbix has %q, spec requests %q", h.description, group.UUID, spec.UUID)
	case group.Name != spec.Name:
		if err := h.api.Rename(ctx, group.GroupID, spec.Name); err != nil {
			return target, fmt.Errorf("rename %s %q: %w", h.description, group.GroupID, err)
		}
		logger.Info("Renamed Zabbix "+h.description,
			"previousName", group.Name, "name", spec.Name, "uuid", group.UUID, "groupID", group.GroupID)
		group.Name = spec.Name
	}

	target.GroupID = group.GroupID
	target.UUID = group.UUID
	target.Flags = group.Flags
	return target, nil
}

// Delete deletes the group and confirms that it is gone.
func (h *groupHandler[T]) Delete(ctx context.Context, obj T, target zabbixv1.ZabbixGroupTargetStatus) error {
	group, err := h.find(ctx, obj.GetGroupSpec().UUID, target.GroupID)
	if err != nil {
		return fmt.Errorf("get %s before delete: %w", h.description, err)
	}
	if group == nil {
		return nil
	}
	if err := h.api.Delete(ctx, group.GroupID); err != nil {
		return fmt.Errorf("delete %s %q: %w", h.description, group.GroupID, err)
	}
	log.FromContext(ctx).Info("Deleted Zabbix "+h.description, "name", group.Name, "uuid", group.UUID, "groupID", group.GroupID)
	remaining, err := h.api.Get(ctx, group.GroupID)
	if err != nil {
		return fmt.Errorf("confirm deletion of %s %q: %w", h.description, group.GroupID, err)
	}
	if remaining != nil {
		return fmt.Errorf("%s %q still exists after delete", h.description, group.GroupID)
	}
	return nil
}

// find looks the group up by its last known ID and falls back to the UUID,
// which survives renames, so a lost ID never leads to a duplicate group.
func (h *groupHandler[T]) find(ctx context.Context, uuid, groupID string) (*Group, error) {
	if groupID != "" {
		group, err := h.api.Get(ctx, groupID)
		if err != nil || group != nil {
			return group, err
		}
	}
	return h.api.GetByUUID(ctx, uuid)
}
