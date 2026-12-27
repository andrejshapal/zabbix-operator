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

package zabbixtemplate

import (
	"context"
	"fmt"

	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixexport"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixsync"
)

// Template identifies a template read from Zabbix.
//
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/template/object
type Template struct {
	TemplateID string `json:"templateid"`
	UUID       string `json:"uuid"`
	Host       string `json:"host"`
}

// API manages templates in a Zabbix instance. Templates are written with configuration.import,
// which manages the template and all its entities (items, discovery rules, triggers, graphs, web
// scenarios, dashboards and value maps) from a Zabbix export document.
type API interface {
	// Import imports the JSON export document.
	Import(ctx context.Context, source []byte) error
	// Export returns the JSON export document of the template.
	Export(ctx context.Context, templateID string) ([]byte, error)
	// Get returns the template with the given ID, or nil if it does not exist.
	Get(ctx context.Context, templateID string) (*Template, error)
	// GetByUUID returns the template with the given UUID, or nil if it does not exist.
	GetByUUID(ctx context.Context, uuid string) (*Template, error)
	// GetByHost returns the template with the given technical name, or nil if it does not exist.
	GetByHost(ctx context.Context, host string) (*Template, error)
	// Delete deletes a template.
	Delete(ctx context.Context, templateID string) error
}

// keyTemplates is the property of Zabbix exports that holds templates.
const keyTemplates = "templates"

// importRules creates, updates and deletes everything the document describes. Template groups
// and host groups are managed by their own resources; the document only refers to them by name.
var importRules = map[string]any{
	keyTemplates:         map[string]bool{zabbixexport.RuleCreate: true, zabbixexport.RuleUpdate: true},
	"templateLinkage":    map[string]bool{zabbixexport.RuleCreate: true, zabbixexport.RuleDelete: true},
	"items":              zabbixexport.CreateUpdateDelete,
	"discoveryRules":     zabbixexport.CreateUpdateDelete,
	"triggers":           zabbixexport.CreateUpdateDelete,
	"graphs":             zabbixexport.CreateUpdateDelete,
	"httptests":          zabbixexport.CreateUpdateDelete,
	"templateDashboards": zabbixexport.CreateUpdateDelete,
	"valueMaps":          zabbixexport.CreateUpdateDelete,
}

// NewAPI returns the template API using JSON-RPC calls.
func NewAPI(caller zabbixsync.Caller) API {
	return &jsonRPCAPI{caller: caller}
}

type jsonRPCAPI struct {
	caller zabbixsync.Caller
}

func (a *jsonRPCAPI) Import(ctx context.Context, source []byte) error {
	return zabbixexport.Import(ctx, a.caller, importRules, source)
}

func (a *jsonRPCAPI) Export(ctx context.Context, templateID string) ([]byte, error) {
	return zabbixexport.Export(ctx, a.caller, map[string]any{"templates": []string{templateID}})
}

func (a *jsonRPCAPI) Get(ctx context.Context, templateID string) (*Template, error) {
	return a.get(ctx, map[string]any{"templateids": []string{templateID}})
}

func (a *jsonRPCAPI) GetByUUID(ctx context.Context, uuid string) (*Template, error) {
	return a.get(ctx, map[string]any{"filter": map[string]any{"uuid": uuid}})
}

func (a *jsonRPCAPI) GetByHost(ctx context.Context, host string) (*Template, error) {
	return a.get(ctx, map[string]any{"filter": map[string]any{"host": host}})
}

func (a *jsonRPCAPI) get(ctx context.Context, params map[string]any) (*Template, error) {
	params["output"] = []string{"templateid", "uuid", "host"}
	var templates []Template
	if err := a.caller.Call(ctx, "template.get", params, &templates); err != nil {
		return nil, err
	}
	switch len(templates) {
	case 0:
		return nil, nil
	case 1:
		return &templates[0], nil
	default:
		return nil, fmt.Errorf("lookup matched %d templates, expected at most one", len(templates))
	}
}

func (a *jsonRPCAPI) Delete(ctx context.Context, templateID string) error {
	var result struct {
		IDs []string `json:"templateids"`
	}
	return a.caller.Call(ctx, "template.delete", []string{templateID}, &result)
}
