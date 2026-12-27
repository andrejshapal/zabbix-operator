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

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// ZabbixMediaTypeType is the type of a media type in Zabbix exports.
// +kubebuilder:validation:Enum=EMAIL;SCRIPT;SMS;WEBHOOK
type ZabbixMediaTypeType string

// Values of ZabbixMediaTypeType.
const (
	ZabbixMediaTypeEmail   ZabbixMediaTypeType = "EMAIL"
	ZabbixMediaTypeScript  ZabbixMediaTypeType = "SCRIPT"
	ZabbixMediaTypeSMS     ZabbixMediaTypeType = "SMS"
	ZabbixMediaTypeWebhook ZabbixMediaTypeType = "WEBHOOK"
)

// ZabbixMediaTypeProvider is the email provider of a media type in Zabbix exports.
// +kubebuilder:validation:Enum=GENERIC_SMTP;GMAIL;GMAIL_RELAY;OFFICE365;OFFICE365_RELAY
type ZabbixMediaTypeProvider string

// ZabbixSMTPSecurity is the SMTP connection security of a media type in Zabbix exports.
// +kubebuilder:validation:Enum=NONE;STARTTLS;SSL_OR_TLS
type ZabbixSMTPSecurity string

// ZabbixSMTPAuthentication is the SMTP authentication method of a media type in Zabbix exports.
// +kubebuilder:validation:Enum=NONE;PASSWORD;OAUTH
type ZabbixSMTPAuthentication string

// Values of ZabbixSMTPAuthentication.
const (
	ZabbixSMTPAuthenticationNone     ZabbixSMTPAuthentication = "NONE"
	ZabbixSMTPAuthenticationPassword ZabbixSMTPAuthentication = "PASSWORD"
	ZabbixSMTPAuthenticationOAuth    ZabbixSMTPAuthentication = "OAUTH"
)

// ZabbixMessageFormat is the message format of an email media type in Zabbix exports.
// +kubebuilder:validation:Enum=TEXT;HTML
type ZabbixMessageFormat string

// ZabbixEventSource is an event source in Zabbix exports.
// +kubebuilder:validation:Enum=TRIGGERS;DISCOVERY;AUTOREGISTRATION;INTERNAL;SERVICE
type ZabbixEventSource string

// ZabbixOperationMode is the operation mode of a message template in Zabbix exports.
// +kubebuilder:validation:Enum=PROBLEM;RECOVERY;UPDATE
type ZabbixOperationMode string

// ZabbixMediaTypeParameter is a script parameter, identified by sortorder, or a webhook
// parameter, identified by name.
// +kubebuilder:validation:XValidation:rule="has(self.name) != has(self.sortorder)",message="exactly one of name (webhook) and sortorder (script) must be set"
type ZabbixMediaTypeParameter struct {
	// Name is the name of a webhook parameter.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=255
	// +optional
	Name string `json:"name,omitempty"`

	// SortOrder is the position of a script parameter, starting with 0.
	// +kubebuilder:validation:Pattern=`^[0-9]+$`
	// +optional
	SortOrder string `json:"sortorder,omitempty"`

	// Value is the parameter value. Supports macros.
	// +kubebuilder:validation:MaxLength=2048
	// +optional
	Value string `json:"value,omitempty"`
}

// ZabbixMessageTemplate is a default message of a media type.
type ZabbixMessageTemplate struct {
	// EventSource is the event source of the message.
	// +required
	EventSource ZabbixEventSource `json:"event_source"`

	// OperationMode is the operation mode of the message.
	// +required
	OperationMode ZabbixOperationMode `json:"operation_mode"`

	// Subject is the message subject.
	// +kubebuilder:validation:MaxLength=255
	// +optional
	Subject string `json:"subject,omitempty"`

	// Message is the message text.
	// +kubebuilder:validation:MaxLength=65535
	// +optional
	Message string `json:"message,omitempty"`
}

// ZabbixMediaTypeSpec defines the desired state of a Zabbix media type. Apart from the operator
// fields (zabbixInstanceSelector, resyncPeriod, passwordFrom and clientSecretFrom), the fields
// use the format of a media type in Zabbix exports (zabbix_export.media_types[]), so that
// exported media types can be used with few changes. The secret password and client_secret
// fields of exports are replaced by passwordFrom and clientSecretFrom.
// +kubebuilder:validation:XValidation:rule="self.type == 'EMAIL' || (!has(self.smtp_server) && !has(self.smtp_email) && !has(self.smtp_helo) && !has(self.username) && !has(self.passwordFrom) && !has(self.clientSecretFrom))",message="SMTP properties can only be set for EMAIL media types"
// +kubebuilder:validation:XValidation:rule="!has(self.passwordFrom) || (has(self.smtp_authentication) && self.smtp_authentication == 'PASSWORD')",message="passwordFrom requires smtp_authentication PASSWORD"
// +kubebuilder:validation:XValidation:rule="!has(self.clientSecretFrom) || (has(self.smtp_authentication) && self.smtp_authentication == 'OAUTH')",message="clientSecretFrom requires smtp_authentication OAUTH"
// +kubebuilder:validation:XValidation:rule="self.type == 'SMS' ? has(self.gsm_modem) : !has(self.gsm_modem)",message="gsm_modem is required for SMS media types and cannot be set otherwise"
// +kubebuilder:validation:XValidation:rule="self.type == 'SCRIPT' ? has(self.script_name) : !has(self.script_name)",message="script_name is required for SCRIPT media types and cannot be set otherwise"
// +kubebuilder:validation:XValidation:rule="self.type == 'WEBHOOK' ? has(self.script) : !has(self.script)",message="script is required for WEBHOOK media types and cannot be set otherwise"
// +kubebuilder:validation:XValidation:rule="!has(self.parameters) || (self.type == 'WEBHOOK' && self.parameters.all(p, has(p.name))) || (self.type == 'SCRIPT' && self.parameters.all(p, has(p.sortorder)))",message="parameters require names for WEBHOOK and sortorder for SCRIPT media types"
type ZabbixMediaTypeSpec struct {
	ZabbixSyncSpec `json:",inline"`

	// Name is the name of the media type. Zabbix requires it to be unique; the operator finds
	// existing media types by name.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=100
	// +required
	Name string `json:"name"`

	// Type is the transport of the media type.
	// +required
	Type ZabbixMediaTypeType `json:"type"`

	// Provider is the email provider. EMAIL only.
	// +optional
	Provider ZabbixMediaTypeProvider `json:"provider,omitempty"`

	// SMTPServer is the SMTP server. EMAIL only.
	// +kubebuilder:validation:MaxLength=255
	// +optional
	SMTPServer string `json:"smtp_server,omitempty"`

	// SMTPPort is the SMTP server port. EMAIL only.
	// +kubebuilder:validation:Pattern=`^[0-9]{1,5}$`
	// +optional
	SMTPPort string `json:"smtp_port,omitempty"`

	// SMTPHelo is the SMTP HELO. EMAIL only.
	// +kubebuilder:validation:MaxLength=255
	// +optional
	SMTPHelo string `json:"smtp_helo,omitempty"`

	// SMTPEmail is the email address from which notifications are sent. EMAIL only.
	// +kubebuilder:validation:MaxLength=255
	// +optional
	SMTPEmail string `json:"smtp_email,omitempty"`

	// SMTPSecurity is the SMTP connection security. EMAIL only.
	// +optional
	SMTPSecurity ZabbixSMTPSecurity `json:"smtp_security,omitempty"`

	// SMTPVerifyHost enables SSL host verification. EMAIL only.
	// +optional
	SMTPVerifyHost ZabbixExportBoolean `json:"smtp_verify_host,omitempty"`

	// SMTPVerifyPeer enables SSL peer verification. EMAIL only.
	// +optional
	SMTPVerifyPeer ZabbixExportBoolean `json:"smtp_verify_peer,omitempty"`

	// SMTPAuthentication is the SMTP authentication method. EMAIL only.
	// +optional
	SMTPAuthentication ZabbixSMTPAuthentication `json:"smtp_authentication,omitempty"`

	// Username is the SMTP user name. EMAIL only.
	// +kubebuilder:validation:MaxLength=255
	// +optional
	Username string `json:"username,omitempty"`

	// PasswordFrom reads the SMTP password from a Secret in the operator namespace. Replaces the
	// password field of Zabbix exports. Requires smtp_authentication PASSWORD.
	// +optional
	PasswordFrom *ZabbixSecretValueSource `json:"passwordFrom,omitempty"`

	// MessageFormat is the message format. EMAIL only.
	// +optional
	MessageFormat ZabbixMessageFormat `json:"message_format,omitempty"`

	// ScriptName is the name of the alert script. SCRIPT only.
	// +kubebuilder:validation:MaxLength=255
	// +optional
	ScriptName string `json:"script_name,omitempty"`

	// Parameters are the script parameters (SCRIPT, by sortorder) or webhook parameters
	// (WEBHOOK, by name).
	// +kubebuilder:validation:MaxItems=256
	// +optional
	Parameters []ZabbixMediaTypeParameter `json:"parameters,omitempty"`

	// GSMModem is the serial device name of the GSM modem. SMS only.
	// +kubebuilder:validation:MaxLength=255
	// +optional
	GSMModem string `json:"gsm_modem,omitempty"`

	// RedirectionURL is the OAuth redirection URL. EMAIL with OAUTH only.
	// +kubebuilder:validation:MaxLength=2048
	// +optional
	RedirectionURL string `json:"redirection_url,omitempty"`

	// ClientID is the OAuth client ID. EMAIL with OAUTH only.
	// +kubebuilder:validation:MaxLength=255
	// +optional
	ClientID string `json:"client_id,omitempty"`

	// ClientSecretFrom reads the OAuth client secret from a Secret in the operator namespace.
	// Replaces the client_secret field of Zabbix exports. Requires smtp_authentication OAUTH.
	// OAuth access and refresh tokens are not part of exports and must be authorized in the
	// Zabbix frontend.
	// +optional
	ClientSecretFrom *ZabbixSecretValueSource `json:"clientSecretFrom,omitempty"`

	// AuthorizationURL is the OAuth authorization URL. EMAIL with OAUTH only.
	// +kubebuilder:validation:MaxLength=2048
	// +optional
	AuthorizationURL string `json:"authorization_url,omitempty"`

	// TokenURL is the OAuth token URL. EMAIL with OAUTH only.
	// +kubebuilder:validation:MaxLength=2048
	// +optional
	TokenURL string `json:"token_url,omitempty"`

	// Status enables or disables the media type.
	// +optional
	Status ZabbixExportStatus `json:"status,omitempty"`

	// MaxSessions is the maximum number of alerts processed in parallel (0 - unlimited).
	// +kubebuilder:validation:Pattern=`^[0-9]+$`
	// +optional
	MaxSessions string `json:"max_sessions,omitempty"`

	// Attempts is the maximum number of attempts to send an alert (1-100).
	// +kubebuilder:validation:Pattern=`^[0-9]+$`
	// +optional
	Attempts string `json:"attempts,omitempty"`

	// AttemptInterval is the interval between retry attempts, e.g. 10s (0-1h).
	// +kubebuilder:validation:MaxLength=32
	// +optional
	AttemptInterval string `json:"attempt_interval,omitempty"`

	// Script is the JavaScript code of the webhook. WEBHOOK only.
	// +optional
	Script string `json:"script,omitempty"`

	// Timeout is the JavaScript execution timeout of the webhook, e.g. 30s (1-60s). WEBHOOK only.
	// +kubebuilder:validation:MaxLength=32
	// +optional
	Timeout string `json:"timeout,omitempty"`

	// ProcessTags processes the returned JSON property values as event tags. WEBHOOK only.
	// +optional
	ProcessTags ZabbixExportBoolean `json:"process_tags,omitempty"`

	// ShowEventMenu includes an entry in the event menu. WEBHOOK only.
	// +optional
	ShowEventMenu ZabbixExportBoolean `json:"show_event_menu,omitempty"`

	// EventMenuURL is the URL of the event menu entry. WEBHOOK only.
	// +kubebuilder:validation:MaxLength=2048
	// +optional
	EventMenuURL string `json:"event_menu_url,omitempty"`

	// EventMenuName is the name of the event menu entry. WEBHOOK only.
	// +kubebuilder:validation:MaxLength=255
	// +optional
	EventMenuName string `json:"event_menu_name,omitempty"`

	// Description is the description of the media type.
	// +optional
	Description string `json:"description,omitempty"`

	// MessageTemplates are the default messages of the media type.
	// +kubebuilder:validation:MaxItems=15
	// +optional
	MessageTemplates []ZabbixMessageTemplate `json:"message_templates,omitempty"`
}

// ZabbixMediaTypeStatus defines the observed state of ZabbixMediaType.
type ZabbixMediaTypeStatus struct {
	ZabbixSyncStatus `json:",inline"`

	// Targets records the result and Zabbix identifier for each selected instance.
	// +listType=map
	// +listMapKey=namespace
	// +listMapKey=name
	Targets []ZabbixMediaTypeTargetStatus `json:"targets,omitempty"`
}

// ZabbixMediaTypeTargetStatus is the media type state in a single ZabbixInstance.
type ZabbixMediaTypeTargetStatus struct {
	ZabbixTargetStatus `json:",inline"`

	// MediaTypeID is the Zabbix ID of the media type.
	MediaTypeID string `json:"mediaTypeID,omitempty"`
	// SecretChecksum is a keyed checksum of the password and client secret last written to
	// Zabbix. Zabbix does not return them, so the checksum is used to detect Secret changes.
	// +optional
	SecretChecksum string `json:"secretChecksum,omitempty"`
}

// GetTargetStatus returns the synchronization result.
func (t ZabbixMediaTypeTargetStatus) GetTargetStatus() ZabbixTargetStatus {
	return t.ZabbixTargetStatus
}

// WithTargetStatus returns a copy with the given synchronization result.
func (t ZabbixMediaTypeTargetStatus) WithTargetStatus(status ZabbixTargetStatus) ZabbixMediaTypeTargetStatus {
	t.ZabbixTargetStatus = status
	return t
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster
// +kubebuilder:printcolumn:name="Media Type",type=string,JSONPath=".spec.name"
// +kubebuilder:printcolumn:name="Type",type=string,JSONPath=".spec.type"
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=".status.conditions[?(@.type=='Ready')].status"

// ZabbixMediaType is the Schema for the zabbixmediatypes API.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/mediatype/object
type ZabbixMediaType struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitzero"`

	Spec   ZabbixMediaTypeSpec   `json:"spec"`
	Status ZabbixMediaTypeStatus `json:"status,omitzero"`
}

// GetSyncSpec returns the instance selection and resynchronization settings.
func (m *ZabbixMediaType) GetSyncSpec() *ZabbixSyncSpec { return &m.Spec.ZabbixSyncSpec }

// GetSyncStatus returns the observed generation and conditions.
func (m *ZabbixMediaType) GetSyncStatus() *ZabbixSyncStatus { return &m.Status.ZabbixSyncStatus }

// GetTargets returns the per-instance results.
func (m *ZabbixMediaType) GetTargets() *[]ZabbixMediaTypeTargetStatus { return &m.Status.Targets }

// +kubebuilder:object:root=true

// ZabbixMediaTypeList contains a list of ZabbixMediaType.
type ZabbixMediaTypeList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []ZabbixMediaType `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &ZabbixMediaType{}, &ZabbixMediaTypeList{})
		return nil
	})
}
