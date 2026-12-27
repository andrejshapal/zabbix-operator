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
	"maps"

	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixmacro"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixsync"
)

// GlobalMacro is a global macro read from Zabbix.
//
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/usermacro/object#global-macro
type GlobalMacro struct {
	GlobalMacroID string `json:"globalmacroid"`
	zabbixmacro.Observed
}

// API manages global macros in a Zabbix instance.
type API interface {
	// Get returns the global macro with the given ID, or nil if it does not exist.
	Get(ctx context.Context, globalMacroID string) (*GlobalMacro, error)
	// List returns the global macros whose name starts with the given macro name, e.g. all
	// contexts of {$MACRO} for the name MACRO.
	List(ctx context.Context, name string) ([]GlobalMacro, error)
	// Create creates a global macro and returns its ID.
	Create(ctx context.Context, params map[string]any) (string, error)
	// Update writes the given properties of a global macro.
	Update(ctx context.Context, globalMacroID string, params map[string]any) error
	// Delete deletes a global macro.
	Delete(ctx context.Context, globalMacroID string) error
}

const fieldGlobalMacroID = "globalmacroid"

var globalMacroOutput = []string{
	fieldGlobalMacroID, zabbixmacro.FieldMacro, zabbixmacro.FieldType, zabbixmacro.FieldValue, zabbixmacro.FieldDescription,
}

// NewAPI returns the global macro API using JSON-RPC calls.
func NewAPI(caller zabbixsync.Caller) API {
	return &jsonRPCAPI{caller: caller}
}

type jsonRPCAPI struct {
	caller zabbixsync.Caller
}

type globalMacroIDs struct {
	IDs []string `json:"globalmacroids"`
}

func (a *jsonRPCAPI) Get(ctx context.Context, globalMacroID string) (*GlobalMacro, error) {
	macros, err := a.get(ctx, map[string]any{"globalmacroids": []string{globalMacroID}})
	if err != nil {
		return nil, err
	}
	switch len(macros) {
	case 0:
		return nil, nil
	case 1:
		return &macros[0], nil
	default:
		return nil, fmt.Errorf("lookup matched %d global macros, expected at most one", len(macros))
	}
}

func (a *jsonRPCAPI) List(ctx context.Context, name string) ([]GlobalMacro, error) {
	// The search narrows the result; callers compare the parsed macros.
	return a.get(ctx, map[string]any{
		"search":      map[string]any{zabbixmacro.FieldMacro: "{$" + name},
		"startSearch": true,
	})
}

func (a *jsonRPCAPI) get(ctx context.Context, params map[string]any) ([]GlobalMacro, error) {
	params["globalmacro"] = true
	params["output"] = globalMacroOutput
	var macros []GlobalMacro
	if err := a.caller.Call(ctx, "usermacro.get", params, &macros); err != nil {
		return nil, err
	}
	return macros, nil
}

func (a *jsonRPCAPI) Create(ctx context.Context, params map[string]any) (string, error) {
	var result globalMacroIDs
	if err := a.caller.Call(ctx, "usermacro.createglobal", []map[string]any{params}, &result); err != nil {
		return "", err
	}
	if len(result.IDs) != 1 || result.IDs[0] == "" {
		return "", fmt.Errorf("create returned %d global macro IDs, expected one", len(result.IDs))
	}
	return result.IDs[0], nil
}

func (a *jsonRPCAPI) Update(ctx context.Context, globalMacroID string, params map[string]any) error {
	params = maps.Clone(params)
	params[fieldGlobalMacroID] = globalMacroID
	var result globalMacroIDs
	return a.caller.Call(ctx, "usermacro.updateglobal", []map[string]any{params}, &result)
}

func (a *jsonRPCAPI) Delete(ctx context.Context, globalMacroID string) error {
	var result globalMacroIDs
	return a.caller.Call(ctx, "usermacro.deleteglobal", []string{globalMacroID}, &result)
}
