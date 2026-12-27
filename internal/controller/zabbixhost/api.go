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

package zabbixhost

import (
	"context"
	"fmt"

	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixexport"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixsync"
)

// Host identifies a host read from Zabbix and holds its encryption properties, which are not
// part of Zabbix exports.
//
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/host/object
type Host struct {
	HostID     string `json:"hostid"`
	Host       string `json:"host"`
	TLSConnect string `json:"tls_connect"`
	TLSAccept  string `json:"tls_accept"`
	TLSIssuer  string `json:"tls_issuer"`
	TLSSubject string `json:"tls_subject"`
}

// API manages hosts in a Zabbix instance. Hosts are written with configuration.import, which
// manages the host and all its entities (interfaces, items, discovery rules, triggers, graphs,
// web scenarios and value maps) from a Zabbix export document. Properties that are not part of
// exports, such as encryption, are written with host.update.
type API interface {
	// Import imports the JSON export document.
	Import(ctx context.Context, source []byte) error
	// Export returns the JSON export document of the host.
	Export(ctx context.Context, hostID string) ([]byte, error)
	// Get returns the host with the given ID, or nil if it does not exist.
	Get(ctx context.Context, hostID string) (*Host, error)
	// GetByHost returns the host with the given technical name, or nil if it does not exist.
	GetByHost(ctx context.Context, host string) (*Host, error)
	// Update updates the given properties of a host. params must include the hostid.
	Update(ctx context.Context, params map[string]any) error
	// Delete deletes a host.
	Delete(ctx context.Context, hostID string) error
}

// Properties of Zabbix exports and API objects.
const (
	keyHosts = "hosts"
	keyHost  = "host"
)

// importRules creates, updates and deletes everything the document describes. Host groups,
// templates, proxies and proxy groups are managed by their own resources; the document only
// refers to them by name.
var importRules = map[string]any{
	keyHosts:          map[string]bool{zabbixexport.RuleCreate: true, zabbixexport.RuleUpdate: true},
	"templateLinkage": map[string]bool{zabbixexport.RuleCreate: true, zabbixexport.RuleDelete: true},
	"items":           zabbixexport.CreateUpdateDelete,
	"discoveryRules":  zabbixexport.CreateUpdateDelete,
	"triggers":        zabbixexport.CreateUpdateDelete,
	"graphs":          zabbixexport.CreateUpdateDelete,
	"httptests":       zabbixexport.CreateUpdateDelete,
	"valueMaps":       zabbixexport.CreateUpdateDelete,
}

// NewAPI returns the host API using JSON-RPC calls.
func NewAPI(caller zabbixsync.Caller) API {
	return &jsonRPCAPI{caller: caller}
}

type jsonRPCAPI struct {
	caller zabbixsync.Caller
}

func (a *jsonRPCAPI) Import(ctx context.Context, source []byte) error {
	return zabbixexport.Import(ctx, a.caller, importRules, source)
}

func (a *jsonRPCAPI) Export(ctx context.Context, hostID string) ([]byte, error) {
	return zabbixexport.Export(ctx, a.caller, map[string]any{keyHosts: []string{hostID}})
}

func (a *jsonRPCAPI) Get(ctx context.Context, hostID string) (*Host, error) {
	return a.get(ctx, map[string]any{"hostids": []string{hostID}})
}

func (a *jsonRPCAPI) GetByHost(ctx context.Context, host string) (*Host, error) {
	return a.get(ctx, map[string]any{"filter": map[string]any{keyHost: host}})
}

func (a *jsonRPCAPI) get(ctx context.Context, params map[string]any) (*Host, error) {
	params["output"] = []string{"hostid", "host", "tls_connect", "tls_accept", "tls_issuer", "tls_subject"}
	var hosts []Host
	if err := a.caller.Call(ctx, "host.get", params, &hosts); err != nil {
		return nil, err
	}
	switch len(hosts) {
	case 0:
		return nil, nil
	case 1:
		return &hosts[0], nil
	default:
		return nil, fmt.Errorf("lookup matched %d hosts, expected at most one", len(hosts))
	}
}

func (a *jsonRPCAPI) Update(ctx context.Context, params map[string]any) error {
	var result struct {
		IDs []string `json:"hostids"`
	}
	return a.caller.Call(ctx, "host.update", params, &result)
}

func (a *jsonRPCAPI) Delete(ctx context.Context, hostID string) error {
	var result struct {
		IDs []string `json:"hostids"`
	}
	return a.caller.Call(ctx, "host.delete", []string{hostID}, &result)
}
