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

// ZabbixAuthenticationType is the default frontend authentication method.
// +kubebuilder:validation:Enum=Internal;LDAP
type ZabbixAuthenticationType string

// Values of ZabbixAuthenticationType.
const (
	ZabbixAuthenticationInternal ZabbixAuthenticationType = "Internal"
	ZabbixAuthenticationLDAP     ZabbixAuthenticationType = "LDAP"
)

// ZabbixLoginForm is the default login form of the frontend.
// +kubebuilder:validation:Enum=Zabbix;HTTP
type ZabbixLoginForm string

// Values of ZabbixLoginForm.
const (
	ZabbixLoginFormZabbix ZabbixLoginForm = "Zabbix"
	ZabbixLoginFormHTTP   ZabbixLoginForm = "HTTP"
)

// ZabbixAuthentication defines the authentication settings of a Zabbix instance. When it is set,
// the operator owns all settings: settings that are not specified are reset to the Zabbix
// defaults. Optional features (http, ldap, saml and mfa) are enabled when their section is set.
// +kubebuilder:validation:XValidation:rule="!has(self.defaultAuthentication) || self.defaultAuthentication != 'LDAP' || has(self.ldap)",message="defaultAuthentication LDAP requires ldap"
// +kubebuilder:validation:XValidation:rule="!((has(self.ldap) && has(self.ldap.provisioning) && self.ldap.provisioning) || (has(self.saml) && has(self.saml.provisioning) && self.saml.provisioning)) || has(self.deprovisionedUserGroupRef)",message="deprovisionedUserGroupRef is required when LDAP or SAML provisioning is enabled"
type ZabbixAuthentication struct {
	// DefaultAuthentication is the authentication method of user groups with frontend access
	// SystemDefault.
	// +kubebuilder:default=Internal
	// +optional
	DefaultAuthentication ZabbixAuthenticationType `json:"defaultAuthentication,omitempty"`

	// PasswordPolicy defines the requirements for passwords of internal users.
	// +kubebuilder:default={}
	// +optional
	PasswordPolicy *ZabbixPasswordPolicy `json:"passwordPolicy,omitempty"`

	// HTTP enables HTTP authentication. Requires $ALLOW_HTTP_AUTH in the frontend configuration.
	// +optional
	HTTP *ZabbixFrontendHTTPAuthentication `json:"http,omitempty"`

	// LDAP enables LDAP authentication.
	// +optional
	LDAP *ZabbixLDAPAuthentication `json:"ldap,omitempty"`

	// SAML enables SAML authentication.
	// +optional
	SAML *ZabbixSAMLAuthentication `json:"saml,omitempty"`

	// DeprovisionedUserGroupRef names the ZabbixUserGroup that provisioned users are moved to
	// when they are deprovisioned. The user group must be disabled.
	// +optional
	DeprovisionedUserGroupRef *ZabbixUserGroupReference `json:"deprovisionedUserGroupRef,omitempty"`

	// MFA enables multi-factor authentication for all configured MFA methods.
	// +optional
	MFA *ZabbixMFAAuthentication `json:"mfa,omitempty"`
}

// ZabbixPasswordPolicy defines the password requirements of internal users.
type ZabbixPasswordPolicy struct {
	// MinLength is the minimum password length.
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=70
	// +kubebuilder:default=8
	// +optional
	MinLength int32 `json:"minLength,omitempty"`

	// RequireMixedCase requires uppercase and lowercase Latin letters.
	// +optional
	RequireMixedCase bool `json:"requireMixedCase,omitempty"`

	// RequireDigits requires digits.
	// +optional
	RequireDigits bool `json:"requireDigits,omitempty"`

	// RequireSpecialCharacters requires special characters.
	// +optional
	RequireSpecialCharacters bool `json:"requireSpecialCharacters,omitempty"`

	// AvoidEasyToGuess rejects commonly used passwords and derivations of "Zabbix" or of the
	// user's name, surname or username.
	// +kubebuilder:default=true
	// +optional
	AvoidEasyToGuess *bool `json:"avoidEasyToGuess,omitempty"`
}

// ZabbixFrontendHTTPAuthentication configures HTTP authentication.
type ZabbixFrontendHTTPAuthentication struct {
	// LoginForm is the default login form.
	// +kubebuilder:default=Zabbix
	// +optional
	LoginForm ZabbixLoginForm `json:"loginForm,omitempty"`

	// StripDomains are the domain names removed from the user names.
	// +kubebuilder:validation:items:MinLength=1
	// +kubebuilder:validation:items:Pattern=`^[^,]+$`
	// +listType=atomic
	// +optional
	StripDomains []string `json:"stripDomains,omitempty"`

	// CaseSensitive enables case-sensitive login.
	// +kubebuilder:default=true
	// +optional
	CaseSensitive *bool `json:"caseSensitive,omitempty"`
}

// ZabbixLDAPAuthentication configures LDAP authentication.
type ZabbixLDAPAuthentication struct {
	// UserDirectory is the name of the default LDAP user directory in Zabbix. User directories
	// are not managed by the operator and must exist in every selected instance.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=128
	// +required
	UserDirectory string `json:"userDirectory"`

	// CaseSensitive enables case-sensitive login.
	// +kubebuilder:default=true
	// +optional
	CaseSensitive *bool `json:"caseSensitive,omitempty"`

	// Provisioning enables just-in-time provisioning for the configured LDAP user directories.
	// +optional
	Provisioning bool `json:"provisioning,omitempty"`

	// ProvisionInterval is the interval between provisioning requests for logged-in users,
	// e.g. 1h. The minimum is 1h.
	// +kubebuilder:default="1h"
	// +kubebuilder:validation:MinLength=1
	// +optional
	ProvisionInterval string `json:"provisionInterval,omitempty"`
}

// ZabbixSAMLAuthentication configures SAML authentication.
type ZabbixSAMLAuthentication struct {
	// CaseSensitive enables case-sensitive login.
	// +kubebuilder:default=true
	// +optional
	CaseSensitive *bool `json:"caseSensitive,omitempty"`

	// Provisioning enables just-in-time provisioning for the configured SAML user directories.
	// +optional
	Provisioning bool `json:"provisioning,omitempty"`
}

// ZabbixMFAAuthentication configures multi-factor authentication.
type ZabbixMFAAuthentication struct {
	// DefaultMethod is the name of the default MFA method in Zabbix for user groups with MFA
	// enabled. MFA methods are not managed by the operator and must exist in every instance.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=128
	// +required
	DefaultMethod string `json:"defaultMethod"`
}
