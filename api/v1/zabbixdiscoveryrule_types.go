/*
Copyright YEAR.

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

// ZabbixDiscoveryRuleType is a value of Zabbix exports.
// +kubebuilder:validation:Enum=ZABBIX_PASSIVE;TRAP;SIMPLE;INTERNAL;ZABBIX_ACTIVE;EXTERNAL;ODBC;IPMI;SSH;TELNET;JMX;DEPENDENT;HTTP_AGENT;SNMP_AGENT;SCRIPT;BROWSER;NESTED
type ZabbixDiscoveryRuleType string

// Values of ZabbixDiscoveryRuleType.
const (
	ZabbixDiscoveryRuleTypeZabbixPassive ZabbixDiscoveryRuleType = "ZABBIX_PASSIVE"
	ZabbixDiscoveryRuleTypeTrap          ZabbixDiscoveryRuleType = "TRAP"
	ZabbixDiscoveryRuleTypeSimple        ZabbixDiscoveryRuleType = "SIMPLE"
	ZabbixDiscoveryRuleTypeInternal      ZabbixDiscoveryRuleType = "INTERNAL"
	ZabbixDiscoveryRuleTypeZabbixActive  ZabbixDiscoveryRuleType = "ZABBIX_ACTIVE"
	ZabbixDiscoveryRuleTypeExternal      ZabbixDiscoveryRuleType = "EXTERNAL"
	ZabbixDiscoveryRuleTypeOdbc          ZabbixDiscoveryRuleType = "ODBC"
	ZabbixDiscoveryRuleTypeIPMI          ZabbixDiscoveryRuleType = "IPMI"
	ZabbixDiscoveryRuleTypeSsh           ZabbixDiscoveryRuleType = "SSH"
	ZabbixDiscoveryRuleTypeTelnet        ZabbixDiscoveryRuleType = "TELNET"
	ZabbixDiscoveryRuleTypeJMX           ZabbixDiscoveryRuleType = "JMX"
	ZabbixDiscoveryRuleTypeDependent     ZabbixDiscoveryRuleType = "DEPENDENT"
	ZabbixDiscoveryRuleTypeHTTPAgent     ZabbixDiscoveryRuleType = "HTTP_AGENT"
	ZabbixDiscoveryRuleTypeSNMPAgent     ZabbixDiscoveryRuleType = "SNMP_AGENT"
	ZabbixDiscoveryRuleTypeScript        ZabbixDiscoveryRuleType = "SCRIPT"
	ZabbixDiscoveryRuleTypeBrowser       ZabbixDiscoveryRuleType = "BROWSER"
	ZabbixDiscoveryRuleTypeNested        ZabbixDiscoveryRuleType = "NESTED"
)

// ZabbixLLDFilterEvalType is a value of Zabbix exports.
// +kubebuilder:validation:Enum=AND_OR;AND;OR;FORMULA
type ZabbixLLDFilterEvalType string

// Values of ZabbixLLDFilterEvalType.
const (
	ZabbixLLDFilterEvalTypeAndOr   ZabbixLLDFilterEvalType = "AND_OR"
	ZabbixLLDFilterEvalTypeAnd     ZabbixLLDFilterEvalType = "AND"
	ZabbixLLDFilterEvalTypeOr      ZabbixLLDFilterEvalType = "OR"
	ZabbixLLDFilterEvalTypeFormula ZabbixLLDFilterEvalType = "FORMULA"
)

// ZabbixLLDFilterOperator is a value of Zabbix exports.
// +kubebuilder:validation:Enum=MATCHES_REGEX;NOT_MATCHES_REGEX;EXISTS;NOT_EXISTS
type ZabbixLLDFilterOperator string

// Values of ZabbixLLDFilterOperator.
const (
	ZabbixLLDFilterOperatorMatchesRegex    ZabbixLLDFilterOperator = "MATCHES_REGEX"
	ZabbixLLDFilterOperatorNotMatchesRegex ZabbixLLDFilterOperator = "NOT_MATCHES_REGEX"
	ZabbixLLDFilterOperatorExists          ZabbixLLDFilterOperator = "EXISTS"
	ZabbixLLDFilterOperatorNotExists       ZabbixLLDFilterOperator = "NOT_EXISTS"
)

// ZabbixLLDLifetimeType is a value of Zabbix exports.
// +kubebuilder:validation:Enum=DELETE_AFTER;DELETE_NEVER;DELETE_IMMEDIATELY
type ZabbixLLDLifetimeType string

// Values of ZabbixLLDLifetimeType.
const (
	ZabbixLLDLifetimeTypeDeleteAfter       ZabbixLLDLifetimeType = "DELETE_AFTER"
	ZabbixLLDLifetimeTypeDeleteNever       ZabbixLLDLifetimeType = "DELETE_NEVER"
	ZabbixLLDLifetimeTypeDeleteImmediately ZabbixLLDLifetimeType = "DELETE_IMMEDIATELY"
)

// ZabbixLLDEnabledLifetimeType is a value of Zabbix exports.
// +kubebuilder:validation:Enum=DISABLE_AFTER;DISABLE_NEVER;DISABLE_IMMEDIATELY
type ZabbixLLDEnabledLifetimeType string

// Values of ZabbixLLDEnabledLifetimeType.
const (
	ZabbixLLDEnabledLifetimeTypeDisableAfter       ZabbixLLDEnabledLifetimeType = "DISABLE_AFTER"
	ZabbixLLDEnabledLifetimeTypeDisableNever       ZabbixLLDEnabledLifetimeType = "DISABLE_NEVER"
	ZabbixLLDEnabledLifetimeTypeDisableImmediately ZabbixLLDEnabledLifetimeType = "DISABLE_IMMEDIATELY"
)

// ZabbixInventoryMode is a value of Zabbix exports.
// +kubebuilder:validation:Enum=DISABLED;MANUAL;AUTOMATIC
type ZabbixInventoryMode string

// Values of ZabbixInventoryMode.
const (
	ZabbixInventoryModeDisabled  ZabbixInventoryMode = "DISABLED"
	ZabbixInventoryModeManual    ZabbixInventoryMode = "MANUAL"
	ZabbixInventoryModeAutomatic ZabbixInventoryMode = "AUTOMATIC"
)

// ZabbixInterfaceType is a value of Zabbix exports.
// +kubebuilder:validation:Enum=ZABBIX;SNMP;IPMI;JMX
type ZabbixInterfaceType string

// Values of ZabbixInterfaceType.
const (
	ZabbixInterfaceTypeZabbix ZabbixInterfaceType = "ZABBIX"
	ZabbixInterfaceTypeSNMP   ZabbixInterfaceType = "SNMP"
	ZabbixInterfaceTypeIPMI   ZabbixInterfaceType = "IPMI"
	ZabbixInterfaceTypeJMX    ZabbixInterfaceType = "JMX"
)

// ZabbixSNMPVersion is a value of Zabbix exports.
// +kubebuilder:validation:Enum=SNMPV1;SNMPV2;SNMPV3
type ZabbixSNMPVersion string

// Values of ZabbixSNMPVersion.
const (
	ZabbixSNMPVersionSnmpv1 ZabbixSNMPVersion = "SNMPV1"
	ZabbixSNMPVersionSnmpv2 ZabbixSNMPVersion = "SNMPV2"
	ZabbixSNMPVersionSnmpv3 ZabbixSNMPVersion = "SNMPV3"
)

// ZabbixSNMPSecurityLevel is a value of Zabbix exports.
// +kubebuilder:validation:Enum=NOAUTHNOPRIV;AUTHNOPRIV;AUTHPRIV
type ZabbixSNMPSecurityLevel string

// Values of ZabbixSNMPSecurityLevel.
const (
	ZabbixSNMPSecurityLevelNoauthnopriv ZabbixSNMPSecurityLevel = "NOAUTHNOPRIV"
	ZabbixSNMPSecurityLevelAuthnopriv   ZabbixSNMPSecurityLevel = "AUTHNOPRIV"
	ZabbixSNMPSecurityLevelAuthpriv     ZabbixSNMPSecurityLevel = "AUTHPRIV"
)

// ZabbixSNMPAuthProtocol is a value of Zabbix exports.
// +kubebuilder:validation:Enum=MD5;SHA1;SHA224;SHA256;SHA384;SHA512
type ZabbixSNMPAuthProtocol string

// Values of ZabbixSNMPAuthProtocol.
const (
	ZabbixSNMPAuthProtocolMd5    ZabbixSNMPAuthProtocol = "MD5"
	ZabbixSNMPAuthProtocolSha1   ZabbixSNMPAuthProtocol = "SHA1"
	ZabbixSNMPAuthProtocolSha224 ZabbixSNMPAuthProtocol = "SHA224"
	ZabbixSNMPAuthProtocolSha256 ZabbixSNMPAuthProtocol = "SHA256"
	ZabbixSNMPAuthProtocolSha384 ZabbixSNMPAuthProtocol = "SHA384"
	ZabbixSNMPAuthProtocolSha512 ZabbixSNMPAuthProtocol = "SHA512"
)

// ZabbixSNMPPrivProtocol is a value of Zabbix exports.
// +kubebuilder:validation:Enum=DES;AES128;AES192;AES256;AES192C;AES256C
type ZabbixSNMPPrivProtocol string

// Values of ZabbixSNMPPrivProtocol.
const (
	ZabbixSNMPPrivProtocolDes     ZabbixSNMPPrivProtocol = "DES"
	ZabbixSNMPPrivProtocolAes128  ZabbixSNMPPrivProtocol = "AES128"
	ZabbixSNMPPrivProtocolAes192  ZabbixSNMPPrivProtocol = "AES192"
	ZabbixSNMPPrivProtocolAes256  ZabbixSNMPPrivProtocol = "AES256"
	ZabbixSNMPPrivProtocolAes192c ZabbixSNMPPrivProtocol = "AES192C"
	ZabbixSNMPPrivProtocolAes256c ZabbixSNMPPrivProtocol = "AES256C"
)

// ZabbixLLDPreprocessingType is a value of Zabbix exports.
// +kubebuilder:validation:Enum=REGEX;XMLPATH;JSONPATH;MATCHES_REGEX;NOT_MATCHES_REGEX;CHECK_JSON_ERROR;CHECK_XML_ERROR;DISCARD_UNCHANGED_HEARTBEAT;JAVASCRIPT;PROMETHEUS_TO_JSON;CSV_TO_JSON;STR_REPLACE;XML_TO_JSON;SNMP_WALK_VALUE;SNMP_WALK_TO_JSON;SNMP_GET_VALUE
type ZabbixLLDPreprocessingType string

// Values of ZabbixLLDPreprocessingType.
const (
	ZabbixLLDPreprocessingTypeRegex                     ZabbixLLDPreprocessingType = "REGEX"
	ZabbixLLDPreprocessingTypeXmlpath                   ZabbixLLDPreprocessingType = "XMLPATH"
	ZabbixLLDPreprocessingTypeJsonpath                  ZabbixLLDPreprocessingType = "JSONPATH"
	ZabbixLLDPreprocessingTypeMatchesRegex              ZabbixLLDPreprocessingType = "MATCHES_REGEX"
	ZabbixLLDPreprocessingTypeNotMatchesRegex           ZabbixLLDPreprocessingType = "NOT_MATCHES_REGEX"
	ZabbixLLDPreprocessingTypeCheckJsonError            ZabbixLLDPreprocessingType = "CHECK_JSON_ERROR"
	ZabbixLLDPreprocessingTypeCheckXmlError             ZabbixLLDPreprocessingType = "CHECK_XML_ERROR"
	ZabbixLLDPreprocessingTypeDiscardUnchangedHeartbeat ZabbixLLDPreprocessingType = "DISCARD_UNCHANGED_HEARTBEAT"
	ZabbixLLDPreprocessingTypeJavascript                ZabbixLLDPreprocessingType = "JAVASCRIPT"
	ZabbixLLDPreprocessingTypePrometheusToJson          ZabbixLLDPreprocessingType = "PROMETHEUS_TO_JSON"
	ZabbixLLDPreprocessingTypeCsvToJson                 ZabbixLLDPreprocessingType = "CSV_TO_JSON"
	ZabbixLLDPreprocessingTypeStrReplace                ZabbixLLDPreprocessingType = "STR_REPLACE"
	ZabbixLLDPreprocessingTypeXmlToJson                 ZabbixLLDPreprocessingType = "XML_TO_JSON"
	ZabbixLLDPreprocessingTypeSNMPWalkValue             ZabbixLLDPreprocessingType = "SNMP_WALK_VALUE"
	ZabbixLLDPreprocessingTypeSNMPWalkToJson            ZabbixLLDPreprocessingType = "SNMP_WALK_TO_JSON"
	ZabbixLLDPreprocessingTypeSNMPGetValue              ZabbixLLDPreprocessingType = "SNMP_GET_VALUE"
)

// ZabbixLLDOverrideStop is a value of Zabbix exports.
// +kubebuilder:validation:Enum=NO_STOP;STOP
type ZabbixLLDOverrideStop string

// Values of ZabbixLLDOverrideStop.
const (
	ZabbixLLDOverrideStopNoStop ZabbixLLDOverrideStop = "NO_STOP"
	ZabbixLLDOverrideStopStop   ZabbixLLDOverrideStop = "STOP"
)

// ZabbixLLDOverrideObject is a value of Zabbix exports.
// +kubebuilder:validation:Enum=ITEM_PROTOTYPE;TRIGGER_PROTOTYPE;GRAPH_PROTOTYPE;HOST_PROTOTYPE;LLD_RULE_PROTOTYPE
type ZabbixLLDOverrideObject string

// Values of ZabbixLLDOverrideObject.
const (
	ZabbixLLDOverrideObjectItemPrototype    ZabbixLLDOverrideObject = "ITEM_PROTOTYPE"
	ZabbixLLDOverrideObjectTriggerPrototype ZabbixLLDOverrideObject = "TRIGGER_PROTOTYPE"
	ZabbixLLDOverrideObjectGraphPrototype   ZabbixLLDOverrideObject = "GRAPH_PROTOTYPE"
	ZabbixLLDOverrideObjectHostPrototype    ZabbixLLDOverrideObject = "HOST_PROTOTYPE"
	ZabbixLLDOverrideObjectLLDRulePrototype ZabbixLLDOverrideObject = "LLD_RULE_PROTOTYPE"
)

// ZabbixLLDOverrideOperator is a value of Zabbix exports.
// +kubebuilder:validation:Enum=EQUAL;NOT_EQUAL;LIKE;NOT_LIKE;REGEXP;NOT_REGEXP
type ZabbixLLDOverrideOperator string

// Values of ZabbixLLDOverrideOperator.
const (
	ZabbixLLDOverrideOperatorEqual     ZabbixLLDOverrideOperator = "EQUAL"
	ZabbixLLDOverrideOperatorNotEqual  ZabbixLLDOverrideOperator = "NOT_EQUAL"
	ZabbixLLDOverrideOperatorLike      ZabbixLLDOverrideOperator = "LIKE"
	ZabbixLLDOverrideOperatorNotLike   ZabbixLLDOverrideOperator = "NOT_LIKE"
	ZabbixLLDOverrideOperatorRegexp    ZabbixLLDOverrideOperator = "REGEXP"
	ZabbixLLDOverrideOperatorNotRegexp ZabbixLLDOverrideOperator = "NOT_REGEXP"
)

// ZabbixDiscoveryRule is a low-level discovery rule of a template or host, as in Zabbix exports.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/discoveryrule/object
type ZabbixDiscoveryRule struct {
	// UUID is the universal identifier of the object, 32 lowercase hexadecimal characters. When
	// omitted, the operator derives a stable UUID from the template UUID and the identity of the object.
	// Not supported in hosts.
	// +optional
	UUID string `json:"uuid,omitempty"`

	// Name is the name field of Zabbix exports.
	// +required
	Name string `json:"name"`

	// Type is the type field of Zabbix exports.
	// +optional
	Type ZabbixDiscoveryRuleType `json:"type,omitempty"`

	ZabbixItemCheck `json:",inline"`

	// Filter is the filter field of Zabbix exports.
	// +optional
	Filter *ZabbixLLDFilter `json:"filter,omitempty"`

	// LifetimeType is the lifetime_type field of Zabbix exports.
	// +optional
	LifetimeType ZabbixLLDLifetimeType `json:"lifetime_type,omitempty"`

	// Lifetime is the lifetime field of Zabbix exports.
	// +optional
	Lifetime string `json:"lifetime,omitempty"`

	// EnabledLifetimeType is the enabled_lifetime_type field of Zabbix exports.
	// +optional
	EnabledLifetimeType ZabbixLLDEnabledLifetimeType `json:"enabled_lifetime_type,omitempty"`

	// EnabledLifetime is the enabled_lifetime field of Zabbix exports.
	// +optional
	EnabledLifetime string `json:"enabled_lifetime,omitempty"`

	// ItemPrototypes is the item_prototypes field of Zabbix exports.
	// +listType=atomic
	// +optional
	ItemPrototypes []ZabbixItemPrototype `json:"item_prototypes,omitempty"`

	// TriggerPrototypes is the trigger_prototypes field of Zabbix exports.
	// +listType=atomic
	// +optional
	TriggerPrototypes []ZabbixTriggerPrototype `json:"trigger_prototypes,omitempty"`

	// GraphPrototypes is the graph_prototypes field of Zabbix exports.
	// +listType=atomic
	// +optional
	GraphPrototypes []ZabbixGraphPrototype `json:"graph_prototypes,omitempty"`

	// HostPrototypes is the host_prototypes field of Zabbix exports.
	// +listType=atomic
	// +kubebuilder:validation:MaxItems=10
	// +optional
	HostPrototypes []ZabbixHostPrototype `json:"host_prototypes,omitempty"`

	// ParentDiscoveryRule is the parent_discovery_rule field of Zabbix exports.
	// +optional
	ParentDiscoveryRule *ZabbixItemKeyReference `json:"parent_discovery_rule,omitempty"`

	// Discover is the discover field of Zabbix exports.
	// +optional
	Discover ZabbixDiscoverMode `json:"discover,omitempty"`

	// LLDMacroPaths is the lld_macro_paths field of Zabbix exports.
	// +listType=atomic
	// +optional
	LLDMacroPaths []ZabbixLLDMacroPath `json:"lld_macro_paths,omitempty"`

	// Preprocessing is the preprocessing field of Zabbix exports.
	// +listType=atomic
	// +optional
	Preprocessing []ZabbixLLDPreprocessingStep `json:"preprocessing,omitempty"`

	// Overrides is the overrides field of Zabbix exports.
	// +listType=atomic
	// +optional
	Overrides []ZabbixLLDOverride `json:"overrides,omitempty"`
}

// ZabbixLLDPreprocessingStep is a preprocessing step of a discovery rule.
type ZabbixLLDPreprocessingStep struct {
	// Type is the type field of Zabbix exports.
	// +required
	Type ZabbixLLDPreprocessingType `json:"type"`

	// Parameters is the parameters field of Zabbix exports.
	// +listType=atomic
	// +optional
	Parameters []string `json:"parameters,omitempty"`

	// ErrorHandler is the error_handler field of Zabbix exports.
	// +optional
	ErrorHandler ZabbixPreprocessingErrorHandler `json:"error_handler,omitempty"`

	// ErrorHandlerParams is the error_handler_params field of Zabbix exports.
	// +optional
	ErrorHandlerParams string `json:"error_handler_params,omitempty"`
}

// ZabbixLLDMacroPath maps a low-level discovery macro to a JSONPath.
type ZabbixLLDMacroPath struct {
	// LLDMacro is the lld_macro field of Zabbix exports.
	// +required
	LLDMacro string `json:"lld_macro"`

	// Path is the path field of Zabbix exports.
	// +required
	Path string `json:"path"`
}

// ZabbixLLDFilter filters the entities discovered by a discovery rule or matched by an override.
type ZabbixLLDFilter struct {
	// EvalType is the evaltype field of Zabbix exports.
	// +optional
	EvalType ZabbixLLDFilterEvalType `json:"evaltype,omitempty"`

	// Formula is the formula field of Zabbix exports.
	// +optional
	Formula string `json:"formula,omitempty"`

	// Conditions is the conditions field of Zabbix exports.
	// +listType=atomic
	// +optional
	Conditions []ZabbixLLDFilterCondition `json:"conditions,omitempty"`
}

// ZabbixLLDFilterCondition is a condition of a discovery rule filter.
type ZabbixLLDFilterCondition struct {
	// Macro is the macro field of Zabbix exports.
	// +required
	Macro string `json:"macro"`

	// Value is the value field of Zabbix exports.
	// +optional
	Value string `json:"value,omitempty"`

	// Operator is the operator field of Zabbix exports.
	// +optional
	Operator ZabbixLLDFilterOperator `json:"operator,omitempty"`

	// FormulaID is the formulaid field of Zabbix exports.
	// +optional
	FormulaID string `json:"formulaid,omitempty"`
}

// ZabbixLLDOverride changes discovered objects that match a filter.
type ZabbixLLDOverride struct {
	// Name is the name field of Zabbix exports.
	// +required
	Name string `json:"name"`

	// Step is the step field of Zabbix exports.
	// +required
	Step string `json:"step"`

	// Stop is the stop field of Zabbix exports.
	// +optional
	Stop ZabbixLLDOverrideStop `json:"stop,omitempty"`

	// Filter is the filter field of Zabbix exports.
	// +optional
	Filter *ZabbixLLDFilter `json:"filter,omitempty"`

	// Operations is the operations field of Zabbix exports.
	// +listType=atomic
	// +optional
	Operations []ZabbixLLDOverrideOperation `json:"operations,omitempty"`
}

// ZabbixLLDOverrideOperation is an operation of a discovery rule override.
type ZabbixLLDOverrideOperation struct {
	// OperationObject is the operationobject field of Zabbix exports.
	// +optional
	OperationObject ZabbixLLDOverrideObject `json:"operationobject,omitempty"`

	// Operator is the operator field of Zabbix exports.
	// +optional
	Operator ZabbixLLDOverrideOperator `json:"operator,omitempty"`

	// Value is the value field of Zabbix exports.
	// +optional
	Value string `json:"value,omitempty"`

	// Discover is the discover field of Zabbix exports.
	// +optional
	Discover ZabbixDiscoverMode `json:"discover,omitempty"`

	// Status is the status field of Zabbix exports.
	// +optional
	Status ZabbixExportStatus `json:"status,omitempty"`

	// Delay is the delay field of Zabbix exports.
	// +optional
	Delay string `json:"delay,omitempty"`

	// History is the history field of Zabbix exports.
	// +optional
	History string `json:"history,omitempty"`

	// Trends is the trends field of Zabbix exports.
	// +optional
	Trends string `json:"trends,omitempty"`

	// Severity is the severity field of Zabbix exports.
	// +optional
	Severity ZabbixTriggerSeverity `json:"severity,omitempty"`

	// Tags is the tags field of Zabbix exports.
	// +listType=atomic
	// +optional
	Tags []ZabbixTag `json:"tags,omitempty"`

	// TemplateRefs are the ZabbixTemplate resources linked to the discovered hosts.
	// +kubebuilder:validation:MaxItems=100
	// +listType=map
	// +listMapKey=name
	// +optional
	TemplateRefs []ZabbixTemplateReference `json:"templateRefs,omitempty"`

	// InventoryMode is the inventory_mode field of Zabbix exports.
	// +optional
	InventoryMode ZabbixInventoryMode `json:"inventory_mode,omitempty"`
}

// ZabbixHostPrototype is a host prototype of a discovery rule, as in Zabbix exports, except that
// host groups and templates are referenced by resource name.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/hostprototype/object
type ZabbixHostPrototype struct {
	// UUID is the universal identifier of the object, 32 lowercase hexadecimal characters. When
	// omitted, the operator derives a stable UUID from the template UUID and the identity of the object.
	// Not supported in hosts.
	// +optional
	UUID string `json:"uuid,omitempty"`

	// Host is the host field of Zabbix exports.
	// +required
	Host string `json:"host"`

	// Name is the name field of Zabbix exports.
	// +optional
	Name string `json:"name,omitempty"`

	// Status is the status field of Zabbix exports.
	// +optional
	Status ZabbixExportStatus `json:"status,omitempty"`

	// Discover is the discover field of Zabbix exports.
	// +optional
	Discover ZabbixDiscoverMode `json:"discover,omitempty"`

	// InventoryMode is the inventory_mode field of Zabbix exports.
	// +optional
	InventoryMode ZabbixInventoryMode `json:"inventory_mode,omitempty"`

	// HostGroupRefs are the ZabbixHostGroup resources that discovered hosts are added to.
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=100
	// +listType=map
	// +listMapKey=name
	// +required
	HostGroupRefs []ZabbixHostGroupReference `json:"hostGroupRefs"`

	// GroupPrototypes is the group_prototypes field of Zabbix exports.
	// +listType=atomic
	// +optional
	GroupPrototypes []ZabbixNameReference `json:"group_prototypes,omitempty"`

	// TemplateRefs are the ZabbixTemplate resources linked to the discovered hosts.
	// +kubebuilder:validation:MaxItems=100
	// +listType=map
	// +listMapKey=name
	// +optional
	TemplateRefs []ZabbixTemplateReference `json:"templateRefs,omitempty"`

	// Macros are the user macros of the discovered hosts.
	// +kubebuilder:validation:MaxItems=100
	// +listType=atomic
	// +optional
	Macros []ZabbixMacro `json:"macros,omitempty"`

	// Tags is the tags field of Zabbix exports.
	// +listType=atomic
	// +optional
	Tags []ZabbixTag `json:"tags,omitempty"`

	// CustomInterfaces is the custom_interfaces field of Zabbix exports.
	// +optional
	CustomInterfaces ZabbixExportBoolean `json:"custom_interfaces,omitempty"`

	// Interfaces is the interfaces field of Zabbix exports.
	// +listType=atomic
	// +optional
	Interfaces []ZabbixHostPrototypeInterface `json:"interfaces,omitempty"`
}

// ZabbixHostPrototypeInterface is a custom interface of a host prototype.
type ZabbixHostPrototypeInterface struct {
	// Default is the default field of Zabbix exports.
	// +optional
	Default ZabbixExportBoolean `json:"default,omitempty"`

	// Type is the type field of Zabbix exports.
	// +optional
	Type ZabbixInterfaceType `json:"type,omitempty"`

	// UseIP is the useip field of Zabbix exports.
	// +optional
	UseIP ZabbixExportBoolean `json:"useip,omitempty"`

	// IP is the ip field of Zabbix exports.
	// +optional
	IP string `json:"ip,omitempty"`

	// DNS is the dns field of Zabbix exports.
	// +optional
	DNS string `json:"dns,omitempty"`

	// Port is the port field of Zabbix exports.
	// +optional
	Port string `json:"port,omitempty"`

	// Details is the details field of Zabbix exports.
	// +optional
	Details *ZabbixSNMPInterfaceDetails `json:"details,omitempty"`
}

// ZabbixSNMPInterfaceDetails are the details of an SNMP interface.
type ZabbixSNMPInterfaceDetails struct {
	// Version is the version field of Zabbix exports.
	// +optional
	Version ZabbixSNMPVersion `json:"version,omitempty"`

	// Bulk is the bulk field of Zabbix exports.
	// +optional
	Bulk ZabbixExportBoolean `json:"bulk,omitempty"`

	// Community is the community field of Zabbix exports.
	// +optional
	Community string `json:"community,omitempty"`

	// MaxRepetitions is the max_repetitions field of Zabbix exports.
	// +optional
	MaxRepetitions string `json:"max_repetitions,omitempty"`

	// ContextName is the contextname field of Zabbix exports.
	// +optional
	ContextName string `json:"contextname,omitempty"`

	// SecurityName is the securityname field of Zabbix exports.
	// +optional
	SecurityName string `json:"securityname,omitempty"`

	// SecurityLevel is the securitylevel field of Zabbix exports.
	// +optional
	SecurityLevel ZabbixSNMPSecurityLevel `json:"securitylevel,omitempty"`

	// AuthProtocol is the authprotocol field of Zabbix exports.
	// +optional
	AuthProtocol ZabbixSNMPAuthProtocol `json:"authprotocol,omitempty"`

	// AuthPassphrase is the authpassphrase field of Zabbix exports.
	// +optional
	AuthPassphrase string `json:"authpassphrase,omitempty"`

	// PrivProtocol is the privprotocol field of Zabbix exports.
	// +optional
	PrivProtocol ZabbixSNMPPrivProtocol `json:"privprotocol,omitempty"`

	// PrivPassphrase is the privpassphrase field of Zabbix exports.
	// +optional
	PrivPassphrase string `json:"privpassphrase,omitempty"`
}
