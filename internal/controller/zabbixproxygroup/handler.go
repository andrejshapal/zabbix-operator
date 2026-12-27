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

package zabbixproxygroup

import (
	"cmp"
	"context"
	"fmt"

	"sigs.k8s.io/controller-runtime/pkg/log"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
)

// Zabbix defaults of optional proxy group properties.
const (
	defaultFailoverDelay = "1m"
	defaultMinOnline     = "1"
)

// handler identifies proxy groups by ID, falling back to the unique name, and manages all writable properties.
type handler struct {
	api API
}

// desired returns the normalized proxy group requested by the spec.
func desired(spec *zabbixv1.ZabbixProxyGroupSpec) ProxyGroup {
	return ProxyGroup{
		Name:          spec.Name,
		Description:   spec.Description,
		FailoverDelay: cmp.Or(spec.FailoverDelay, defaultFailoverDelay),
		MinOnline:     cmp.Or(spec.MinOnline, defaultMinOnline),
	}
}

// changedFields lists the managed properties that differ between Zabbix and the desired state.
func changedFields(current, want ProxyGroup) []string {
	var changed []string
	if current.Name != want.Name {
		changed = append(changed, "name")
	}
	if current.Description != want.Description {
		changed = append(changed, "description")
	}
	if current.FailoverDelay != want.FailoverDelay {
		changed = append(changed, "failover_delay")
	}
	if current.MinOnline != want.MinOnline {
		changed = append(changed, "min_online")
	}
	return changed
}

// Ensure creates or updates the proxy group.
func (h *handler) Ensure(
	ctx context.Context,
	obj *zabbixv1.ZabbixProxyGroup,
	target zabbixv1.ZabbixGroupTargetStatus,
) (zabbixv1.ZabbixGroupTargetStatus, error) {
	want := desired(&obj.Spec)
	group, err := h.find(ctx, want.Name, target.GroupID)
	if err != nil {
		return target, fmt.Errorf("get proxy group: %w", err)
	}
	logger := log.FromContext(ctx)
	if group == nil {
		groupID, err := h.api.Create(ctx, want)
		if err != nil {
			return target, fmt.Errorf("create proxy group %q: %w", want.Name, err)
		}
		if group, err = h.api.Get(ctx, groupID); err != nil {
			return target, fmt.Errorf("verify created proxy group %q: %w", groupID, err)
		}
		if group == nil {
			return target, fmt.Errorf("created proxy group %q could not be confirmed", groupID)
		}
		logger.Info("Created Zabbix proxy group", "name", group.Name, "proxyGroupID", group.ProxyGroupID)
	} else if changed := changedFields(*group, want); len(changed) > 0 {
		want.ProxyGroupID = group.ProxyGroupID
		if err := h.api.Update(ctx, want); err != nil {
			return target, fmt.Errorf("update proxy group %q: %w", group.ProxyGroupID, err)
		}
		logger.Info("Updated Zabbix proxy group", "name", want.Name, "proxyGroupID", group.ProxyGroupID, "fields", changed)
	}

	target.GroupID = group.ProxyGroupID
	target.State = group.State
	return target, nil
}

// Delete deletes the proxy group and confirms that it is gone.
func (h *handler) Delete(ctx context.Context, obj *zabbixv1.ZabbixProxyGroup, target zabbixv1.ZabbixGroupTargetStatus) error {
	group, err := h.find(ctx, obj.Spec.Name, target.GroupID)
	if err != nil {
		return fmt.Errorf("get proxy group before delete: %w", err)
	}
	if group == nil {
		return nil
	}
	if err := h.api.Delete(ctx, group.ProxyGroupID); err != nil {
		return fmt.Errorf("delete proxy group %q: %w", group.ProxyGroupID, err)
	}
	log.FromContext(ctx).Info("Deleted Zabbix proxy group", "name", group.Name, "proxyGroupID", group.ProxyGroupID)
	remaining, err := h.api.Get(ctx, group.ProxyGroupID)
	if err != nil {
		return fmt.Errorf("confirm deletion of proxy group %q: %w", group.ProxyGroupID, err)
	}
	if remaining != nil {
		return fmt.Errorf("proxy group %q still exists after delete", group.ProxyGroupID)
	}
	return nil
}

// find looks the proxy group up by its last known ID and falls back to the name, which Zabbix keeps unique.
// Proxy groups have no UUID, so a group renamed while its ID was lost cannot be found.
func (h *handler) find(ctx context.Context, name, proxyGroupID string) (*ProxyGroup, error) {
	if proxyGroupID != "" {
		group, err := h.api.Get(ctx, proxyGroupID)
		if err != nil || group != nil {
			return group, err
		}
	}
	return h.api.GetByName(ctx, name)
}
