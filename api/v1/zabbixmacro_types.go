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

package v1

// ZabbixMacroType is the type of a Zabbix user macro, named as in Zabbix exports.
// +kubebuilder:validation:Enum=TEXT;SECRET_TEXT;VAULT
type ZabbixMacroType string

const (
	// ZabbixMacroText is a macro whose value is displayed as text.
	ZabbixMacroText ZabbixMacroType = "TEXT"
	// ZabbixMacroSecret is a macro whose value is masked and never returned by the Zabbix API.
	ZabbixMacroSecret ZabbixMacroType = "SECRET_TEXT"
	// ZabbixMacroVault is a macro whose value is the path to a secret in a vault.
	ZabbixMacroVault ZabbixMacroType = "VAULT"
)

// ZabbixMacro is a user macro definition, shared by global macros and the macros of hosts, host
// prototypes and templates. Its fields match the macros of Zabbix exports, except valueFrom.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/usermacro/object
// +kubebuilder:validation:XValidation:rule="!has(self.value) || !has(self.valueFrom)",message="value and valueFrom are mutually exclusive"
// +kubebuilder:validation:XValidation:rule="!has(self.type) || self.type != 'SECRET_TEXT' || has(self.valueFrom)",message="secret macros must read their value from a Secret using valueFrom"
// +kubebuilder:validation:XValidation:rule="!has(self.type) || self.type != 'VAULT' || has(self.valueFrom) || (has(self.value) && size(self.value) != 0)",message="vault macros require a value"
type ZabbixMacro struct {
	// Macro is the macro name with an optional context, e.g. {$SNMP_COMMUNITY},
	// {$LOW_SPACE_LIMIT:"/tmp"} or {$LOW_SPACE_LIMIT:regex:"^/var"}. Equivalent forms, such as quoted
	// and unquoted contexts, identify the same macro.
	// +kubebuilder:validation:MinLength=4
	// +kubebuilder:validation:MaxLength=255
	// +kubebuilder:validation:Pattern=`^\{\$[A-Z0-9_.]+(:.*)?\}$`
	// +kubebuilder:validation:Required
	Macro string `json:"macro"`

	// Type is the type of the macro. Secret macros must read their value from a Secret.
	// +kubebuilder:default=TEXT
	// +optional
	Type ZabbixMacroType `json:"type,omitempty"`

	// Value is the macro value. For vault macros, it is the path to the vault secret, e.g.
	// secret/zabbix/database:password. Mutually exclusive with valueFrom.
	// +kubebuilder:validation:MaxLength=2048
	// +optional
	Value string `json:"value,omitempty"`

	// ValueFrom reads the macro value from a Secret in the operator namespace. The value must not
	// exceed 2048 characters. Mutually exclusive with value.
	// +optional
	ValueFrom *ZabbixSecretValueSource `json:"valueFrom,omitempty"`

	// Description is the description of the macro.
	// +optional
	Description string `json:"description,omitempty"`
}

// ZabbixHostMacro is a user macro of a host, host prototype or template. Host macros have no
// resource of their own; they are declared in the specs of the resources they belong to.
type ZabbixHostMacro struct {
	ZabbixMacro `json:",inline"`

	// Config defines how the macro is displayed in the Host Wizard. Supported by template macros only.
	// +optional
	Config *ZabbixMacroConfig `json:"config,omitempty"`
}

// ZabbixMacroConfigType is the type of the Host Wizard input field of a macro, named as in Zabbix
// exports.
// +kubebuilder:validation:Enum=NOCONF;TEXT;LIST;CHECKBOX
type ZabbixMacroConfigType string

const (
	// ZabbixMacroConfigNone means that the macro is not used in the Host Wizard.
	ZabbixMacroConfigNone ZabbixMacroConfigType = "NOCONF"
	// ZabbixMacroConfigTextbox is a text box.
	ZabbixMacroConfigTextbox ZabbixMacroConfigType = "TEXT"
	// ZabbixMacroConfigList is a list of options.
	ZabbixMacroConfigList ZabbixMacroConfigType = "LIST"
	// ZabbixMacroConfigCheckbox is a checkbox.
	ZabbixMacroConfigCheckbox ZabbixMacroConfigType = "CHECKBOX"
)

// ZabbixMacroConfig defines how a template macro is displayed in the Host Wizard. Its fields match
// Zabbix exports.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/usermacro/object#macro-configuration
// +kubebuilder:validation:XValidation:rule="(has(self.type) && self.type != 'NOCONF') || (!has(self.label) && !has(self.description) && !has(self.priority) && !has(self.section_name))",message="label, description, priority and section_name cannot be set with NOCONF"
// +kubebuilder:validation:XValidation:rule="!has(self.type) || self.type == 'NOCONF' || (has(self.label) && size(self.label) != 0)",message="label is required for TEXT, LIST and CHECKBOX fields"
// +kubebuilder:validation:XValidation:rule="!has(self.required) || self.required == 'NO' || self.type == 'TEXT' || self.type == 'LIST'",message="required is supported for TEXT and LIST fields only"
// +kubebuilder:validation:XValidation:rule="!has(self.regex) || self.type == 'TEXT'",message="regex is supported for TEXT fields only"
// +kubebuilder:validation:XValidation:rule="has(self.options) == (has(self.type) && (self.type == 'LIST' || self.type == 'CHECKBOX'))",message="options are required for LIST and CHECKBOX fields and cannot be set otherwise"
// +kubebuilder:validation:XValidation:rule="!has(self.options) || self.type != 'LIST' || self.options.all(o, has(o.text) && size(o.text) != 0 && !has(o.checked) && !has(o.unchecked))",message="options of LIST fields require value and text"
// +kubebuilder:validation:XValidation:rule="!has(self.options) || self.type != 'CHECKBOX' || (size(self.options) == 1 && self.options.all(o, has(o.checked) && has(o.unchecked) && !has(o.value) && !has(o.text)))",message="CHECKBOX fields require a single option with checked and unchecked"
type ZabbixMacroConfig struct {
	// Type is the type of the macro input field.
	// +kubebuilder:default=NOCONF
	// +optional
	Type ZabbixMacroConfigType `json:"type,omitempty"`

	// Priority is the position of the input field in the macro list. When omitted, Zabbix adds the
	// field at the end of the list.
	// +kubebuilder:validation:Pattern=`^[0-9]{1,9}$`
	// +optional
	Priority string `json:"priority,omitempty"`

	// SectionName is the label of the collapsible section grouping the field. When omitted, the
	// field is ungrouped.
	// +kubebuilder:validation:MaxLength=255
	// +optional
	SectionName string `json:"section_name,omitempty"`

	// Label is the label of the input field. Required unless type is NOCONF.
	// +kubebuilder:validation:MaxLength=255
	// +optional
	Label string `json:"label,omitempty"`

	// Description is the help text displayed alongside the input field. Supports Markdown.
	// +kubebuilder:validation:MaxLength=65535
	// +optional
	Description string `json:"description,omitempty"`

	// Required marks the field as mandatory. TEXT and LIST fields only.
	// +optional
	Required ZabbixExportBoolean `json:"required,omitempty"`

	// Regex is the regular expression that validates the input of a TEXT field.
	// +kubebuilder:validation:MaxLength=255
	// +optional
	Regex string `json:"regex,omitempty"`

	// Options are the {value, text} items of a LIST field or the single {checked, unchecked} item
	// of a CHECKBOX field.
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=100
	// +listType=atomic
	// +optional
	Options []ZabbixMacroConfigOption `json:"options,omitempty"`
}

// ZabbixMacroConfigOption is an item of a LIST field or the values of a CHECKBOX field.
type ZabbixMacroConfigOption struct {
	// Value is the macro value when the LIST item is selected.
	// +kubebuilder:validation:MaxLength=2048
	// +optional
	Value *string `json:"value,omitempty"`
	// Text is the displayed text of the LIST item.
	// +kubebuilder:validation:MaxLength=255
	// +optional
	Text string `json:"text,omitempty"`
	// Checked is the macro value when the CHECKBOX is checked.
	// +kubebuilder:validation:MaxLength=2048
	// +optional
	Checked *string `json:"checked,omitempty"`
	// Unchecked is the macro value when the CHECKBOX is unchecked.
	// +kubebuilder:validation:MaxLength=2048
	// +optional
	Unchecked *string `json:"unchecked,omitempty"`
}
