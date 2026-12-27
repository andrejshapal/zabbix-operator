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

	"github.com/Deepreo/gozabbix"
	"github.com/andrejshapal/zabbix-operator/internal/zabbixapi"
)

const uuidField = "uuid"

// Group is a Zabbix host group or template group.
//
// https://www.zabbix.com/documentation/current/en/manual/api/reference/hostgroup/object
// https://www.zabbix.com/documentation/current/en/manual/api/reference/templategroup/object
type Group struct {
	GroupID string `json:"groupid,omitempty"`
	Name    string `json:"name,omitempty"`
	// UUID is accepted by Zabbix on create only.
	UUID string `json:"uuid,omitempty"`
	// Flags is returned for host groups only.
	Flags string `json:"flags,omitempty"`
}

// API manages one group type in a Zabbix instance.
type API interface {
	// Get returns the group with the given ID, or nil if it does not exist.
	Get(ctx context.Context, groupID string) (*Group, error)
	// GetByUUID returns the group with the given UUID, or nil if it does not exist.
	GetByUUID(ctx context.Context, uuid string) (*Group, error)
	// Create creates a group and returns its ID.
	Create(ctx context.Context, name, uuid string) (string, error)
	// Rename changes the name of a group.
	Rename(ctx context.Context, groupID, name string) error
	// Delete deletes a group.
	Delete(ctx context.Context, groupID string) error
}

// Caller performs Zabbix JSON-RPC calls. *gozabbix.Client implements it.
type Caller interface {
	Call(ctx context.Context, method string, params, out any) error
}

// NewCaller returns a Zabbix JSON-RPC client authenticated with an API token.
func NewCaller(apiURL, token string) (Caller, error) {
	return zabbixapi.NewClient(apiURL, gozabbix.WithToken(token))
}

// Kind describes the Zabbix API of a group type.
type Kind struct {
	// Method is the Zabbix API namespace, e.g. "hostgroup".
	Method string
	// Description is the group type used in messages, e.g. "host group".
	Description string
	// Output lists the group properties read from Zabbix. Zabbix rejects unknown properties.
	Output []string
}

var (
	// HostGroups is the Zabbix host group API.
	HostGroups = Kind{Method: "hostgroup", Description: "host group", Output: []string{"groupid", "name", uuidField, "flags"}}
	// TemplateGroups is the Zabbix template group API.
	TemplateGroups = Kind{
		Method: "templategroup", Description: "template group", Output: []string{"groupid", "name", uuidField},
	}
)

// NewAPI returns the API of a group type using JSON-RPC calls.
// gozabbix's typed template group lacks the uuid property, so both group types use raw calls.
func NewAPI(caller Caller, kind Kind) API {
	return &jsonRPCAPI{caller: caller, kind: kind}
}

type jsonRPCAPI struct {
	caller Caller
	kind   Kind
}

type groupIDs struct {
	IDs []string `json:"groupids"`
}

func (a *jsonRPCAPI) Get(ctx context.Context, groupID string) (*Group, error) {
	return a.get(ctx, map[string]any{"output": a.kind.Output, "groupids": []string{groupID}})
}

func (a *jsonRPCAPI) GetByUUID(ctx context.Context, uuid string) (*Group, error) {
	return a.get(ctx, map[string]any{"output": a.kind.Output, "filter": map[string]any{uuidField: []string{uuid}}})
}

func (a *jsonRPCAPI) get(ctx context.Context, params map[string]any) (*Group, error) {
	var groups []Group
	if err := a.caller.Call(ctx, a.kind.Method+".get", params, &groups); err != nil {
		return nil, err
	}
	switch len(groups) {
	case 0:
		return nil, nil
	case 1:
		return &groups[0], nil
	default:
		return nil, fmt.Errorf("lookup matched %d groups, expected at most one", len(groups))
	}
}

func (a *jsonRPCAPI) Create(ctx context.Context, name, uuid string) (string, error) {
	var result groupIDs
	if err := a.caller.Call(ctx, a.kind.Method+".create", []Group{{Name: name, UUID: uuid}}, &result); err != nil {
		return "", err
	}
	if len(result.IDs) != 1 || result.IDs[0] == "" {
		return "", fmt.Errorf("create returned %d group IDs, expected one", len(result.IDs))
	}
	return result.IDs[0], nil
}

func (a *jsonRPCAPI) Rename(ctx context.Context, groupID, name string) error {
	var result groupIDs
	return a.caller.Call(ctx, a.kind.Method+".update", []Group{{GroupID: groupID, Name: name}}, &result)
}

func (a *jsonRPCAPI) Delete(ctx context.Context, groupID string) error {
	var result groupIDs
	return a.caller.Call(ctx, a.kind.Method+".delete", []string{groupID}, &result)
}
