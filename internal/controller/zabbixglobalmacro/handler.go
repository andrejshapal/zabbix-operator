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

package zabbixglobalmacro

import (
	"context"
	"fmt"

	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixmacro"
)

// globalMacroHandler identifies global macros by ID, falling back to the macro name and context,
// which Zabbix keeps unique, and manages all writable properties.
type globalMacroHandler struct {
	api API
	// reader reads the Secrets referenced by valueFrom.
	reader            client.Reader
	operatorNamespace string
	// checksumKey keys the checksums of secret values; the API token of the operator in the instance.
	checksumKey string
}

// Ensure creates or updates the global macro.
func (h *globalMacroHandler) Ensure(
	ctx context.Context,
	obj *zabbixv1.ZabbixGlobalMacro,
	target zabbixv1.ZabbixGlobalMacroTargetStatus,
) (zabbixv1.ZabbixGlobalMacroTargetStatus, error) {
	desired, err := zabbixmacro.Resolve(ctx, h.reader, h.operatorNamespace, h.checksumKey, &obj.Spec.ZabbixMacro)
	if err != nil {
		return target, err
	}
	macro, err := h.find(ctx, desired.Name, target.GlobalMacroID)
	if err != nil {
		return target, fmt.Errorf("get global macro: %w", err)
	}
	logger := log.FromContext(ctx)
	if macro == nil {
		globalMacroID, err := h.api.Create(ctx, desired.Params())
		if err != nil {
			return target, fmt.Errorf("create global macro %s: %w", desired.Macro, err)
		}
		target.GlobalMacroID = globalMacroID
		if macro, err = h.confirm(ctx, globalMacroID, "created"); err != nil {
			return target, err
		}
		logger.Info("Created Zabbix global macro", "macro", desired.Macro, "globalMacroID", globalMacroID)
	} else if changed := desired.ChangedFields(macro.Observed, target.ValueChecksum); len(changed) > 0 {
		globalMacroID := macro.GlobalMacroID
		if err := h.api.Update(ctx, globalMacroID, desired.Params()); err != nil {
			return target, fmt.Errorf("update global macro %q: %w", globalMacroID, err)
		}
		if macro, err = h.confirm(ctx, globalMacroID, "updated"); err != nil {
			return target, err
		}
		logger.Info("Updated Zabbix global macro", "macro", desired.Macro, "globalMacroID", globalMacroID, "fields", changed)
	}
	target.GlobalMacroID = macro.GlobalMacroID
	target.ValueChecksum = desired.Checksum
	return target, nil
}

// confirm reads a global macro back after it was written.
func (h *globalMacroHandler) confirm(ctx context.Context, globalMacroID, action string) (*GlobalMacro, error) {
	macro, err := h.api.Get(ctx, globalMacroID)
	if err != nil {
		return nil, fmt.Errorf("verify %s global macro %q: %w", action, globalMacroID, err)
	}
	if macro == nil {
		return nil, fmt.Errorf("%s global macro %q could not be confirmed", action, globalMacroID)
	}
	return macro, nil
}

// Delete deletes the global macro and confirms that it is gone.
func (h *globalMacroHandler) Delete(
	ctx context.Context, obj *zabbixv1.ZabbixGlobalMacro, target zabbixv1.ZabbixGlobalMacroTargetStatus,
) error {
	// An invalid macro name cannot have been created; only the known ID is looked up then.
	name, _ := zabbixmacro.Parse(obj.Spec.Macro)
	macro, err := h.find(ctx, name, target.GlobalMacroID)
	if err != nil {
		return fmt.Errorf("get global macro before delete: %w", err)
	}
	if macro == nil {
		return nil
	}
	globalMacroID := macro.GlobalMacroID
	if err := h.api.Delete(ctx, globalMacroID); err != nil {
		return fmt.Errorf("delete global macro %q: %w", globalMacroID, err)
	}
	log.FromContext(ctx).Info("Deleted Zabbix global macro", "macro", macro.Macro, "globalMacroID", globalMacroID)
	remaining, err := h.api.Get(ctx, globalMacroID)
	if err != nil {
		return fmt.Errorf("confirm deletion of global macro %q: %w", globalMacroID, err)
	}
	if remaining != nil {
		return fmt.Errorf("global macro %q still exists after delete", globalMacroID)
	}
	return nil
}

// find looks the global macro up by its last known ID and falls back to the macro name and
// context. Equivalent forms of the macro, e.g. quoted and unquoted contexts, match.
func (h *globalMacroHandler) find(ctx context.Context, name zabbixmacro.Name, globalMacroID string) (*GlobalMacro, error) {
	if globalMacroID != "" {
		macro, err := h.api.Get(ctx, globalMacroID)
		if err != nil || macro != nil {
			return macro, err
		}
	}
	if name.Macro == "" {
		return nil, nil
	}
	candidates, err := h.api.List(ctx, name.Macro)
	if err != nil {
		return nil, err
	}
	key := name.Key()
	for i := range candidates {
		if observed, err := zabbixmacro.Parse(candidates[i].Macro); err == nil && observed.Key() == key {
			return &candidates[i], nil
		}
	}
	return nil, nil
}
