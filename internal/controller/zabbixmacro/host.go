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

package zabbixmacro

import (
	"context"
	"encoding/json"

	"sigs.k8s.io/controller-runtime/pkg/client"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
)

// Properties of host macros in the Zabbix API.
const (
	FieldHostMacroID = "hostmacroid"
	FieldAutomatic   = "automatic"
	// AutomaticManual is the automatic value of macros that are not managed by low-level discovery.
	AutomaticManual = "0"
)

// ObservedHostMacro is a macro of a host, host prototype or template read from Zabbix.
type ObservedHostMacro struct {
	Observed
	HostMacroID string `json:"hostmacroid"`
	// Automatic is 1 for macros created by low-level discovery. Zabbix returns it for host macros only.
	Automatic string `json:"automatic,omitempty"`
	// Config is the Host Wizard configuration. Zabbix returns it for template macros only.
	Config json.RawMessage `json:"config,omitempty"`
}

// DesiredHostMacro is a resolved macro of a host, host prototype or template.
type DesiredHostMacro struct {
	*Desired
	// Config is the Host Wizard configuration; nil for macros of hosts and host prototypes.
	Config *Config
}

// ResolveHostMacro resolves a macro of a host, host prototype or template, see Resolve. withConfig
// manages the Host Wizard configuration, which Zabbix supports for template macros only.
func ResolveHostMacro(
	ctx context.Context, reader client.Reader, namespace, checksumKey string, macro *zabbixv1.ZabbixHostMacro,
	withConfig bool,
) (*DesiredHostMacro, error) {
	desired, err := Resolve(ctx, reader, namespace, checksumKey, &macro.ZabbixMacro)
	if err != nil {
		return nil, err
	}
	hostMacro := &DesiredHostMacro{Desired: desired}
	if withConfig {
		config := DesiredConfig(macro.Config)
		hostMacro.Config = &config
	}
	return hostMacro, nil
}

// ChangedFields lists the properties of the observed host macro that differ from the desired macro,
// see Desired.ChangedFields. Discovered macros are converted to manual macros.
func (d *DesiredHostMacro) ChangedFields(observed ObservedHostMacro, lastChecksum string) ([]string, error) {
	changed := d.Desired.ChangedFields(observed.Observed, lastChecksum)
	if observed.Automatic != "" && observed.Automatic != AutomaticManual {
		changed = append(changed, FieldAutomatic)
	}
	if d.Config != nil {
		config, err := ParseConfig(observed.Config)
		if err != nil {
			return nil, err
		}
		if !d.Config.Equal(config) {
			changed = append(changed, FieldConfig)
		}
	}
	return changed, nil
}

// Params returns all writable properties of the host macro, see Desired.Params. includeAutomatic
// converts a discovered macro to a manual macro; Zabbix accepts it on host macro updates only.
func (d *DesiredHostMacro) Params(includeAutomatic bool) map[string]any {
	params := d.Desired.Params()
	if includeAutomatic {
		params[FieldAutomatic] = AutomaticManual
	}
	if d.Config != nil {
		params[FieldConfig] = d.Config.Params()
	}
	return params
}
