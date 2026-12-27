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

package zabbixproxy

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"strconv"

	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixsync"
)

// Proxy holds the properties of a Zabbix proxy as strings, the representation used by the Zabbix API.
//
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/proxy/object
type Proxy map[string]string

// API manages proxies in a Zabbix instance.
type API interface {
	// Get returns the proxy with the given ID, or nil if it does not exist.
	Get(ctx context.Context, proxyID string) (Proxy, error)
	// GetByName returns the proxy with the given name, or nil if it does not exist.
	GetByName(ctx context.Context, name string) (Proxy, error)
	// Create creates a proxy and returns its ID.
	Create(ctx context.Context, proxy Proxy) (string, error)
	// Update writes the given properties of the proxy identified by proxyid.
	Update(ctx context.Context, proxy Proxy) error
	// Delete deletes a proxy.
	Delete(ctx context.Context, proxyID string) error
}

// Read-only proxy properties, which are never sent to Zabbix.
const (
	fieldProxyID       = "proxyid"
	fieldLastAccess    = "lastaccess"
	fieldVersion       = "version"
	fieldCompatibility = "compatibility"
	fieldState         = "state"
)

var proxyOutput = []string{
	fieldProxyID, "name", "proxy_groupid", "local_address", "local_port", "operating_mode", "allowed_addresses",
	"address", "port", "description", "tls_connect", "tls_accept", "tls_issuer", "tls_subject", "custom_timeouts",
	"timeout_zabbix_agent", "timeout_simple_check", "timeout_snmp_agent", "timeout_external_check",
	"timeout_db_monitor", "timeout_http_agent", "timeout_ssh_agent", "timeout_telnet_agent", "timeout_script",
	"timeout_browser", fieldLastAccess, fieldVersion, fieldCompatibility, fieldState,
}

// NewAPI returns the proxy API using JSON-RPC calls.
func NewAPI(caller zabbixsync.Caller) API {
	return &jsonRPCAPI{caller: caller}
}

type jsonRPCAPI struct {
	caller zabbixsync.Caller
}

type proxyIDs struct {
	IDs []string `json:"proxyids"`
}

func (a *jsonRPCAPI) Get(ctx context.Context, proxyID string) (Proxy, error) {
	return a.get(ctx, map[string]any{"output": proxyOutput, "proxyids": []string{proxyID}})
}

func (a *jsonRPCAPI) GetByName(ctx context.Context, name string) (Proxy, error) {
	return a.get(ctx, map[string]any{"output": proxyOutput, "filter": map[string]any{"name": []string{name}}})
}

func (a *jsonRPCAPI) get(ctx context.Context, params map[string]any) (Proxy, error) {
	var proxies []map[string]any
	if err := a.caller.Call(ctx, "proxy.get", params, &proxies); err != nil {
		return nil, err
	}
	switch len(proxies) {
	case 0:
		return nil, nil
	case 1:
		return normalize(proxies[0]), nil
	default:
		return nil, fmt.Errorf("lookup matched %d proxies, expected at most one", len(proxies))
	}
}

func (a *jsonRPCAPI) Create(ctx context.Context, proxy Proxy) (string, error) {
	var result proxyIDs
	if err := a.caller.Call(ctx, "proxy.create", []Proxy{writable(proxy)}, &result); err != nil {
		return "", err
	}
	if len(result.IDs) != 1 || result.IDs[0] == "" {
		return "", fmt.Errorf("create returned %d proxy IDs, expected one", len(result.IDs))
	}
	return result.IDs[0], nil
}

func (a *jsonRPCAPI) Update(ctx context.Context, proxy Proxy) error {
	params := writable(proxy)
	params[fieldProxyID] = proxy[fieldProxyID]
	var result proxyIDs
	return a.caller.Call(ctx, "proxy.update", []Proxy{params}, &result)
}

func (a *jsonRPCAPI) Delete(ctx context.Context, proxyID string) error {
	var result proxyIDs
	return a.caller.Call(ctx, "proxy.delete", []string{proxyID}, &result)
}

// writable returns a copy of proxy without read-only properties.
func writable(proxy Proxy) Proxy {
	params := maps.Clone(proxy)
	for _, field := range []string{fieldProxyID, fieldLastAccess, fieldVersion, fieldCompatibility, fieldState} {
		delete(params, field)
	}
	return params
}

// normalize converts the decoded JSON values of a proxy to strings.
func normalize(raw map[string]any) Proxy {
	proxy := make(Proxy, len(raw))
	for key, value := range raw {
		switch v := value.(type) {
		case nil:
			proxy[key] = ""
		case string:
			proxy[key] = v
		case float64:
			proxy[key] = strconv.FormatFloat(v, 'f', -1, 64)
		case bool:
			proxy[key] = strconv.FormatBool(v)
		default:
			encoded, _ := json.Marshal(v)
			proxy[key] = string(encoded)
		}
	}
	return proxy
}
