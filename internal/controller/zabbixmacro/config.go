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
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
)

// Zabbix values of the Host Wizard field type of template macros.
const (
	ConfigNoConfig = 0
	ConfigTextbox  = 1
	ConfigList     = 2
	ConfigCheckbox = 3
)

// FieldConfig is the property holding the Host Wizard configuration of a template macro.
const FieldConfig = "config"

var configTypeValues = map[zabbixv1.ZabbixMacroConfigType]int{
	zabbixv1.ZabbixMacroConfigNone:     ConfigNoConfig,
	zabbixv1.ZabbixMacroConfigTextbox:  ConfigTextbox,
	zabbixv1.ZabbixMacroConfigList:     ConfigList,
	zabbixv1.ZabbixMacroConfigCheckbox: ConfigCheckbox,
}

// Config is the normalized Host Wizard configuration of a template macro. Properties that do not
// apply to the field type have their Zabbix defaults.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/usermacro/object#macro-configuration
type Config struct {
	Type int
	// Priority is the position of the field; nil when Zabbix chooses it.
	Priority    *int32
	SectionName string
	Label       string
	Description string
	Required    bool
	Regex       string
	// Options are the {value, text} items of a List field or the single {checked, unchecked}
	// item of a Checkbox field.
	Options []map[string]string
}

// DesiredConfig returns the normalized configuration requested by a spec; nil is NOCONF.
func DesiredConfig(spec *zabbixv1.ZabbixMacroConfig) Config {
	zero := int32(0)
	if spec == nil || spec.Type == "" || spec.Type == zabbixv1.ZabbixMacroConfigNone {
		return Config{Type: ConfigNoConfig, Priority: &zero}
	}
	config := Config{
		Type:        configTypeValues[spec.Type],
		SectionName: spec.SectionName,
		Label:       spec.Label,
		Description: spec.Description,
	}
	if priority, err := strconv.ParseInt(spec.Priority, 10, 32); err == nil {
		p := int32(priority)
		config.Priority = &p
	}
	required := spec.Required == zabbixv1.ZabbixExportBooleanYes
	switch config.Type {
	case ConfigTextbox:
		config.Required = required
		config.Regex = spec.Regex
	case ConfigList:
		config.Required = required
		for _, option := range spec.Options {
			config.Options = append(config.Options, map[string]string{"value": deref(option.Value), "text": option.Text})
		}
	case ConfigCheckbox:
		if len(spec.Options) > 0 {
			config.Options = []map[string]string{{
				"checked":   deref(spec.Options[0].Checked),
				"unchecked": deref(spec.Options[0].Unchecked),
			}}
		}
	}
	return config
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

// ParseConfig normalizes the config property of a macro returned by usermacro.get.
func ParseConfig(raw json.RawMessage) (Config, error) {
	var observed struct {
		Type        json.Number         `json:"type"`
		Priority    json.Number         `json:"priority"`
		SectionName string              `json:"section_name"`
		Label       string              `json:"label"`
		Description string              `json:"description"`
		Required    json.Number         `json:"required"`
		Regex       string              `json:"regex"`
		Options     []map[string]string `json:"options"`
	}
	if len(raw) == 0 || string(raw) == "null" {
		return DesiredConfig(nil), nil
	}
	if err := json.Unmarshal(raw, &observed); err != nil {
		return Config{}, fmt.Errorf("decode macro config: %w", err)
	}
	configType, err := atoi(observed.Type)
	if err != nil {
		return Config{}, fmt.Errorf("decode macro config type: %w", err)
	}
	priority, err := atoi(observed.Priority)
	if err != nil {
		return Config{}, fmt.Errorf("decode macro config priority: %w", err)
	}
	required, err := atoi(observed.Required)
	if err != nil {
		return Config{}, fmt.Errorf("decode macro config required: %w", err)
	}
	p := int32(priority)
	return Config{
		Type:        configType,
		Priority:    &p,
		SectionName: observed.SectionName,
		Label:       observed.Label,
		Description: observed.Description,
		Required:    required != 0,
		Regex:       observed.Regex,
		Options:     observed.Options,
	}, nil
}

func atoi(number json.Number) (int, error) {
	if number == "" {
		return 0, nil
	}
	value, err := strconv.ParseInt(string(number), 10, 32)
	return int(value), err
}

// Equal reports whether the observed configuration matches the desired configuration c. The
// priority is ignored when c does not set it.
func (c Config) Equal(observed Config) bool {
	if c.Priority != nil && (observed.Priority == nil || *observed.Priority != *c.Priority) {
		return false
	}
	return c.Type == observed.Type &&
		c.SectionName == observed.SectionName &&
		c.Label == observed.Label &&
		c.Description == observed.Description &&
		c.Required == observed.Required &&
		c.Regex == observed.Regex &&
		slices.EqualFunc(c.Options, observed.Options, maps.Equal)
}

// Params returns the config property to write to Zabbix. All properties are written, so that
// properties removed from the spec are reset.
func (c Config) Params() map[string]any {
	options := c.Options
	if options == nil {
		options = []map[string]string{}
	}
	required := 0
	if c.Required {
		required = 1
	}
	params := map[string]any{
		"type":         c.Type,
		"section_name": c.SectionName,
		"label":        c.Label,
		"description":  c.Description,
		"required":     required,
		"regex":        c.Regex,
		"options":      options,
	}
	if c.Priority != nil {
		params["priority"] = *c.Priority
	}
	return params
}
