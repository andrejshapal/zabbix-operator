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

// ZabbixGUIAccess is the frontend authentication method of a user group.
// +kubebuilder:validation:Enum=SystemDefault;Internal;LDAP;Disabled
type ZabbixGUIAccess string

const (
	ZabbixGUIAccessSystemDefault ZabbixGUIAccess = "SystemDefault"
	ZabbixGUIAccessInternal      ZabbixGUIAccess = "Internal"
	ZabbixGUIAccessLDAP          ZabbixGUIAccess = "LDAP"
	ZabbixGUIAccessDisabled      ZabbixGUIAccess = "Disabled"
)

// ZabbixPermission is the access of a user group to a host group or template group.
// +kubebuilder:validation:Enum=Deny;Read;ReadWrite
type ZabbixPermission string

// Values of ZabbixPermission.
const (
	ZabbixPermissionDeny      ZabbixPermission = "Deny"
	ZabbixPermissionRead      ZabbixPermission = "Read"
	ZabbixPermissionReadWrite ZabbixPermission = "ReadWrite"
)

// ZabbixHostGroupRight is the permission of a user group to a host group.
type ZabbixHostGroupRight struct {
	// HostGroupRef refers to the ZabbixHostGroup resource.
	// +required
	HostGroupRef ZabbixHostGroupReference `json:"hostGroupRef"`

	// Permission is the access level to the host group.
	// +required
	Permission ZabbixPermission `json:"permission"`
}

// ZabbixTemplateGroupRight is the permission of a user group to a template group.
type ZabbixTemplateGroupRight struct {
	// TemplateGroupRef refers to the ZabbixTemplateGroup resource.
	// +required
	TemplateGroupRef ZabbixTemplateGroupReference `json:"templateGroupRef"`

	// Permission is the access level to the template group.
	// +required
	Permission ZabbixPermission `json:"permission"`
}

// ZabbixTagFilter restricts the problems of a host group a user group can see to the problems
// with a tag.
type ZabbixTagFilter struct {
	// HostGroupRef refers to the ZabbixHostGroup resource.
	// +required
	HostGroupRef ZabbixHostGroupReference `json:"hostGroupRef"`

	// Tag is the tag name. Empty matches all problems of the host group.
	// +kubebuilder:validation:MaxLength=255
	// +optional
	Tag string `json:"tag,omitempty"`

	// Value is the tag value. Empty matches all values.
	// +kubebuilder:validation:MaxLength=255
	// +optional
	Value string `json:"value,omitempty"`
}

// ZabbixUserGroupSpec defines the desired state of a Zabbix user group. Group membership is
// managed by ZabbixUser resources. Multi-factor authentication methods are not supported: groups
// use the default method when MFA is enabled.
// +kubebuilder:validation:XValidation:rule="!has(self.userDirectoryName) || self.guiAccess == 'LDAP'",message="userDirectoryName requires guiAccess LDAP"
type ZabbixUserGroupSpec struct {
	ZabbixSyncSpec `json:",inline"`

	// Name is the name of the user group in Zabbix. Zabbix requires it to be unique.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=64
	// +required
	Name string `json:"name"`

	// DebugMode enables debug mode for the users of the group.
	// +optional
	DebugMode bool `json:"debugMode,omitempty"`

	// GUIAccess is the frontend authentication method of the users of the group.
	// +kubebuilder:default=SystemDefault
	// +optional
	GUIAccess ZabbixGUIAccess `json:"guiAccess,omitempty"`

	// UserDirectoryName is the name of the LDAP user directory in Zabbix that authenticates the
	// users of the group, e.g. one of spec.authentication.ldap.userDirectories of the instance.
	// The default LDAP user directory is used when it is empty. This field requires guiAccess LDAP.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=128
	// +optional
	UserDirectoryName string `json:"userDirectoryName,omitempty"`

	// Status enables or disables the users of the group.
	// +kubebuilder:default=Enabled
	// +optional
	Status ZabbixAccess `json:"status,omitempty"`

	// MFA enables multi-factor authentication with the default method for the users of the group.
	// +kubebuilder:default=Disabled
	// +optional
	MFA ZabbixAccess `json:"mfa,omitempty"`

	// HostGroupRights are the permissions to host groups.
	// +kubebuilder:validation:MaxItems=1024
	// +optional
	HostGroupRights []ZabbixHostGroupRight `json:"hostGroupRights,omitempty"`

	// TemplateGroupRights are the permissions to template groups.
	// +kubebuilder:validation:MaxItems=1024
	// +optional
	TemplateGroupRights []ZabbixTemplateGroupRight `json:"templateGroupRights,omitempty"`

	// TagFilters restrict the visible problems of host groups by tag.
	// +kubebuilder:validation:MaxItems=1024
	// +optional
	TagFilters []ZabbixTagFilter `json:"tagFilters,omitempty"`
}

// ZabbixUserGroupReference refers to a ZabbixUserGroup resource.
type ZabbixUserGroupReference struct {
	// Name is the name of the ZabbixUserGroup resource. The user group must be reconciled to
	// every ZabbixInstance the referencing object is synchronized to.
	// +kubebuilder:validation:MinLength=1
	// +required
	Name string `json:"name"`
}

// ZabbixUserGroupStatus defines the observed state of ZabbixUserGroup.
type ZabbixUserGroupStatus struct {
	ZabbixSyncStatus `json:",inline"`

	// Targets records the result and Zabbix identifier for each selected instance.
	// +listType=map
	// +listMapKey=namespace
	// +listMapKey=name
	Targets []ZabbixUserGroupTargetStatus `json:"targets,omitempty"`
}

// ZabbixUserGroupTargetStatus is the user group state in a single ZabbixInstance.
type ZabbixUserGroupTargetStatus struct {
	ZabbixTargetStatus `json:",inline"`

	// UserGroupID is the Zabbix ID of the user group.
	UserGroupID string `json:"userGroupID,omitempty"`
}

// GetTargetStatus returns the synchronization result.
func (t ZabbixUserGroupTargetStatus) GetTargetStatus() ZabbixTargetStatus {
	return t.ZabbixTargetStatus
}

// WithTargetStatus returns a copy with the given synchronization result.
func (t ZabbixUserGroupTargetStatus) WithTargetStatus(status ZabbixTargetStatus) ZabbixUserGroupTargetStatus {
	t.ZabbixTargetStatus = status
	return t
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster
// +kubebuilder:printcolumn:name="User Group",type=string,JSONPath=".spec.name"
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=".status.conditions[?(@.type=='Ready')].status"

// ZabbixUserGroup is the Schema for the zabbixusergroups API.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/usergroup/object
type ZabbixUserGroup struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitzero"`

	Spec   ZabbixUserGroupSpec   `json:"spec"`
	Status ZabbixUserGroupStatus `json:"status,omitzero"`
}

// GetSyncSpec returns the instance selection and resynchronization settings.
func (g *ZabbixUserGroup) GetSyncSpec() *ZabbixSyncSpec { return &g.Spec.ZabbixSyncSpec }

// GetSyncStatus returns the observed generation and conditions.
func (g *ZabbixUserGroup) GetSyncStatus() *ZabbixSyncStatus { return &g.Status.ZabbixSyncStatus }

// GetTargets returns the per-instance results.
func (g *ZabbixUserGroup) GetTargets() *[]ZabbixUserGroupTargetStatus { return &g.Status.Targets }

// +kubebuilder:object:root=true

// ZabbixUserGroupList contains a list of ZabbixUserGroup.
type ZabbixUserGroupList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []ZabbixUserGroup `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &ZabbixUserGroup{}, &ZabbixUserGroupList{})
		return nil
	})
}
