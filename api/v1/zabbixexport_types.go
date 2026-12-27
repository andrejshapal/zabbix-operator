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

import apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"

// ZabbixExportBoolean is a value of Zabbix exports.
// +kubebuilder:validation:Enum=NO;YES
type ZabbixExportBoolean string

// Values of ZabbixExportBoolean.
const (
	ZabbixExportBooleanNo  ZabbixExportBoolean = "NO"
	ZabbixExportBooleanYes ZabbixExportBoolean = "YES"
)

// ZabbixExportStatus is a value of Zabbix exports.
// +kubebuilder:validation:Enum=ENABLED;DISABLED
type ZabbixExportStatus string

// Values of ZabbixExportStatus.
const (
	ZabbixExportStatusEnabled  ZabbixExportStatus = "ENABLED"
	ZabbixExportStatusDisabled ZabbixExportStatus = "DISABLED"
)

// ZabbixHTTPRetrieveMode is a value of Zabbix exports.
// +kubebuilder:validation:Enum=BODY;HEADERS;BOTH
type ZabbixHTTPRetrieveMode string

// Values of ZabbixHTTPRetrieveMode.
const (
	ZabbixHTTPRetrieveModeBody    ZabbixHTTPRetrieveMode = "BODY"
	ZabbixHTTPRetrieveModeHeaders ZabbixHTTPRetrieveMode = "HEADERS"
	ZabbixHTTPRetrieveModeBoth    ZabbixHTTPRetrieveMode = "BOTH"
)

// ZabbixHTTPAuthentication is a value of Zabbix exports.
// +kubebuilder:validation:Enum=NONE;BASIC;NTLM;KERBEROS;DIGEST
type ZabbixHTTPAuthentication string

// Values of ZabbixHTTPAuthentication.
const (
	ZabbixHTTPAuthenticationNone     ZabbixHTTPAuthentication = "NONE"
	ZabbixHTTPAuthenticationBasic    ZabbixHTTPAuthentication = "BASIC"
	ZabbixHTTPAuthenticationNtlm     ZabbixHTTPAuthentication = "NTLM"
	ZabbixHTTPAuthenticationKerberos ZabbixHTTPAuthentication = "KERBEROS"
	ZabbixHTTPAuthenticationDigest   ZabbixHTTPAuthentication = "DIGEST"
)

// ZabbixDashboardWidgetFieldType is a value of Zabbix exports.
// +kubebuilder:validation:Enum=INTEGER;STRING;HOST;ITEM;ITEM_PROTOTYPE;GRAPH;GRAPH_PROTOTYPE;MAP;SERVICE;SLA;USER;ACTION;MEDIA_TYPE
type ZabbixDashboardWidgetFieldType string

// Values of ZabbixDashboardWidgetFieldType.
const (
	ZabbixDashboardWidgetFieldTypeInteger        ZabbixDashboardWidgetFieldType = "INTEGER"
	ZabbixDashboardWidgetFieldTypeString         ZabbixDashboardWidgetFieldType = "STRING"
	ZabbixDashboardWidgetFieldTypeHost           ZabbixDashboardWidgetFieldType = "HOST"
	ZabbixDashboardWidgetFieldTypeItem           ZabbixDashboardWidgetFieldType = "ITEM"
	ZabbixDashboardWidgetFieldTypeItemPrototype  ZabbixDashboardWidgetFieldType = "ITEM_PROTOTYPE"
	ZabbixDashboardWidgetFieldTypeGraph          ZabbixDashboardWidgetFieldType = "GRAPH"
	ZabbixDashboardWidgetFieldTypeGraphPrototype ZabbixDashboardWidgetFieldType = "GRAPH_PROTOTYPE"
	ZabbixDashboardWidgetFieldTypeMap            ZabbixDashboardWidgetFieldType = "MAP"
	ZabbixDashboardWidgetFieldTypeService        ZabbixDashboardWidgetFieldType = "SERVICE"
	ZabbixDashboardWidgetFieldTypeSla            ZabbixDashboardWidgetFieldType = "SLA"
	ZabbixDashboardWidgetFieldTypeUser           ZabbixDashboardWidgetFieldType = "USER"
	ZabbixDashboardWidgetFieldTypeAction         ZabbixDashboardWidgetFieldType = "ACTION"
	ZabbixDashboardWidgetFieldTypeMediaType      ZabbixDashboardWidgetFieldType = "MEDIA_TYPE"
)

// ZabbixValueMapMappingType is a value of Zabbix exports.
// +kubebuilder:validation:Enum=EQUAL;GREATER_OR_EQUAL;LESS_OR_EQUAL;IN_RANGE;REGEXP;DEFAULT
type ZabbixValueMapMappingType string

// Values of ZabbixValueMapMappingType.
const (
	ZabbixValueMapMappingTypeEqual          ZabbixValueMapMappingType = "EQUAL"
	ZabbixValueMapMappingTypeGreaterOrEqual ZabbixValueMapMappingType = "GREATER_OR_EQUAL"
	ZabbixValueMapMappingTypeLessOrEqual    ZabbixValueMapMappingType = "LESS_OR_EQUAL"
	ZabbixValueMapMappingTypeInRange        ZabbixValueMapMappingType = "IN_RANGE"
	ZabbixValueMapMappingTypeRegexp         ZabbixValueMapMappingType = "REGEXP"
	ZabbixValueMapMappingTypeDefault        ZabbixValueMapMappingType = "DEFAULT"
)

// ZabbixTag is a tag.
type ZabbixTag struct {
	// Tag is the tag field of Zabbix exports.
	// +required
	Tag string `json:"tag"`

	// Value is the value field of Zabbix exports.
	// +optional
	Value string `json:"value,omitempty"`
}

// ZabbixNameReference identifies an object by name.
type ZabbixNameReference struct {
	// Name is the name field of Zabbix exports.
	// +required
	Name string `json:"name"`
}

// ZabbixItemKeyReference identifies an item or discovery rule of the same template or host by key.
type ZabbixItemKeyReference struct {
	// Key is the key field of Zabbix exports.
	// +required
	Key string `json:"key"`
}

// ZabbixNameValue is a name and value pair, such as a query field or a script parameter.
type ZabbixNameValue struct {
	// Name is the name field of Zabbix exports.
	// +required
	Name string `json:"name"`

	// Value is the value field of Zabbix exports.
	// +optional
	Value string `json:"value,omitempty"`
}

// ZabbixHTTPHeader is an HTTP header or variable.
type ZabbixHTTPHeader struct {
	// Name is the name field of Zabbix exports.
	// +required
	Name string `json:"name"`

	// Value is the value field of Zabbix exports.
	// +required
	Value string `json:"value"`
}

// ZabbixValueMap is a value map, as in Zabbix exports.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/valuemap/object
type ZabbixValueMap struct {
	// UUID is the universal identifier of the object, 32 lowercase hexadecimal characters. When
	// omitted, the operator derives a stable UUID from the template UUID and the identity of the object.
	// Not supported in hosts.
	// +optional
	UUID string `json:"uuid,omitempty"`

	// Name is the name field of Zabbix exports.
	// +required
	Name string `json:"name"`

	// Mappings is the mappings field of Zabbix exports.
	// +listType=atomic
	// +kubebuilder:validation:MinItems=1
	// +required
	Mappings []ZabbixValueMapMapping `json:"mappings"`
}

// ZabbixValueMapMapping maps a value to a new value.
type ZabbixValueMapMapping struct {
	// Type is the type field of Zabbix exports.
	// +optional
	Type ZabbixValueMapMappingType `json:"type,omitempty"`

	// Value is the value field of Zabbix exports.
	// +optional
	Value string `json:"value,omitempty"`

	// NewValue is the newvalue field of Zabbix exports.
	// +required
	NewValue string `json:"newvalue"`
}

// ZabbixTemplateVendor identifies the vendor of a template.
type ZabbixTemplateVendor struct {
	// Name is the name field of Zabbix exports.
	// +required
	Name string `json:"name"`

	// Version is the version field of Zabbix exports.
	// +required
	Version string `json:"version"`
}

// ZabbixHTTPTest is a web scenario, as in Zabbix exports.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/httptest/object
type ZabbixHTTPTest struct {
	// UUID is the universal identifier of the object, 32 lowercase hexadecimal characters. When
	// omitted, the operator derives a stable UUID from the template UUID and the identity of the object.
	// Not supported in hosts.
	// +optional
	UUID string `json:"uuid,omitempty"`

	// Name is the name field of Zabbix exports.
	// +required
	Name string `json:"name"`

	// Delay is the delay field of Zabbix exports.
	// +optional
	Delay string `json:"delay,omitempty"`

	// Attempts is the attempts field of Zabbix exports.
	// +optional
	Attempts string `json:"attempts,omitempty"`

	// Agent is the agent field of Zabbix exports.
	// +optional
	Agent string `json:"agent,omitempty"`

	// HTTPProxy is the http_proxy field of Zabbix exports.
	// +optional
	HTTPProxy string `json:"http_proxy,omitempty"`

	// Variables is the variables field of Zabbix exports.
	// +listType=atomic
	// +optional
	Variables []ZabbixHTTPHeader `json:"variables,omitempty"`

	// Headers is the headers field of Zabbix exports.
	// +listType=atomic
	// +optional
	Headers []ZabbixHTTPHeader `json:"headers,omitempty"`

	// Status is the status field of Zabbix exports.
	// +optional
	Status ZabbixExportStatus `json:"status,omitempty"`

	// Authentication is the authentication field of Zabbix exports.
	// +optional
	Authentication ZabbixHTTPAuthentication `json:"authentication,omitempty"`

	// HTTPUser is the http_user field of Zabbix exports.
	// +optional
	HTTPUser string `json:"http_user,omitempty"`

	// HTTPPassword is the http_password field of Zabbix exports.
	// +optional
	HTTPPassword string `json:"http_password,omitempty"`

	// VerifyPeer is the verify_peer field of Zabbix exports.
	// +optional
	VerifyPeer ZabbixExportBoolean `json:"verify_peer,omitempty"`

	// VerifyHost is the verify_host field of Zabbix exports.
	// +optional
	VerifyHost ZabbixExportBoolean `json:"verify_host,omitempty"`

	// SSLCertFile is the ssl_cert_file field of Zabbix exports.
	// +optional
	SSLCertFile string `json:"ssl_cert_file,omitempty"`

	// SSLKeyFile is the ssl_key_file field of Zabbix exports.
	// +optional
	SSLKeyFile string `json:"ssl_key_file,omitempty"`

	// SSLKeyPassword is the ssl_key_password field of Zabbix exports.
	// +optional
	SSLKeyPassword string `json:"ssl_key_password,omitempty"`

	// Steps is the steps field of Zabbix exports.
	// +listType=atomic
	// +kubebuilder:validation:MinItems=1
	// +required
	Steps []ZabbixHTTPTestStep `json:"steps"`

	// Tags is the tags field of Zabbix exports.
	// +listType=atomic
	// +optional
	Tags []ZabbixTag `json:"tags,omitempty"`
}

// ZabbixHTTPTestStep is a step of a web scenario.
type ZabbixHTTPTestStep struct {
	// Name is the name field of Zabbix exports.
	// +required
	Name string `json:"name"`

	// URL is the url field of Zabbix exports.
	// +required
	URL string `json:"url"`

	// QueryFields is the query_fields field of Zabbix exports.
	// +listType=atomic
	// +optional
	QueryFields []ZabbixNameValue `json:"query_fields,omitempty"`

	// Posts is the posts field of Zabbix exports.
	// +kubebuilder:validation:Schemaless
	// +kubebuilder:pruning:PreserveUnknownFields
	// +optional
	Posts *apiextensionsv1.JSON `json:"posts,omitempty"`

	// Variables is the variables field of Zabbix exports.
	// +listType=atomic
	// +optional
	Variables []ZabbixHTTPHeader `json:"variables,omitempty"`

	// Headers is the headers field of Zabbix exports.
	// +listType=atomic
	// +optional
	Headers []ZabbixHTTPHeader `json:"headers,omitempty"`

	// FollowRedirects is the follow_redirects field of Zabbix exports.
	// +optional
	FollowRedirects ZabbixExportBoolean `json:"follow_redirects,omitempty"`

	// RetrieveMode is the retrieve_mode field of Zabbix exports.
	// +optional
	RetrieveMode ZabbixHTTPRetrieveMode `json:"retrieve_mode,omitempty"`

	// Timeout is the timeout field of Zabbix exports.
	// +optional
	Timeout string `json:"timeout,omitempty"`

	// Required is the required field of Zabbix exports.
	// +optional
	Required string `json:"required,omitempty"`

	// StatusCodes is the status_codes field of Zabbix exports.
	// +optional
	StatusCodes string `json:"status_codes,omitempty"`
}

// ZabbixDashboard is a template dashboard, as in Zabbix exports.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/templatedashboard/object
type ZabbixDashboard struct {
	// UUID is the universal identifier of the object, 32 lowercase hexadecimal characters. When
	// omitted, the operator derives a stable UUID from the template UUID and the identity of the object.
	// Not supported in hosts.
	// +optional
	UUID string `json:"uuid,omitempty"`

	// Name is the name field of Zabbix exports.
	// +required
	Name string `json:"name"`

	// DisplayPeriod is the display_period field of Zabbix exports.
	// +optional
	DisplayPeriod string `json:"display_period,omitempty"`

	// AutoStart is the auto_start field of Zabbix exports.
	// +optional
	AutoStart ZabbixExportBoolean `json:"auto_start,omitempty"`

	// Pages is the pages field of Zabbix exports.
	// +listType=atomic
	// +optional
	Pages []ZabbixDashboardPage `json:"pages,omitempty"`
}

// ZabbixDashboardPage is a page of a dashboard.
type ZabbixDashboardPage struct {
	// Name is the name field of Zabbix exports.
	// +optional
	Name string `json:"name,omitempty"`

	// DisplayPeriod is the display_period field of Zabbix exports.
	// +optional
	DisplayPeriod string `json:"display_period,omitempty"`

	// Widgets is the widgets field of Zabbix exports.
	// +listType=atomic
	// +optional
	Widgets []ZabbixDashboardWidget `json:"widgets,omitempty"`
}

// ZabbixDashboardWidget is a widget of a dashboard page.
type ZabbixDashboardWidget struct {
	// Type is the type field of Zabbix exports.
	// +required
	Type string `json:"type"`

	// Name is the name field of Zabbix exports.
	// +optional
	Name string `json:"name,omitempty"`

	// X is the x field of Zabbix exports.
	// +optional
	X string `json:"x,omitempty"`

	// Y is the y field of Zabbix exports.
	// +optional
	Y string `json:"y,omitempty"`

	// Width is the width field of Zabbix exports.
	// +optional
	Width string `json:"width,omitempty"`

	// Height is the height field of Zabbix exports.
	// +optional
	Height string `json:"height,omitempty"`

	// HideHeader is the hide_header field of Zabbix exports.
	// +optional
	HideHeader ZabbixExportBoolean `json:"hide_header,omitempty"`

	// Fields is the fields field of Zabbix exports.
	// +listType=atomic
	// +optional
	Fields []ZabbixDashboardWidgetField `json:"fields,omitempty"`
}

// ZabbixDashboardWidgetField is a field of a dashboard widget.
type ZabbixDashboardWidgetField struct {
	// Type is the type field of Zabbix exports.
	// +required
	Type ZabbixDashboardWidgetFieldType `json:"type"`

	// Name is the name field of Zabbix exports.
	// +required
	Name string `json:"name"`

	// Value is the value field of Zabbix exports.
	// +kubebuilder:validation:Schemaless
	// +kubebuilder:pruning:PreserveUnknownFields
	// +required
	Value apiextensionsv1.JSON `json:"value"`
}
