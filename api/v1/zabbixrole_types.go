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

// ZabbixUserType is the user type granted by a role.
// +kubebuilder:validation:Enum=User;Admin;SuperAdmin
type ZabbixUserType string

// Values of ZabbixUserType.
const (
	ZabbixUserTypeUser       ZabbixUserType = "User"
	ZabbixUserTypeAdmin      ZabbixUserType = "Admin"
	ZabbixUserTypeSuperAdmin ZabbixUserType = "SuperAdmin"
)

// ZabbixAccess enables or disables access.
// +kubebuilder:validation:Enum=Enabled;Disabled
type ZabbixAccess string

// Values of ZabbixAccess.
const (
	ZabbixAccessEnabled  ZabbixAccess = "Enabled"
	ZabbixAccessDisabled ZabbixAccess = "Disabled"
)

// ZabbixRoleServiceMode selects the services a role has access to.
// +kubebuilder:validation:Enum=All;Tagged
type ZabbixRoleServiceMode string

// Values of ZabbixRoleServiceMode.
const (
	// ZabbixRoleServicesAll grants access to all services.
	ZabbixRoleServicesAll ZabbixRoleServiceMode = "All"
	// ZabbixRoleServicesTagged grants access to the services matched by a tag.
	ZabbixRoleServicesTagged ZabbixRoleServiceMode = "Tagged"
)

// ZabbixRoleAPIMode is the mode of the API method list of a role.
// +kubebuilder:validation:Enum=DenyList;AllowList
type ZabbixRoleAPIMode string

// Values of ZabbixRoleAPIMode.
const (
	ZabbixRoleAPIDenyList  ZabbixRoleAPIMode = "DenyList"
	ZabbixRoleAPIAllowList ZabbixRoleAPIMode = "AllowList"
)

// ZabbixRoleRule enables or disables access to a UI element or an action.
type ZabbixRoleRule struct {
	// Name is the name of the UI element, e.g. monitoring.problems, or of the action, e.g.
	// edit_dashboards.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=255
	// +required
	Name string `json:"name"`

	// Access enables or disables access.
	// +kubebuilder:default=Enabled
	// +optional
	Access ZabbixAccess `json:"access,omitempty"`
}

// ZabbixRoleModule enables or disables access to a frontend module.
type ZabbixRoleModule struct {
	// ID is the ID of the module from its manifest, e.g. clock. The operator resolves the Zabbix
	// ID of the module in each instance.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=255
	// +required
	ID string `json:"id"`

	// Access enables or disables access.
	// +kubebuilder:default=Enabled
	// +optional
	Access ZabbixAccess `json:"access,omitempty"`
}

// ZabbixRoleServiceAccess selects the services a role has read or read-write access to.
// Selecting individual services is not supported.
// +kubebuilder:validation:XValidation:rule="self.mode == 'Tagged' || !has(self.tag)",message="tag can only be set in Tagged mode"
type ZabbixRoleServiceAccess struct {
	// Mode grants access to all services or to the services matched by tag.
	// +required
	Mode ZabbixRoleServiceMode `json:"mode"`

	// Tag matches the services, including their child services, the role has access to. Without
	// it, no services are matched in Tagged mode.
	// +optional
	Tag *ZabbixTag `json:"tag,omitempty"`
}

// ZabbixRoleSpec defines the desired state of a Zabbix user role. The operator owns all rules:
// UI elements, modules and actions that are not listed get their default access.
type ZabbixRoleSpec struct {
	ZabbixSyncSpec `json:",inline"`

	// Name is the name of the role in Zabbix. Zabbix requires it to be unique.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=255
	// +required
	Name string `json:"name"`

	// Type is the user type of the users with the role.
	// +kubebuilder:default=User
	// +optional
	Type ZabbixUserType `json:"type,omitempty"`

	// UI enables or disables access to UI elements.
	// +listType=map
	// +listMapKey=name
	// +kubebuilder:validation:MaxItems=128
	// +optional
	UI []ZabbixRoleRule `json:"ui,omitempty"`

	// UIDefaultAccess is the access to UI elements that are not listed in ui, including new ones.
	// +kubebuilder:default=Enabled
	// +optional
	UIDefaultAccess ZabbixAccess `json:"uiDefaultAccess,omitempty"`

	// ServicesRead selects the services with read-only access.
	// +kubebuilder:default={mode: All}
	// +optional
	ServicesRead *ZabbixRoleServiceAccess `json:"servicesRead,omitempty"`

	// ServicesWrite selects the services with read-write access.
	// +kubebuilder:default={mode: Tagged}
	// +optional
	ServicesWrite *ZabbixRoleServiceAccess `json:"servicesWrite,omitempty"`

	// Modules enables or disables access to frontend modules.
	// +listType=map
	// +listMapKey=id
	// +kubebuilder:validation:MaxItems=256
	// +optional
	Modules []ZabbixRoleModule `json:"modules,omitempty"`

	// ModulesDefaultAccess is the access to modules that are not listed in modules, including new ones.
	// +kubebuilder:default=Enabled
	// +optional
	ModulesDefaultAccess ZabbixAccess `json:"modulesDefaultAccess,omitempty"`

	// APIAccess enables or disables access to the API.
	// +kubebuilder:default=Enabled
	// +optional
	APIAccess ZabbixAccess `json:"apiAccess,omitempty"`

	// APIMode treats apiMethods as a deny list or an allow list.
	// +kubebuilder:default=DenyList
	// +optional
	APIMode ZabbixRoleAPIMode `json:"apiMode,omitempty"`

	// APIMethods are the API methods denied or allowed by apiMode, e.g. host.get or user.*.
	// +listType=set
	// +kubebuilder:validation:MaxItems=512
	// +optional
	APIMethods []string `json:"apiMethods,omitempty"`

	// Actions enables or disables access to actions, e.g. edit_dashboards.
	// +listType=map
	// +listMapKey=name
	// +kubebuilder:validation:MaxItems=128
	// +optional
	Actions []ZabbixRoleRule `json:"actions,omitempty"`

	// ActionsDefaultAccess is the access to actions that are not listed in actions, including new ones.
	// +kubebuilder:default=Enabled
	// +optional
	ActionsDefaultAccess ZabbixAccess `json:"actionsDefaultAccess,omitempty"`
}

// ZabbixRoleReference refers to a ZabbixRole resource.
type ZabbixRoleReference struct {
	// Name is the name of the ZabbixRole resource. The role must be reconciled to every
	// ZabbixInstance the referencing object is synchronized to.
	// +kubebuilder:validation:MinLength=1
	// +required
	Name string `json:"name"`
}

// ZabbixRoleStatus defines the observed state of ZabbixRole.
type ZabbixRoleStatus struct {
	ZabbixSyncStatus `json:",inline"`

	// Targets records the result and Zabbix identifier for each selected instance.
	// +listType=map
	// +listMapKey=namespace
	// +listMapKey=name
	Targets []ZabbixRoleTargetStatus `json:"targets,omitempty"`
}

// ZabbixRoleTargetStatus is the role state in a single ZabbixInstance.
type ZabbixRoleTargetStatus struct {
	ZabbixTargetStatus `json:",inline"`

	// RoleID is the Zabbix ID of the role.
	RoleID string `json:"roleID,omitempty"`
}

// GetTargetStatus returns the synchronization result.
func (t ZabbixRoleTargetStatus) GetTargetStatus() ZabbixTargetStatus { return t.ZabbixTargetStatus }

// WithTargetStatus returns a copy with the given synchronization result.
func (t ZabbixRoleTargetStatus) WithTargetStatus(status ZabbixTargetStatus) ZabbixRoleTargetStatus {
	t.ZabbixTargetStatus = status
	return t
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster
// +kubebuilder:printcolumn:name="Role",type=string,JSONPath=".spec.name"
// +kubebuilder:printcolumn:name="Type",type=string,JSONPath=".spec.type"
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=".status.conditions[?(@.type=='Ready')].status"

// ZabbixRole is the Schema for the zabbixroles API.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/role/object
type ZabbixRole struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitzero"`

	Spec   ZabbixRoleSpec   `json:"spec"`
	Status ZabbixRoleStatus `json:"status,omitzero"`
}

// GetSyncSpec returns the instance selection and resynchronization settings.
func (r *ZabbixRole) GetSyncSpec() *ZabbixSyncSpec { return &r.Spec.ZabbixSyncSpec }

// GetSyncStatus returns the observed generation and conditions.
func (r *ZabbixRole) GetSyncStatus() *ZabbixSyncStatus { return &r.Status.ZabbixSyncStatus }

// GetTargets returns the per-instance results.
func (r *ZabbixRole) GetTargets() *[]ZabbixRoleTargetStatus { return &r.Status.Targets }

// +kubebuilder:object:root=true

// ZabbixRoleList contains a list of ZabbixRole.
type ZabbixRoleList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []ZabbixRole `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &ZabbixRole{}, &ZabbixRoleList{})
		return nil
	})
}
