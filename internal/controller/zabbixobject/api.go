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

// Package zabbixobject synchronizes Zabbix objects that are managed through the create, get,
// update and delete methods of a Zabbix API namespace, such as roles, users and actions.
package zabbixobject

import (
	"context"
	"fmt"
	"maps"

	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixsync"
)

// Common Zabbix API property names and values.
const (
	// Extend requests all properties of an object or of its child objects in get methods.
	Extend = "extend"
	// NameProperty is the name property of most Zabbix objects.
	NameProperty = "name"
	// MacroProperty is the macro property of most Zabbix objects.
	MacroProperty = "macro"
	// ValueProperty is the value property of conditions, tags and parameters.
	ValueProperty       = "value"
	OutputProperty      = "output"
	FilterProperty      = "filter"
	RoleIDProperty      = "roleid"
	StatusProperty      = "status"
	DescriptionProperty = "description"
	UserIDProperty      = "userid"
	HostIDProperty      = "hostid"
)

// Object holds the properties of a Zabbix object as decoded from JSON, or the parameters of a
// create or update call.
type Object map[string]any

// Kind describes the Zabbix API of an object type.
type Kind struct {
	// Method is the Zabbix API namespace, e.g. "role".
	Method string
	// Description is the object type used in messages, e.g. "role".
	Description string
	// IDField is the ID property, e.g. "roleid". Create, update and delete return the IDs as
	// IDField + "s".
	IDField string
	// NameField is the unique name property, e.g. "name" or "username".
	NameField string
	// GetParams are added to every get call, e.g. selectRules.
	GetParams map[string]any
}

// API manages one object type in a Zabbix instance.
type API interface {
	// Get returns the object with the given ID, or nil if it does not exist.
	Get(ctx context.Context, id string) (Object, error)
	// GetByName returns the object with the given name, or nil if it does not exist.
	GetByName(ctx context.Context, name string) (Object, error)
	// Create creates an object and returns its ID.
	Create(ctx context.Context, params Object) (string, error)
	// Update writes params to the object whose ID is set in params.
	Update(ctx context.Context, params Object) error
	// Delete deletes an object.
	Delete(ctx context.Context, id string) error
}

// NewAPI returns the API of an object type using JSON-RPC calls.
func NewAPI(caller zabbixsync.Caller, kind Kind) API {
	return &jsonRPCAPI{caller: caller, kind: kind}
}

type jsonRPCAPI struct {
	caller zabbixsync.Caller
	kind   Kind
}

func (a *jsonRPCAPI) Get(ctx context.Context, id string) (Object, error) {
	return a.get(ctx, map[string]any{a.kind.IDField + "s": []string{id}})
}

func (a *jsonRPCAPI) GetByName(ctx context.Context, name string) (Object, error) {
	return a.get(ctx, map[string]any{"filter": map[string]any{a.kind.NameField: []string{name}}})
}

func (a *jsonRPCAPI) get(ctx context.Context, params map[string]any) (Object, error) {
	params[OutputProperty] = Extend
	maps.Copy(params, a.kind.GetParams)
	var objects []Object
	if err := a.caller.Call(ctx, a.kind.Method+".get", params, &objects); err != nil {
		return nil, err
	}
	switch len(objects) {
	case 0:
		return nil, nil
	case 1:
		return objects[0], nil
	default:
		return nil, fmt.Errorf("lookup matched %d %ss, expected at most one", len(objects), a.kind.Description)
	}
}

func (a *jsonRPCAPI) Create(ctx context.Context, params Object) (string, error) {
	ids, err := a.call(ctx, "create", []Object{params})
	if err != nil {
		return "", err
	}
	if len(ids) != 1 || ids[0] == "" {
		return "", fmt.Errorf("create returned %d %s IDs, expected one", len(ids), a.kind.Description)
	}
	return ids[0], nil
}

func (a *jsonRPCAPI) Update(ctx context.Context, params Object) error {
	_, err := a.call(ctx, "update", []Object{params})
	return err
}

func (a *jsonRPCAPI) Delete(ctx context.Context, id string) error {
	_, err := a.call(ctx, "delete", []string{id})
	return err
}

func (a *jsonRPCAPI) call(ctx context.Context, operation string, params any) ([]string, error) {
	var result map[string][]any
	if err := a.caller.Call(ctx, a.kind.Method+"."+operation, params, &result); err != nil {
		return nil, err
	}
	raw := result[a.kind.IDField+"s"]
	ids := make([]string, 0, len(raw))
	for _, id := range raw {
		ids = append(ids, String(id))
	}
	return ids, nil
}
