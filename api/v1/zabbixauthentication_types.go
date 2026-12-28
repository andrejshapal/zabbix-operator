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

import corev1 "k8s.io/api/core/v1"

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
	// UserDirectory is the name of the default LDAP user directory in Zabbix. It is one of
	// userDirectories or a user directory created outside the operator, which must then exist in
	// the instance.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=128
	// +required
	UserDirectory string `json:"userDirectory"`

	// UserDirectories are the LDAP user directories managed by the operator. They are created
	// before the authentication settings are applied and deleted when they are removed from the
	// list. User directories that were never listed are not touched.
	// +listType=map
	// +listMapKey=name
	// +kubebuilder:validation:MaxItems=64
	// +optional
	UserDirectories []ZabbixLDAPUserDirectory `json:"userDirectories,omitempty"`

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

// ZabbixLDAPUserDirectory is an LDAP user directory.
// https://www.zabbix.com/documentation/current/en/manual/api/reference/userdirectory/object
type ZabbixLDAPUserDirectory struct {
	// Name is the unique name of the user directory in Zabbix.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=128
	// +required
	Name string `json:"name"`

	// Description of the user directory.
	// +optional
	Description string `json:"description,omitempty"`

	// Host is the LDAP server, e.g. ldap.example.com or ldaps://ldap.example.com.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=255
	// +required
	Host string `json:"host"`

	// Port is the port of the LDAP server.
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=65535
	// +kubebuilder:default=389
	// +optional
	Port int32 `json:"port,omitempty"`

	// BaseDN is the base path to search accounts in, e.g. ou=Users,dc=example,dc=org.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=255
	// +required
	BaseDN string `json:"baseDN"`

	// SearchAttribute is the LDAP account attribute matched against the user name, e.g. uid.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=128
	// +required
	SearchAttribute string `json:"searchAttribute"`

	// BindDN is the LDAP account used to bind and search. Anonymous binding is used when empty.
	// +kubebuilder:validation:MaxLength=255
	// +optional
	BindDN string `json:"bindDN,omitempty"`

	// BindPasswordSecretKeyRef selects the password of BindDN in a Secret in the namespace of the
	// ZabbixInstance. Zabbix does not return it, so it is only written when the value changes.
	// +optional
	BindPasswordSecretKeyRef *corev1.SecretKeySelector `json:"bindPasswordSecretKeyRef,omitempty"`

	// SearchFilter is a custom search filter, e.g. (%{attr}=%{user}).
	// +kubebuilder:validation:MaxLength=255
	// +optional
	SearchFilter string `json:"searchFilter,omitempty"`

	// StartTLS enables StartTLS. Not supported with ldaps:// hosts.
	// +optional
	StartTLS bool `json:"startTLS,omitempty"`

	// Provisioning enables provisioning of users from this user directory. Users are provisioned
	// on login when spec.authentication.ldap.provisioning is enabled. Until the referenced roles,
	// user groups and media types are ready, the user directory is kept without provisioning.
	// +optional
	Provisioning *ZabbixLDAPProvisioning `json:"provisioning,omitempty"`
}

// ZabbixLDAPProvisioning configures how users of an LDAP user directory are provisioned.
type ZabbixLDAPProvisioning struct {
	ZabbixProvisioningMapping `json:",inline"`

	// GroupBaseDN is the base path to search groups in, e.g. ou=Groups,dc=example,dc=org.
	// +kubebuilder:validation:MaxLength=255
	// +optional
	GroupBaseDN string `json:"groupBaseDN,omitempty"`

	// GroupName is the LDAP group attribute with the group name, e.g. cn.
	// +kubebuilder:validation:MaxLength=255
	// +optional
	GroupName string `json:"groupName,omitempty"`

	// GroupMember is the LDAP group attribute with the group members, e.g. member.
	// +kubebuilder:validation:MaxLength=255
	// +optional
	GroupMember string `json:"groupMember,omitempty"`

	// GroupFilter is the filter to find the groups of a user, e.g. (%{groupattr}=%{user}).
	// +kubebuilder:validation:MaxLength=255
	// +optional
	GroupFilter string `json:"groupFilter,omitempty"`

	// GroupMembership is the LDAP user attribute with the groups of the user, e.g. memberOf.
	// When set, it is used instead of GroupBaseDN, GroupMember and GroupFilter.
	// +kubebuilder:validation:MaxLength=255
	// +optional
	GroupMembership string `json:"groupMembership,omitempty"`

	// UserRefAttribute is the LDAP user attribute referenced by GroupFilter.
	// +kubebuilder:validation:MaxLength=255
	// +optional
	UserRefAttribute string `json:"userRefAttribute,omitempty"`

	// UserName is the LDAP user attribute with the first name of the user.
	// +kubebuilder:validation:MaxLength=255
	// +optional
	UserName string `json:"userName,omitempty"`

	// UserLastName is the LDAP user attribute with the last name of the user.
	// +kubebuilder:validation:MaxLength=255
	// +optional
	UserLastName string `json:"userLastName,omitempty"`
}

// ZabbixProvisioningMapping maps groups and attributes of the identity provider to Zabbix user
// groups, roles and media of provisioned users.
type ZabbixProvisioningMapping struct {
	// Groups map identity provider groups to Zabbix user groups and a role.
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=64
	// +required
	Groups []ZabbixProvisionGroup `json:"groups"`

	// Media map identity provider attributes to media of provisioned users.
	// +kubebuilder:validation:MaxItems=64
	// +optional
	Media []ZabbixProvisionMedia `json:"media,omitempty"`
}

// ZabbixProvisionGroup maps identity provider groups to Zabbix user groups and a role.
type ZabbixProvisionGroup struct {
	// Name is the identity provider group name. Wildcards (*) are supported.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=255
	// +required
	Name string `json:"name"`

	// RoleRef refers to the ZabbixRole of the provisioned users.
	// +required
	RoleRef ZabbixRoleReference `json:"roleRef"`

	// UserGroupRefs refer to the ZabbixUserGroups of the provisioned users.
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=64
	// +required
	UserGroupRefs []ZabbixUserGroupReference `json:"userGroupRefs"`
}

// ZabbixProvisionMedia maps an identity provider attribute to a media of provisioned users.
type ZabbixProvisionMedia struct {
	// Name is the name of the media mapping.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=64
	// +required
	Name string `json:"name"`

	// MediaTypeRef refers to the ZabbixMediaType of the media.
	// +required
	MediaTypeRef ZabbixMediaTypeReference `json:"mediaTypeRef"`

	// Attribute is the identity provider attribute with the send-to address, e.g. mail.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=255
	// +required
	Attribute string `json:"attribute"`
}

// ZabbixSAMLAuthentication configures SAML authentication.
type ZabbixSAMLAuthentication struct {
	// UserDirectory is the SAML user directory managed by the operator. Zabbix has a single SAML
	// user directory; when it is not set, the SAML user directory is not touched.
	// +optional
	UserDirectory *ZabbixSAMLUserDirectory `json:"userDirectory,omitempty"`

	// CaseSensitive enables case-sensitive login.
	// +kubebuilder:default=true
	// +optional
	CaseSensitive *bool `json:"caseSensitive,omitempty"`

	// Provisioning enables just-in-time provisioning for the configured SAML user directories.
	// +optional
	Provisioning bool `json:"provisioning,omitempty"`
}

// ZabbixSAMLUserDirectory is the SAML user directory.
// https://www.zabbix.com/documentation/current/en/manual/api/reference/userdirectory/object
type ZabbixSAMLUserDirectory struct {
	// IDPEntityID is the unique identifier of the identity provider.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=1024
	// +required
	IDPEntityID string `json:"idpEntityID"`

	// SSOURL is the URL users are redirected to for logging in.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=2048
	// +required
	SSOURL string `json:"ssoURL"`

	// SLOURL is the URL users are redirected to for logging out.
	// +kubebuilder:validation:MaxLength=2048
	// +optional
	SLOURL string `json:"sloURL,omitempty"`

	// UsernameAttribute is the SAML attribute with the user name.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=128
	// +required
	UsernameAttribute string `json:"usernameAttribute"`

	// SPEntityID is the unique identifier of Zabbix as service provider.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=1024
	// +required
	SPEntityID string `json:"spEntityID"`

	// NameIDFormat is the requested name ID format, e.g.
	// urn:oasis:names:tc:SAML:2.0:nameid-format:transient.
	// +kubebuilder:validation:MaxLength=2048
	// +optional
	NameIDFormat string `json:"nameIDFormat,omitempty"`

	// SignMessages signs messages.
	// +optional
	SignMessages bool `json:"signMessages,omitempty"`
	// SignAssertions signs assertions.
	// +optional
	SignAssertions bool `json:"signAssertions,omitempty"`
	// SignAuthnRequests signs AuthN requests.
	// +optional
	SignAuthnRequests bool `json:"signAuthnRequests,omitempty"`
	// SignLogoutRequests signs logout requests.
	// +optional
	SignLogoutRequests bool `json:"signLogoutRequests,omitempty"`
	// SignLogoutResponses signs logout responses.
	// +optional
	SignLogoutResponses bool `json:"signLogoutResponses,omitempty"`
	// EncryptNameID encrypts name IDs.
	// +optional
	EncryptNameID bool `json:"encryptNameID,omitempty"`
	// EncryptAssertions encrypts assertions.
	// +optional
	EncryptAssertions bool `json:"encryptAssertions,omitempty"`

	// IDPCertificateSecretKeyRef selects the PEM certificate of the identity provider in a
	// Secret in the namespace of the ZabbixInstance. Certificates are only accepted by the API
	// when the frontend stores SAML certificates in the database ($SSO['CERT_STORAGE']).
	// +optional
	IDPCertificateSecretKeyRef *corev1.SecretKeySelector `json:"idpCertificateSecretKeyRef,omitempty"`

	// SPCertificateSecretKeyRef selects the PEM certificate of the service provider.
	// +optional
	SPCertificateSecretKeyRef *corev1.SecretKeySelector `json:"spCertificateSecretKeyRef,omitempty"`

	// SPPrivateKeySecretKeyRef selects the PEM private key of the service provider.
	// +optional
	SPPrivateKeySecretKeyRef *corev1.SecretKeySelector `json:"spPrivateKeySecretKeyRef,omitempty"`

	// Provisioning enables provisioning of users from the SAML user directory. Users are
	// provisioned on login when spec.authentication.saml.provisioning is enabled. Until the
	// referenced roles, user groups and media types are ready, the user directory is kept without
	// provisioning.
	// +optional
	Provisioning *ZabbixSAMLProvisioning `json:"provisioning,omitempty"`
}

// ZabbixSAMLProvisioning configures how users of the SAML user directory are provisioned.
type ZabbixSAMLProvisioning struct {
	ZabbixProvisioningMapping `json:",inline"`

	// GroupName is the SAML attribute with the group names of the user.
	// +kubebuilder:validation:MaxLength=255
	// +optional
	GroupName string `json:"groupName,omitempty"`

	// UserName is the SAML attribute with the first name of the user.
	// +kubebuilder:validation:MaxLength=255
	// +optional
	UserName string `json:"userName,omitempty"`

	// UserLastName is the SAML attribute with the last name of the user.
	// +kubebuilder:validation:MaxLength=255
	// +optional
	UserLastName string `json:"userLastName,omitempty"`

	// SCIM enables SCIM provisioning.
	// +optional
	SCIM bool `json:"scim,omitempty"`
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
