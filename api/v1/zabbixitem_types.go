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

// ZabbixItemAuthType is a value of Zabbix exports.
// +kubebuilder:validation:Enum=NONE;BASIC;NTLM;KERBEROS;DIGEST;PASSWORD;PUBLIC_KEY
type ZabbixItemAuthType string

// Values of ZabbixItemAuthType.
const (
	ZabbixItemAuthTypeNone      ZabbixItemAuthType = "NONE"
	ZabbixItemAuthTypeBasic     ZabbixItemAuthType = "BASIC"
	ZabbixItemAuthTypeNtlm      ZabbixItemAuthType = "NTLM"
	ZabbixItemAuthTypeKerberos  ZabbixItemAuthType = "KERBEROS"
	ZabbixItemAuthTypeDigest    ZabbixItemAuthType = "DIGEST"
	ZabbixItemAuthTypePassword  ZabbixItemAuthType = "PASSWORD"
	ZabbixItemAuthTypePublicKey ZabbixItemAuthType = "PUBLIC_KEY"
)

// ZabbixHTTPPostType is a value of Zabbix exports.
// +kubebuilder:validation:Enum=RAW;JSON;XML
type ZabbixHTTPPostType string

// Values of ZabbixHTTPPostType.
const (
	ZabbixHTTPPostTypeRaw  ZabbixHTTPPostType = "RAW"
	ZabbixHTTPPostTypeJson ZabbixHTTPPostType = "JSON"
	ZabbixHTTPPostTypeXml  ZabbixHTTPPostType = "XML"
)

// ZabbixHTTPRequestMethod is a value of Zabbix exports.
// +kubebuilder:validation:Enum=GET;POST;PUT;HEAD
type ZabbixHTTPRequestMethod string

// Values of ZabbixHTTPRequestMethod.
const (
	ZabbixHTTPRequestMethodGet  ZabbixHTTPRequestMethod = "GET"
	ZabbixHTTPRequestMethodPost ZabbixHTTPRequestMethod = "POST"
	ZabbixHTTPRequestMethodPut  ZabbixHTTPRequestMethod = "PUT"
	ZabbixHTTPRequestMethodHead ZabbixHTTPRequestMethod = "HEAD"
)

// ZabbixItemType is a value of Zabbix exports.
// +kubebuilder:validation:Enum=ZABBIX_PASSIVE;TRAP;SIMPLE;INTERNAL;ZABBIX_ACTIVE;EXTERNAL;ODBC;IPMI;SSH;TELNET;CALCULATED;JMX;SNMP_TRAP;DEPENDENT;HTTP_AGENT;SNMP_AGENT;SCRIPT;BROWSER
type ZabbixItemType string

// Values of ZabbixItemType.
const (
	ZabbixItemTypeZabbixPassive ZabbixItemType = "ZABBIX_PASSIVE"
	ZabbixItemTypeTrap          ZabbixItemType = "TRAP"
	ZabbixItemTypeSimple        ZabbixItemType = "SIMPLE"
	ZabbixItemTypeInternal      ZabbixItemType = "INTERNAL"
	ZabbixItemTypeZabbixActive  ZabbixItemType = "ZABBIX_ACTIVE"
	ZabbixItemTypeExternal      ZabbixItemType = "EXTERNAL"
	ZabbixItemTypeOdbc          ZabbixItemType = "ODBC"
	ZabbixItemTypeIPMI          ZabbixItemType = "IPMI"
	ZabbixItemTypeSsh           ZabbixItemType = "SSH"
	ZabbixItemTypeTelnet        ZabbixItemType = "TELNET"
	ZabbixItemTypeCalculated    ZabbixItemType = "CALCULATED"
	ZabbixItemTypeJMX           ZabbixItemType = "JMX"
	ZabbixItemTypeSNMPTrap      ZabbixItemType = "SNMP_TRAP"
	ZabbixItemTypeDependent     ZabbixItemType = "DEPENDENT"
	ZabbixItemTypeHTTPAgent     ZabbixItemType = "HTTP_AGENT"
	ZabbixItemTypeSNMPAgent     ZabbixItemType = "SNMP_AGENT"
	ZabbixItemTypeScript        ZabbixItemType = "SCRIPT"
	ZabbixItemTypeBrowser       ZabbixItemType = "BROWSER"
)

// ZabbixItemValueType is a value of Zabbix exports.
// +kubebuilder:validation:Enum=FLOAT;CHAR;LOG;UNSIGNED;TEXT;BINARY
type ZabbixItemValueType string

// Values of ZabbixItemValueType.
const (
	ZabbixItemValueTypeFloat    ZabbixItemValueType = "FLOAT"
	ZabbixItemValueTypeChar     ZabbixItemValueType = "CHAR"
	ZabbixItemValueTypeLog      ZabbixItemValueType = "LOG"
	ZabbixItemValueTypeUnsigned ZabbixItemValueType = "UNSIGNED"
	ZabbixItemValueTypeText     ZabbixItemValueType = "TEXT"
	ZabbixItemValueTypeBinary   ZabbixItemValueType = "BINARY"
)

// ZabbixPreprocessingType is a value of Zabbix exports.
// +kubebuilder:validation:Enum=MULTIPLIER;RTRIM;LTRIM;TRIM;REGEX;BOOL_TO_DECIMAL;OCTAL_TO_DECIMAL;HEX_TO_DECIMAL;SIMPLE_CHANGE;CHANGE_PER_SECOND;XMLPATH;JSONPATH;IN_RANGE;MATCHES_REGEX;NOT_MATCHES_REGEX;CHECK_JSON_ERROR;CHECK_XML_ERROR;CHECK_REGEX_ERROR;CHECK_NOT_SUPPORTED;DISCARD_UNCHANGED;DISCARD_UNCHANGED_HEARTBEAT;JAVASCRIPT;PROMETHEUS_PATTERN;PROMETHEUS_TO_JSON;CSV_TO_JSON;STR_REPLACE;XML_TO_JSON;SNMP_WALK_VALUE;SNMP_WALK_TO_JSON;SNMP_GET_VALUE
type ZabbixPreprocessingType string

// Values of ZabbixPreprocessingType.
const (
	ZabbixPreprocessingTypeMultiplier                ZabbixPreprocessingType = "MULTIPLIER"
	ZabbixPreprocessingTypeRtrim                     ZabbixPreprocessingType = "RTRIM"
	ZabbixPreprocessingTypeLtrim                     ZabbixPreprocessingType = "LTRIM"
	ZabbixPreprocessingTypeTrim                      ZabbixPreprocessingType = "TRIM"
	ZabbixPreprocessingTypeRegex                     ZabbixPreprocessingType = "REGEX"
	ZabbixPreprocessingTypeBoolToDecimal             ZabbixPreprocessingType = "BOOL_TO_DECIMAL"
	ZabbixPreprocessingTypeOctalToDecimal            ZabbixPreprocessingType = "OCTAL_TO_DECIMAL"
	ZabbixPreprocessingTypeHexToDecimal              ZabbixPreprocessingType = "HEX_TO_DECIMAL"
	ZabbixPreprocessingTypeSimpleChange              ZabbixPreprocessingType = "SIMPLE_CHANGE"
	ZabbixPreprocessingTypeChangePerSecond           ZabbixPreprocessingType = "CHANGE_PER_SECOND"
	ZabbixPreprocessingTypeXmlpath                   ZabbixPreprocessingType = "XMLPATH"
	ZabbixPreprocessingTypeJsonpath                  ZabbixPreprocessingType = "JSONPATH"
	ZabbixPreprocessingTypeInRange                   ZabbixPreprocessingType = "IN_RANGE"
	ZabbixPreprocessingTypeMatchesRegex              ZabbixPreprocessingType = "MATCHES_REGEX"
	ZabbixPreprocessingTypeNotMatchesRegex           ZabbixPreprocessingType = "NOT_MATCHES_REGEX"
	ZabbixPreprocessingTypeCheckJsonError            ZabbixPreprocessingType = "CHECK_JSON_ERROR"
	ZabbixPreprocessingTypeCheckXmlError             ZabbixPreprocessingType = "CHECK_XML_ERROR"
	ZabbixPreprocessingTypeCheckRegexError           ZabbixPreprocessingType = "CHECK_REGEX_ERROR"
	ZabbixPreprocessingTypeCheckNotSupported         ZabbixPreprocessingType = "CHECK_NOT_SUPPORTED"
	ZabbixPreprocessingTypeDiscardUnchanged          ZabbixPreprocessingType = "DISCARD_UNCHANGED"
	ZabbixPreprocessingTypeDiscardUnchangedHeartbeat ZabbixPreprocessingType = "DISCARD_UNCHANGED_HEARTBEAT"
	ZabbixPreprocessingTypeJavascript                ZabbixPreprocessingType = "JAVASCRIPT"
	ZabbixPreprocessingTypePrometheusPattern         ZabbixPreprocessingType = "PROMETHEUS_PATTERN"
	ZabbixPreprocessingTypePrometheusToJson          ZabbixPreprocessingType = "PROMETHEUS_TO_JSON"
	ZabbixPreprocessingTypeCsvToJson                 ZabbixPreprocessingType = "CSV_TO_JSON"
	ZabbixPreprocessingTypeStrReplace                ZabbixPreprocessingType = "STR_REPLACE"
	ZabbixPreprocessingTypeXmlToJson                 ZabbixPreprocessingType = "XML_TO_JSON"
	ZabbixPreprocessingTypeSNMPWalkValue             ZabbixPreprocessingType = "SNMP_WALK_VALUE"
	ZabbixPreprocessingTypeSNMPWalkToJson            ZabbixPreprocessingType = "SNMP_WALK_TO_JSON"
	ZabbixPreprocessingTypeSNMPGetValue              ZabbixPreprocessingType = "SNMP_GET_VALUE"
)

// ZabbixPreprocessingErrorHandler is a value of Zabbix exports.
// +kubebuilder:validation:Enum=ORIGINAL_ERROR;DISCARD_VALUE;CUSTOM_VALUE;CUSTOM_ERROR
type ZabbixPreprocessingErrorHandler string

// Values of ZabbixPreprocessingErrorHandler.
const (
	ZabbixPreprocessingErrorHandlerOriginalError ZabbixPreprocessingErrorHandler = "ORIGINAL_ERROR"
	ZabbixPreprocessingErrorHandlerDiscardValue  ZabbixPreprocessingErrorHandler = "DISCARD_VALUE"
	ZabbixPreprocessingErrorHandlerCustomValue   ZabbixPreprocessingErrorHandler = "CUSTOM_VALUE"
	ZabbixPreprocessingErrorHandlerCustomError   ZabbixPreprocessingErrorHandler = "CUSTOM_ERROR"
)

// ZabbixHTTPOutputFormat is a value of Zabbix exports.
// +kubebuilder:validation:Enum=RAW;JSON
type ZabbixHTTPOutputFormat string

// Values of ZabbixHTTPOutputFormat.
const (
	ZabbixHTTPOutputFormatRaw  ZabbixHTTPOutputFormat = "RAW"
	ZabbixHTTPOutputFormatJson ZabbixHTTPOutputFormat = "JSON"
)

// ZabbixTriggerRecoveryMode is a value of Zabbix exports.
// +kubebuilder:validation:Enum=EXPRESSION;RECOVERY_EXPRESSION;NONE
type ZabbixTriggerRecoveryMode string

// Values of ZabbixTriggerRecoveryMode.
const (
	ZabbixTriggerRecoveryModeExpression         ZabbixTriggerRecoveryMode = "EXPRESSION"
	ZabbixTriggerRecoveryModeRecoveryExpression ZabbixTriggerRecoveryMode = "RECOVERY_EXPRESSION"
	ZabbixTriggerRecoveryModeNone               ZabbixTriggerRecoveryMode = "NONE"
)

// ZabbixTriggerCorrelationMode is a value of Zabbix exports.
// +kubebuilder:validation:Enum=DISABLED;TAG_VALUE
type ZabbixTriggerCorrelationMode string

// Values of ZabbixTriggerCorrelationMode.
const (
	ZabbixTriggerCorrelationModeDisabled ZabbixTriggerCorrelationMode = "DISABLED"
	ZabbixTriggerCorrelationModeTagValue ZabbixTriggerCorrelationMode = "TAG_VALUE"
)

// ZabbixTriggerSeverity is a value of Zabbix exports.
// +kubebuilder:validation:Enum=NOT_CLASSIFIED;INFO;WARNING;AVERAGE;HIGH;DISASTER
type ZabbixTriggerSeverity string

// Values of ZabbixTriggerSeverity.
const (
	ZabbixTriggerSeverityNotClassified ZabbixTriggerSeverity = "NOT_CLASSIFIED"
	ZabbixTriggerSeverityInfo          ZabbixTriggerSeverity = "INFO"
	ZabbixTriggerSeverityWarning       ZabbixTriggerSeverity = "WARNING"
	ZabbixTriggerSeverityAverage       ZabbixTriggerSeverity = "AVERAGE"
	ZabbixTriggerSeverityHigh          ZabbixTriggerSeverity = "HIGH"
	ZabbixTriggerSeverityDisaster      ZabbixTriggerSeverity = "DISASTER"
)

// ZabbixTriggerEventGeneration is a value of Zabbix exports.
// +kubebuilder:validation:Enum=SINGLE;MULTIPLE
type ZabbixTriggerEventGeneration string

// Values of ZabbixTriggerEventGeneration.
const (
	ZabbixTriggerEventGenerationSingle   ZabbixTriggerEventGeneration = "SINGLE"
	ZabbixTriggerEventGenerationMultiple ZabbixTriggerEventGeneration = "MULTIPLE"
)

// ZabbixDiscoverMode is a value of Zabbix exports.
// +kubebuilder:validation:Enum=DISCOVER;NO_DISCOVER
type ZabbixDiscoverMode string

// Values of ZabbixDiscoverMode.
const (
	ZabbixDiscoverModeDiscover   ZabbixDiscoverMode = "DISCOVER"
	ZabbixDiscoverModeNoDiscover ZabbixDiscoverMode = "NO_DISCOVER"
)

// ZabbixGraphType is a value of Zabbix exports.
// +kubebuilder:validation:Enum=NORMAL;STACKED;PIE;EXPLODED
type ZabbixGraphType string

// Values of ZabbixGraphType.
const (
	ZabbixGraphTypeNormal   ZabbixGraphType = "NORMAL"
	ZabbixGraphTypeStacked  ZabbixGraphType = "STACKED"
	ZabbixGraphTypePie      ZabbixGraphType = "PIE"
	ZabbixGraphTypeExploded ZabbixGraphType = "EXPLODED"
)

// ZabbixGraphYAxisType is a value of Zabbix exports.
// +kubebuilder:validation:Enum=CALCULATED;FIXED;ITEM
type ZabbixGraphYAxisType string

// Values of ZabbixGraphYAxisType.
const (
	ZabbixGraphYAxisTypeCalculated ZabbixGraphYAxisType = "CALCULATED"
	ZabbixGraphYAxisTypeFixed      ZabbixGraphYAxisType = "FIXED"
	ZabbixGraphYAxisTypeItem       ZabbixGraphYAxisType = "ITEM"
)

// ZabbixGraphItemDrawType is a value of Zabbix exports.
// +kubebuilder:validation:Enum=SINGLE_LINE;FILLED_REGION;BOLD_LINE;DOTTED_LINE;DASHED_LINE;GRADIENT_LINE
type ZabbixGraphItemDrawType string

// Values of ZabbixGraphItemDrawType.
const (
	ZabbixGraphItemDrawTypeSingleLine   ZabbixGraphItemDrawType = "SINGLE_LINE"
	ZabbixGraphItemDrawTypeFilledRegion ZabbixGraphItemDrawType = "FILLED_REGION"
	ZabbixGraphItemDrawTypeBoldLine     ZabbixGraphItemDrawType = "BOLD_LINE"
	ZabbixGraphItemDrawTypeDottedLine   ZabbixGraphItemDrawType = "DOTTED_LINE"
	ZabbixGraphItemDrawTypeDashedLine   ZabbixGraphItemDrawType = "DASHED_LINE"
	ZabbixGraphItemDrawTypeGradientLine ZabbixGraphItemDrawType = "GRADIENT_LINE"
)

// ZabbixGraphItemYAxisSide is a value of Zabbix exports.
// +kubebuilder:validation:Enum=LEFT;RIGHT
type ZabbixGraphItemYAxisSide string

// Values of ZabbixGraphItemYAxisSide.
const (
	ZabbixGraphItemYAxisSideLeft  ZabbixGraphItemYAxisSide = "LEFT"
	ZabbixGraphItemYAxisSideRight ZabbixGraphItemYAxisSide = "RIGHT"
)

// ZabbixGraphItemFunction is a value of Zabbix exports.
// +kubebuilder:validation:Enum=MIN;AVG;MAX;ALL;LAST
type ZabbixGraphItemFunction string

// Values of ZabbixGraphItemFunction.
const (
	ZabbixGraphItemFunctionMin  ZabbixGraphItemFunction = "MIN"
	ZabbixGraphItemFunctionAvg  ZabbixGraphItemFunction = "AVG"
	ZabbixGraphItemFunctionMax  ZabbixGraphItemFunction = "MAX"
	ZabbixGraphItemFunctionAll  ZabbixGraphItemFunction = "ALL"
	ZabbixGraphItemFunctionLast ZabbixGraphItemFunction = "LAST"
)

// ZabbixGraphItemType is a value of Zabbix exports.
// +kubebuilder:validation:Enum=SIMPLE;GRAPH_SUM
type ZabbixGraphItemType string

// Values of ZabbixGraphItemType.
const (
	ZabbixGraphItemTypeSimple   ZabbixGraphItemType = "SIMPLE"
	ZabbixGraphItemTypeGraphSum ZabbixGraphItemType = "GRAPH_SUM"
)

// ZabbixInventoryField is a value of Zabbix exports.
// +kubebuilder:validation:Enum=NONE;ALIAS;ASSET_TAG;CHASSIS;CONTACT;CONTRACT_NUMBER;DATE_HW_DECOMM;DATE_HW_EXPIRY;DATE_HW_INSTALL;DATE_HW_PURCHASE;DEPLOYMENT_STATUS;HARDWARE;HARDWARE_FULL;HOST_NETMASK;HOST_NETWORKS;HOST_ROUTER;HW_ARCH;INSTALLER_NAME;LOCATION;LOCATION_LAT;LOCATION_LON;MACADDRESS_A;MACADDRESS_B;MODEL;NAME;NOTES;OOB_IP;OOB_NETMASK;OOB_ROUTER;OS;OS_FULL;OS_SHORT;POC_1_CELL;POC_1_EMAIL;POC_1_NAME;POC_1_NOTES;POC_1_PHONE_A;POC_1_PHONE_B;POC_1_SCREEN;POC_2_CELL;POC_2_EMAIL;POC_2_NAME;POC_2_NOTES;POC_2_PHONE_A;POC_2_PHONE_B;POC_2_SCREEN;SERIALNO_A;SERIALNO_B;SITE_ADDRESS_A;SITE_ADDRESS_B;SITE_ADDRESS_C;SITE_CITY;SITE_COUNTRY;SITE_NOTES;SITE_RACK;SITE_STATE;SITE_ZIP;SOFTWARE;SOFTWARE_APP_A;SOFTWARE_APP_B;SOFTWARE_APP_C;SOFTWARE_APP_D;SOFTWARE_APP_E;SOFTWARE_FULL;TAG;TYPE;TYPE_FULL;URL_A;URL_B;URL_C;VENDOR
type ZabbixInventoryField string

// Values of ZabbixInventoryField.
const (
	ZabbixInventoryFieldNone             ZabbixInventoryField = "NONE"
	ZabbixInventoryFieldAlias            ZabbixInventoryField = "ALIAS"
	ZabbixInventoryFieldAssetTag         ZabbixInventoryField = "ASSET_TAG"
	ZabbixInventoryFieldChassis          ZabbixInventoryField = "CHASSIS"
	ZabbixInventoryFieldContact          ZabbixInventoryField = "CONTACT"
	ZabbixInventoryFieldContractNumber   ZabbixInventoryField = "CONTRACT_NUMBER"
	ZabbixInventoryFieldDateHwDecomm     ZabbixInventoryField = "DATE_HW_DECOMM"
	ZabbixInventoryFieldDateHwExpiry     ZabbixInventoryField = "DATE_HW_EXPIRY"
	ZabbixInventoryFieldDateHwInstall    ZabbixInventoryField = "DATE_HW_INSTALL"
	ZabbixInventoryFieldDateHwPurchase   ZabbixInventoryField = "DATE_HW_PURCHASE"
	ZabbixInventoryFieldDeploymentStatus ZabbixInventoryField = "DEPLOYMENT_STATUS"
	ZabbixInventoryFieldHardware         ZabbixInventoryField = "HARDWARE"
	ZabbixInventoryFieldHardwareFull     ZabbixInventoryField = "HARDWARE_FULL"
	ZabbixInventoryFieldHostNetmask      ZabbixInventoryField = "HOST_NETMASK"
	ZabbixInventoryFieldHostNetworks     ZabbixInventoryField = "HOST_NETWORKS"
	ZabbixInventoryFieldHostRouter       ZabbixInventoryField = "HOST_ROUTER"
	ZabbixInventoryFieldHwArch           ZabbixInventoryField = "HW_ARCH"
	ZabbixInventoryFieldInstallerName    ZabbixInventoryField = "INSTALLER_NAME"
	ZabbixInventoryFieldLocation         ZabbixInventoryField = "LOCATION"
	ZabbixInventoryFieldLocationLat      ZabbixInventoryField = "LOCATION_LAT"
	ZabbixInventoryFieldLocationLon      ZabbixInventoryField = "LOCATION_LON"
	ZabbixInventoryFieldMacaddressA      ZabbixInventoryField = "MACADDRESS_A"
	ZabbixInventoryFieldMacaddressB      ZabbixInventoryField = "MACADDRESS_B"
	ZabbixInventoryFieldModel            ZabbixInventoryField = "MODEL"
	ZabbixInventoryFieldName             ZabbixInventoryField = "NAME"
	ZabbixInventoryFieldNotes            ZabbixInventoryField = "NOTES"
	ZabbixInventoryFieldOobIP            ZabbixInventoryField = "OOB_IP"
	ZabbixInventoryFieldOobNetmask       ZabbixInventoryField = "OOB_NETMASK"
	ZabbixInventoryFieldOobRouter        ZabbixInventoryField = "OOB_ROUTER"
	ZabbixInventoryFieldOs               ZabbixInventoryField = "OS"
	ZabbixInventoryFieldOsFull           ZabbixInventoryField = "OS_FULL"
	ZabbixInventoryFieldOsShort          ZabbixInventoryField = "OS_SHORT"
	ZabbixInventoryFieldPoc1Cell         ZabbixInventoryField = "POC_1_CELL"
	ZabbixInventoryFieldPoc1Email        ZabbixInventoryField = "POC_1_EMAIL"
	ZabbixInventoryFieldPoc1Name         ZabbixInventoryField = "POC_1_NAME"
	ZabbixInventoryFieldPoc1Notes        ZabbixInventoryField = "POC_1_NOTES"
	ZabbixInventoryFieldPoc1PhoneA       ZabbixInventoryField = "POC_1_PHONE_A"
	ZabbixInventoryFieldPoc1PhoneB       ZabbixInventoryField = "POC_1_PHONE_B"
	ZabbixInventoryFieldPoc1Screen       ZabbixInventoryField = "POC_1_SCREEN"
	ZabbixInventoryFieldPoc2Cell         ZabbixInventoryField = "POC_2_CELL"
	ZabbixInventoryFieldPoc2Email        ZabbixInventoryField = "POC_2_EMAIL"
	ZabbixInventoryFieldPoc2Name         ZabbixInventoryField = "POC_2_NAME"
	ZabbixInventoryFieldPoc2Notes        ZabbixInventoryField = "POC_2_NOTES"
	ZabbixInventoryFieldPoc2PhoneA       ZabbixInventoryField = "POC_2_PHONE_A"
	ZabbixInventoryFieldPoc2PhoneB       ZabbixInventoryField = "POC_2_PHONE_B"
	ZabbixInventoryFieldPoc2Screen       ZabbixInventoryField = "POC_2_SCREEN"
	ZabbixInventoryFieldSerialnoA        ZabbixInventoryField = "SERIALNO_A"
	ZabbixInventoryFieldSerialnoB        ZabbixInventoryField = "SERIALNO_B"
	ZabbixInventoryFieldSiteAddressA     ZabbixInventoryField = "SITE_ADDRESS_A"
	ZabbixInventoryFieldSiteAddressB     ZabbixInventoryField = "SITE_ADDRESS_B"
	ZabbixInventoryFieldSiteAddressC     ZabbixInventoryField = "SITE_ADDRESS_C"
	ZabbixInventoryFieldSiteCity         ZabbixInventoryField = "SITE_CITY"
	ZabbixInventoryFieldSiteCountry      ZabbixInventoryField = "SITE_COUNTRY"
	ZabbixInventoryFieldSiteNotes        ZabbixInventoryField = "SITE_NOTES"
	ZabbixInventoryFieldSiteRack         ZabbixInventoryField = "SITE_RACK"
	ZabbixInventoryFieldSiteState        ZabbixInventoryField = "SITE_STATE"
	ZabbixInventoryFieldSiteZip          ZabbixInventoryField = "SITE_ZIP"
	ZabbixInventoryFieldSoftware         ZabbixInventoryField = "SOFTWARE"
	ZabbixInventoryFieldSoftwareAppA     ZabbixInventoryField = "SOFTWARE_APP_A"
	ZabbixInventoryFieldSoftwareAppB     ZabbixInventoryField = "SOFTWARE_APP_B"
	ZabbixInventoryFieldSoftwareAppC     ZabbixInventoryField = "SOFTWARE_APP_C"
	ZabbixInventoryFieldSoftwareAppD     ZabbixInventoryField = "SOFTWARE_APP_D"
	ZabbixInventoryFieldSoftwareAppE     ZabbixInventoryField = "SOFTWARE_APP_E"
	ZabbixInventoryFieldSoftwareFull     ZabbixInventoryField = "SOFTWARE_FULL"
	ZabbixInventoryFieldTag              ZabbixInventoryField = "TAG"
	ZabbixInventoryFieldType             ZabbixInventoryField = "TYPE"
	ZabbixInventoryFieldTypeFull         ZabbixInventoryField = "TYPE_FULL"
	ZabbixInventoryFieldURLA             ZabbixInventoryField = "URL_A"
	ZabbixInventoryFieldURLB             ZabbixInventoryField = "URL_B"
	ZabbixInventoryFieldURLC             ZabbixInventoryField = "URL_C"
	ZabbixInventoryFieldVendor           ZabbixInventoryField = "VENDOR"
)

// ZabbixItemCheck are the data collection fields shared by items, item prototypes and discovery rules.
type ZabbixItemCheck struct {
	// InterfaceRef is the interface_ref field of Zabbix exports: the interface_ref of the host
	// interface the check uses, e.g. if1. Supported in hosts only.
	// +optional
	InterfaceRef string `json:"interface_ref,omitempty"`

	// SNMPOID is the snmp_oid field of Zabbix exports.
	// +optional
	SNMPOID string `json:"snmp_oid,omitempty"`

	// Key is the key field of Zabbix exports.
	// +required
	Key string `json:"key"`

	// Delay is the delay field of Zabbix exports.
	// +optional
	Delay string `json:"delay,omitempty"`

	// Status is the status field of Zabbix exports.
	// +optional
	Status ZabbixExportStatus `json:"status,omitempty"`

	// AllowTraps is the allow_traps field of Zabbix exports.
	// +optional
	AllowTraps ZabbixExportBoolean `json:"allow_traps,omitempty"`

	// AllowedHosts is the allowed_hosts field of Zabbix exports.
	// +optional
	AllowedHosts string `json:"allowed_hosts,omitempty"`

	// Params is the params field of Zabbix exports.
	// +optional
	Params string `json:"params,omitempty"`

	// IPMISensor is the ipmi_sensor field of Zabbix exports.
	// +optional
	IPMISensor string `json:"ipmi_sensor,omitempty"`

	// AuthType is the authtype field of Zabbix exports.
	// +optional
	AuthType ZabbixItemAuthType `json:"authtype,omitempty"`

	// Username is the username field of Zabbix exports.
	// +optional
	Username string `json:"username,omitempty"`

	// Password is the password field of Zabbix exports.
	// +optional
	Password string `json:"password,omitempty"`

	// PublicKey is the publickey field of Zabbix exports.
	// +optional
	PublicKey string `json:"publickey,omitempty"`

	// PrivateKey is the privatekey field of Zabbix exports.
	// +optional
	PrivateKey string `json:"privatekey,omitempty"`

	// Description is the description field of Zabbix exports.
	// +optional
	Description string `json:"description,omitempty"`

	// JMXEndpoint is the jmx_endpoint field of Zabbix exports.
	// +optional
	JMXEndpoint string `json:"jmx_endpoint,omitempty"`

	// MasterItem is the master_item field of Zabbix exports.
	// +optional
	MasterItem *ZabbixItemKeyReference `json:"master_item,omitempty"`

	// Timeout is the timeout field of Zabbix exports.
	// +optional
	Timeout string `json:"timeout,omitempty"`

	// URL is the url field of Zabbix exports.
	// +optional
	URL string `json:"url,omitempty"`

	// QueryFields is the query_fields field of Zabbix exports.
	// +listType=atomic
	// +optional
	QueryFields []ZabbixNameValue `json:"query_fields,omitempty"`

	// Parameters is the parameters field of Zabbix exports.
	// +listType=atomic
	// +optional
	Parameters []ZabbixNameValue `json:"parameters,omitempty"`

	// StatusCodes is the status_codes field of Zabbix exports.
	// +optional
	StatusCodes string `json:"status_codes,omitempty"`

	// FollowRedirects is the follow_redirects field of Zabbix exports.
	// +optional
	FollowRedirects ZabbixExportBoolean `json:"follow_redirects,omitempty"`

	// PostType is the post_type field of Zabbix exports.
	// +optional
	PostType ZabbixHTTPPostType `json:"post_type,omitempty"`

	// Posts is the posts field of Zabbix exports.
	// +optional
	Posts string `json:"posts,omitempty"`

	// HTTPProxy is the http_proxy field of Zabbix exports.
	// +optional
	HTTPProxy string `json:"http_proxy,omitempty"`

	// Headers is the headers field of Zabbix exports.
	// +listType=atomic
	// +optional
	Headers []ZabbixHTTPHeader `json:"headers,omitempty"`

	// RetrieveMode is the retrieve_mode field of Zabbix exports.
	// +optional
	RetrieveMode ZabbixHTTPRetrieveMode `json:"retrieve_mode,omitempty"`

	// RequestMethod is the request_method field of Zabbix exports.
	// +optional
	RequestMethod ZabbixHTTPRequestMethod `json:"request_method,omitempty"`

	// SSLCertFile is the ssl_cert_file field of Zabbix exports.
	// +optional
	SSLCertFile string `json:"ssl_cert_file,omitempty"`

	// SSLKeyFile is the ssl_key_file field of Zabbix exports.
	// +optional
	SSLKeyFile string `json:"ssl_key_file,omitempty"`

	// SSLKeyPassword is the ssl_key_password field of Zabbix exports.
	// +optional
	SSLKeyPassword string `json:"ssl_key_password,omitempty"`

	// VerifyPeer is the verify_peer field of Zabbix exports.
	// +optional
	VerifyPeer ZabbixExportBoolean `json:"verify_peer,omitempty"`

	// VerifyHost is the verify_host field of Zabbix exports.
	// +optional
	VerifyHost ZabbixExportBoolean `json:"verify_host,omitempty"`
}

// ZabbixItemBase are the fields shared by items and item prototypes.
type ZabbixItemBase struct {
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
	Type ZabbixItemType `json:"type,omitempty"`

	ZabbixItemCheck `json:",inline"`

	// History is the history field of Zabbix exports.
	// +optional
	History string `json:"history,omitempty"`

	// ValueType is the value_type field of Zabbix exports.
	// +optional
	ValueType ZabbixItemValueType `json:"value_type,omitempty"`

	// Trends is the trends field of Zabbix exports.
	// +optional
	Trends string `json:"trends,omitempty"`

	// Units is the units field of Zabbix exports.
	// +optional
	Units string `json:"units,omitempty"`

	// Valuemap is the valuemap field of Zabbix exports.
	// +optional
	Valuemap *ZabbixNameReference `json:"valuemap,omitempty"`

	// LogTimeFmt is the logtimefmt field of Zabbix exports.
	// +optional
	LogTimeFmt string `json:"logtimefmt,omitempty"`

	// Preprocessing is the preprocessing field of Zabbix exports.
	// +listType=atomic
	// +optional
	Preprocessing []ZabbixPreprocessingStep `json:"preprocessing,omitempty"`

	// OutputFormat is the output_format field of Zabbix exports.
	// +optional
	OutputFormat ZabbixHTTPOutputFormat `json:"output_format,omitempty"`

	// Tags is the tags field of Zabbix exports.
	// +listType=atomic
	// +optional
	Tags []ZabbixTag `json:"tags,omitempty"`
}

// ZabbixItem is an item of a template or host, as in Zabbix exports.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/item/object
type ZabbixItem struct {
	ZabbixItemBase `json:",inline"`

	// InventoryLink is the inventory_link field of Zabbix exports.
	// +optional
	InventoryLink ZabbixInventoryField `json:"inventory_link,omitempty"`

	// Triggers is the triggers field of Zabbix exports.
	// +listType=atomic
	// +optional
	Triggers []ZabbixTrigger `json:"triggers,omitempty"`
}

// ZabbixItemPrototype is an item prototype of a discovery rule, as in Zabbix exports.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/itemprototype/object
type ZabbixItemPrototype struct {
	ZabbixItemBase `json:",inline"`

	// Discover is the discover field of Zabbix exports.
	// +optional
	Discover ZabbixDiscoverMode `json:"discover,omitempty"`

	// TriggerPrototypes is the trigger_prototypes field of Zabbix exports.
	// +listType=atomic
	// +optional
	TriggerPrototypes []ZabbixTriggerPrototype `json:"trigger_prototypes,omitempty"`
}

// ZabbixPreprocessingStep is a preprocessing step of an item or item prototype.
type ZabbixPreprocessingStep struct {
	// Type is the type field of Zabbix exports.
	// +required
	Type ZabbixPreprocessingType `json:"type"`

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

// ZabbixTrigger is a trigger, as in Zabbix exports.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/trigger/object
type ZabbixTrigger struct {
	// UUID is the universal identifier of the object, 32 lowercase hexadecimal characters. When
	// omitted, the operator derives a stable UUID from the template UUID and the identity of the object.
	// Not supported in hosts.
	// +optional
	UUID string `json:"uuid,omitempty"`

	// Expression is the expression field of Zabbix exports.
	// +required
	Expression string `json:"expression"`

	// RecoveryMode is the recovery_mode field of Zabbix exports.
	// +optional
	RecoveryMode ZabbixTriggerRecoveryMode `json:"recovery_mode,omitempty"`

	// RecoveryExpression is the recovery_expression field of Zabbix exports.
	// +optional
	RecoveryExpression string `json:"recovery_expression,omitempty"`

	// CorrelationMode is the correlation_mode field of Zabbix exports.
	// +optional
	CorrelationMode ZabbixTriggerCorrelationMode `json:"correlation_mode,omitempty"`

	// CorrelationTag is the correlation_tag field of Zabbix exports.
	// +optional
	CorrelationTag string `json:"correlation_tag,omitempty"`

	// Name is the name field of Zabbix exports.
	// +required
	Name string `json:"name"`

	// EventName is the event_name field of Zabbix exports.
	// +optional
	EventName string `json:"event_name,omitempty"`

	// OpData is the opdata field of Zabbix exports.
	// +optional
	OpData string `json:"opdata,omitempty"`

	// URLName is the url_name field of Zabbix exports.
	// +optional
	URLName string `json:"url_name,omitempty"`

	// URL is the url field of Zabbix exports.
	// +optional
	URL string `json:"url,omitempty"`

	// Status is the status field of Zabbix exports.
	// +optional
	Status ZabbixExportStatus `json:"status,omitempty"`

	// Priority is the priority field of Zabbix exports.
	// +optional
	Priority ZabbixTriggerSeverity `json:"priority,omitempty"`

	// Description is the description field of Zabbix exports.
	// +optional
	Description string `json:"description,omitempty"`

	// Type is the type field of Zabbix exports.
	// +optional
	Type ZabbixTriggerEventGeneration `json:"type,omitempty"`

	// ManualClose is the manual_close field of Zabbix exports.
	// +optional
	ManualClose ZabbixExportBoolean `json:"manual_close,omitempty"`

	// Dependencies is the dependencies field of Zabbix exports.
	// +listType=atomic
	// +optional
	Dependencies []ZabbixTriggerDependency `json:"dependencies,omitempty"`

	// Tags is the tags field of Zabbix exports.
	// +listType=atomic
	// +optional
	Tags []ZabbixTag `json:"tags,omitempty"`
}

// ZabbixTriggerPrototype is a trigger prototype of a discovery rule, as in Zabbix exports.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/triggerprototype/object
type ZabbixTriggerPrototype struct {
	ZabbixTrigger `json:",inline"`

	// Discover is the discover field of Zabbix exports.
	// +optional
	Discover ZabbixDiscoverMode `json:"discover,omitempty"`
}

// ZabbixTriggerDependency identifies a trigger that the trigger depends on.
type ZabbixTriggerDependency struct {
	// Name is the name field of Zabbix exports.
	// +required
	Name string `json:"name"`

	// Expression is the expression field of Zabbix exports.
	// +required
	Expression string `json:"expression"`

	// RecoveryExpression is the recovery_expression field of Zabbix exports.
	// +optional
	RecoveryExpression string `json:"recovery_expression,omitempty"`
}

// ZabbixGraph is a graph, as in Zabbix exports.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/graph/object
type ZabbixGraph struct {
	// UUID is the universal identifier of the object, 32 lowercase hexadecimal characters. When
	// omitted, the operator derives a stable UUID from the template UUID and the identity of the object.
	// Not supported in hosts.
	// +optional
	UUID string `json:"uuid,omitempty"`

	// Name is the name field of Zabbix exports.
	// +required
	Name string `json:"name"`

	// Width is the width field of Zabbix exports.
	// +optional
	Width string `json:"width,omitempty"`

	// Height is the height field of Zabbix exports.
	// +optional
	Height string `json:"height,omitempty"`

	// YAxisMin is the yaxismin field of Zabbix exports.
	// +optional
	YAxisMin string `json:"yaxismin,omitempty"`

	// YAxisMax is the yaxismax field of Zabbix exports.
	// +optional
	YAxisMax string `json:"yaxismax,omitempty"`

	// ShowWorkPeriod is the show_work_period field of Zabbix exports.
	// +optional
	ShowWorkPeriod ZabbixExportBoolean `json:"show_work_period,omitempty"`

	// ShowTriggers is the show_triggers field of Zabbix exports.
	// +optional
	ShowTriggers ZabbixExportBoolean `json:"show_triggers,omitempty"`

	// Type is the type field of Zabbix exports.
	// +optional
	Type ZabbixGraphType `json:"type,omitempty"`

	// ShowLegend is the show_legend field of Zabbix exports.
	// +optional
	ShowLegend ZabbixExportBoolean `json:"show_legend,omitempty"`

	// Show3D is the show_3d field of Zabbix exports.
	// +optional
	Show3D ZabbixExportBoolean `json:"show_3d,omitempty"`

	// PercentLeft is the percent_left field of Zabbix exports.
	// +optional
	PercentLeft string `json:"percent_left,omitempty"`

	// PercentRight is the percent_right field of Zabbix exports.
	// +optional
	PercentRight string `json:"percent_right,omitempty"`

	// YMinType1 is the ymin_type_1 field of Zabbix exports.
	// +optional
	YMinType1 ZabbixGraphYAxisType `json:"ymin_type_1,omitempty"`

	// YMinItem1 is the ymin_item_1 field of Zabbix exports.
	// +optional
	YMinItem1 *ZabbixGraphItemReference `json:"ymin_item_1,omitempty"`

	// YMaxType1 is the ymax_type_1 field of Zabbix exports.
	// +optional
	YMaxType1 ZabbixGraphYAxisType `json:"ymax_type_1,omitempty"`

	// YMaxItem1 is the ymax_item_1 field of Zabbix exports.
	// +optional
	YMaxItem1 *ZabbixGraphItemReference `json:"ymax_item_1,omitempty"`

	// GraphItems is the graph_items field of Zabbix exports.
	// +listType=atomic
	// +kubebuilder:validation:MinItems=1
	// +required
	GraphItems []ZabbixGraphItem `json:"graph_items"`
}

// ZabbixGraphPrototype is a graph prototype of a discovery rule, as in Zabbix exports.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/graphprototype/object
type ZabbixGraphPrototype struct {
	ZabbixGraph `json:",inline"`

	// Discover is the discover field of Zabbix exports.
	// +optional
	Discover ZabbixDiscoverMode `json:"discover,omitempty"`
}

// ZabbixGraphItem is an item displayed in a graph.
type ZabbixGraphItem struct {
	// SortOrder is the sortorder field of Zabbix exports.
	// +optional
	SortOrder string `json:"sortorder,omitempty"`

	// DrawType is the drawtype field of Zabbix exports.
	// +optional
	DrawType ZabbixGraphItemDrawType `json:"drawtype,omitempty"`

	// Color is the color field of Zabbix exports.
	// +optional
	Color string `json:"color,omitempty"`

	// YAxisSide is the yaxisside field of Zabbix exports.
	// +optional
	YAxisSide ZabbixGraphItemYAxisSide `json:"yaxisside,omitempty"`

	// CalcFnc is the calc_fnc field of Zabbix exports.
	// +optional
	CalcFnc ZabbixGraphItemFunction `json:"calc_fnc,omitempty"`

	// Type is the type field of Zabbix exports.
	// +optional
	Type ZabbixGraphItemType `json:"type,omitempty"`

	// Item is the item field of Zabbix exports.
	// +required
	Item ZabbixGraphItemReference `json:"item"`
}

// ZabbixGraphItemReference identifies an item by the technical name of its template or host and its key.
type ZabbixGraphItemReference struct {
	// Host is the host field of Zabbix exports.
	// +required
	Host string `json:"host"`

	// Key is the key field of Zabbix exports.
	// +required
	Key string `json:"key"`
}
