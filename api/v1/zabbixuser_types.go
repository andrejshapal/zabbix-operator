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

// ZabbixTheme is the frontend theme of a user.
// +kubebuilder:validation:Enum=default;blue-theme;dark-theme;hc-light;hc-dark
type ZabbixTheme string

// ZabbixMediaTypeReference refers to a ZabbixMediaType resource.
type ZabbixMediaTypeReference struct {
	// Name is the name of the ZabbixMediaType resource. The media type must be reconciled to
	// every ZabbixInstance the referencing object is synchronized to.
	// +kubebuilder:validation:MinLength=1
	// +required
	Name string `json:"name"`
}

// ZabbixUserMedia is a notification target of a user.
type ZabbixUserMedia struct {
	// MediaTypeRef refers to the ZabbixMediaType resource used to send notifications.
	// +required
	MediaTypeRef ZabbixMediaTypeReference `json:"mediaTypeRef"`

	// SendTo are the recipients. Email media types accept several addresses, other media types
	// exactly one recipient.
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=64
	// +kubebuilder:validation:items:MinLength=1
	// +kubebuilder:validation:items:MaxLength=1024
	// +required
	SendTo []string `json:"sendTo"`

	// Status enables or disables the media.
	// +kubebuilder:default=Enabled
	// +optional
	Status ZabbixAccess `json:"status,omitempty"`

	// Severities are the trigger severities to send notifications about. Defaults to all severities.
	// +listType=set
	// +kubebuilder:default={NOT_CLASSIFIED,INFO,WARNING,AVERAGE,HIGH,DISASTER}
	// +kubebuilder:validation:MaxItems=6
	// +optional
	Severities []ZabbixTriggerSeverity `json:"severities"`

	// Period is the time when notifications can be sent, as time periods or user macros separated
	// by semicolons.
	// +kubebuilder:default="1-7,00:00-24:00"
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=1024
	// +optional
	Period string `json:"period,omitempty"`
}

// ZabbixUserSpec defines the desired state of a Zabbix user. The operator owns the group
// membership of the user. Linking users to user directories is not supported.
type ZabbixUserSpec struct {
	ZabbixSyncSpec `json:",inline"`

	// Username is the login name of the user. Zabbix requires it to be unique. The user of the
	// operator, zabbix-operator, cannot be managed.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=100
	// +kubebuilder:validation:XValidation:rule="self != 'zabbix-operator'",message="the zabbix-operator user is managed by the operator"
	// +required
	Username string `json:"username"`

	// PasswordFrom reads the password from a Secret in the operator namespace. Zabbix does not
	// return passwords, so the operator rewrites the password whenever the Secret value changes.
	// Required for users of groups with internal frontend authentication.
	// +optional
	PasswordFrom *ZabbixSecretValueSource `json:"passwordFrom,omitempty"`

	// RoleRef refers to the ZabbixRole resource of the user.
	// +required
	RoleRef ZabbixRoleReference `json:"roleRef"`

	// UserGroupRefs refer to the ZabbixUserGroup resources the user is a member of.
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=256
	// +required
	UserGroupRefs []ZabbixUserGroupReference `json:"userGroupRefs"`

	// Medias are the notification targets of the user.
	// +kubebuilder:validation:MaxItems=256
	// +optional
	Medias []ZabbixUserMedia `json:"medias,omitempty"`

	// APITokens are the API tokens of the user. The operator owns all tokens of the user, so
	// tokens that are not listed are deleted. The generated tokens are written to the Secret
	// <instance name>-<resource name>-api-tokens in the instance namespace, with one key per token.
	// Delete a key from the Secret to regenerate the token.
	// +listType=map
	// +listMapKey=name
	// +kubebuilder:validation:MaxItems=64
	// +optional
	APITokens []ZabbixUserAPIToken `json:"apiTokens,omitempty"`

	// Name is the first name of the user.
	// +kubebuilder:validation:MaxLength=100
	// +optional
	Name string `json:"name,omitempty"`

	// Surname is the surname of the user.
	// +kubebuilder:validation:MaxLength=100
	// +optional
	Surname string `json:"surname,omitempty"`

	// URL is the page the user is redirected to after logging in.
	// +kubebuilder:validation:MaxLength=2048
	// +optional
	URL string `json:"url,omitempty"`

	// AutoLogin enables auto-login.
	// +optional
	AutoLogin bool `json:"autoLogin,omitempty"`

	// AutoLogout is the session life time, e.g. 15m. 0s disables session expiry.
	// +kubebuilder:default="15m"
	// +kubebuilder:validation:MaxLength=32
	// +optional
	AutoLogout string `json:"autoLogout,omitempty"`

	// Lang is the language code of the user, e.g. en_US, or default for the system default.
	// +kubebuilder:default="default"
	// +kubebuilder:validation:MaxLength=7
	// +optional
	Lang string `json:"lang,omitempty"`

	// Refresh is the automatic refresh period, e.g. 30s.
	// +kubebuilder:default="30s"
	// +kubebuilder:validation:MaxLength=32
	// +optional
	Refresh string `json:"refresh,omitempty"`

	// RowsPerPage is the number of object rows shown per page.
	// +kubebuilder:default=50
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=999999
	// +optional
	RowsPerPage int32 `json:"rowsPerPage,omitempty"`

	// Theme is the frontend theme of the user.
	// +kubebuilder:default="default"
	// +optional
	Theme ZabbixTheme `json:"theme,omitempty"`

	// Timezone is the time zone of the user, e.g. Europe/London, or default for the system default.
	// +kubebuilder:default="default"
	// +kubebuilder:validation:MaxLength=50
	// +optional
	Timezone string `json:"timezone,omitempty"`
}

// ZabbixUserAPIToken is an API token of a user.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/token/object
type ZabbixUserAPIToken struct {
	// Name is the name of the token, unique per user. It is also the key of the token in the Secret.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=64
	// +kubebuilder:validation:Pattern=`^[-._a-zA-Z0-9]+$`
	// +required
	Name string `json:"name"`

	// Description is the description of the token.
	// +kubebuilder:validation:MaxLength=65535
	// +optional
	Description string `json:"description,omitempty"`

	// Status enables or disables the token.
	// +kubebuilder:default=Enabled
	// +optional
	Status ZabbixAccess `json:"status,omitempty"`

	// ExpiresAt is the expiry time of the token. The token does not expire when it is not set.
	// +optional
	ExpiresAt *metav1.Time `json:"expiresAt,omitempty"`
}

// ZabbixUserReference refers to a ZabbixUser resource.
type ZabbixUserReference struct {
	// Name is the name of the ZabbixUser resource. The user must be reconciled to every
	// ZabbixInstance the referencing object is synchronized to.
	// +kubebuilder:validation:MinLength=1
	// +required
	Name string `json:"name"`
}

// ZabbixUserStatus defines the observed state of ZabbixUser.
type ZabbixUserStatus struct {
	ZabbixSyncStatus `json:",inline"`

	// Targets records the result and Zabbix identifier for each selected instance.
	// +listType=map
	// +listMapKey=namespace
	// +listMapKey=name
	Targets []ZabbixUserTargetStatus `json:"targets,omitempty"`
}

// ZabbixUserTargetStatus is the user state in a single ZabbixInstance.
type ZabbixUserTargetStatus struct {
	ZabbixTargetStatus `json:",inline"`

	// UserID is the Zabbix ID of the user.
	UserID string `json:"userID,omitempty"`
	// PasswordChecksum is a keyed checksum of the password last written to Zabbix. Zabbix does
	// not return passwords, so the checksum is used to detect Secret changes.
	// +optional
	PasswordChecksum string `json:"passwordChecksum,omitempty"`
}

// GetTargetStatus returns the synchronization result.
func (t ZabbixUserTargetStatus) GetTargetStatus() ZabbixTargetStatus { return t.ZabbixTargetStatus }

// WithTargetStatus returns a copy with the given synchronization result.
func (t ZabbixUserTargetStatus) WithTargetStatus(status ZabbixTargetStatus) ZabbixUserTargetStatus {
	t.ZabbixTargetStatus = status
	return t
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster
// +kubebuilder:printcolumn:name="Username",type=string,JSONPath=".spec.username"
// +kubebuilder:printcolumn:name="Role",type=string,JSONPath=".spec.roleRef.name"
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=".status.conditions[?(@.type=='Ready')].status"

// ZabbixUser is the Schema for the zabbixusers API.
// +kubebuilder:validation:XValidation:rule="!has(self.spec.apiTokens) || self.metadata.name.size() <= 242",message="the name must be at most 242 characters to name the API token Secret"
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/user/object
type ZabbixUser struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitzero"`

	Spec   ZabbixUserSpec   `json:"spec"`
	Status ZabbixUserStatus `json:"status,omitzero"`
}

// GetSyncSpec returns the instance selection and resynchronization settings.
func (u *ZabbixUser) GetSyncSpec() *ZabbixSyncSpec { return &u.Spec.ZabbixSyncSpec }

// GetSyncStatus returns the observed generation and conditions.
func (u *ZabbixUser) GetSyncStatus() *ZabbixSyncStatus { return &u.Status.ZabbixSyncStatus }

// GetTargets returns the per-instance results.
func (u *ZabbixUser) GetTargets() *[]ZabbixUserTargetStatus { return &u.Status.Targets }

// +kubebuilder:object:root=true

// ZabbixUserList contains a list of ZabbixUser.
type ZabbixUserList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []ZabbixUser `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &ZabbixUser{}, &ZabbixUserList{})
		return nil
	})
}
