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
	"context"
	"fmt"

	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixsync"
)

// ProxyGroup is a Zabbix proxy group.
//
// https://www.zabbix.com/documentation/current/en/manual/api/reference/proxygroup/object
type ProxyGroup struct {
	ProxyGroupID  string `json:"proxy_groupid,omitempty"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	FailoverDelay string `json:"failover_delay"`
	MinOnline     string `json:"min_online"`
	// State is read-only and never sent to Zabbix.
	State string `json:"state,omitempty"`
}

// API manages proxy groups in a Zabbix instance.
type API interface {
	// Get returns the proxy group with the given ID, or nil if it does not exist.
	Get(ctx context.Context, proxyGroupID string) (*ProxyGroup, error)
	// GetByName returns the proxy group with the given name, or nil if it does not exist.
	GetByName(ctx context.Context, name string) (*ProxyGroup, error)
	// Create creates a proxy group and returns its ID.
	Create(ctx context.Context, group ProxyGroup) (string, error)
	// Update writes all managed properties of a proxy group.
	Update(ctx context.Context, group ProxyGroup) error
	// Delete deletes a proxy group.
	Delete(ctx context.Context, proxyGroupID string) error
}

var proxyGroupOutput = []string{"proxy_groupid", "name", "description", "failover_delay", "min_online", "state"}

// NewAPI returns the proxy group API using JSON-RPC calls.
func NewAPI(caller zabbixsync.Caller) API {
	return &jsonRPCAPI{caller: caller}
}

type jsonRPCAPI struct {
	caller zabbixsync.Caller
}

type proxyGroupIDs struct {
	IDs []string `json:"proxy_groupids"`
}

func (a *jsonRPCAPI) Get(ctx context.Context, proxyGroupID string) (*ProxyGroup, error) {
	return a.get(ctx, map[string]any{"output": proxyGroupOutput, "proxy_groupids": []string{proxyGroupID}})
}

func (a *jsonRPCAPI) GetByName(ctx context.Context, name string) (*ProxyGroup, error) {
	return a.get(ctx, map[string]any{"output": proxyGroupOutput, "filter": map[string]any{"name": []string{name}}})
}

func (a *jsonRPCAPI) get(ctx context.Context, params map[string]any) (*ProxyGroup, error) {
	var groups []ProxyGroup
	if err := a.caller.Call(ctx, "proxygroup.get", params, &groups); err != nil {
		return nil, err
	}
	switch len(groups) {
	case 0:
		return nil, nil
	case 1:
		return &groups[0], nil
	default:
		return nil, fmt.Errorf("lookup matched %d proxy groups, expected at most one", len(groups))
	}
}

func (a *jsonRPCAPI) Create(ctx context.Context, group ProxyGroup) (string, error) {
	group.ProxyGroupID, group.State = "", ""
	var result proxyGroupIDs
	if err := a.caller.Call(ctx, "proxygroup.create", []ProxyGroup{group}, &result); err != nil {
		return "", err
	}
	if len(result.IDs) != 1 || result.IDs[0] == "" {
		return "", fmt.Errorf("create returned %d proxy group IDs, expected one", len(result.IDs))
	}
	return result.IDs[0], nil
}

func (a *jsonRPCAPI) Update(ctx context.Context, group ProxyGroup) error {
	group.State = ""
	var result proxyGroupIDs
	return a.caller.Call(ctx, "proxygroup.update", []ProxyGroup{group}, &result)
}

func (a *jsonRPCAPI) Delete(ctx context.Context, proxyGroupID string) error {
	var result proxyGroupIDs
	return a.caller.Call(ctx, "proxygroup.delete", []string{proxyGroupID}, &result)
}
