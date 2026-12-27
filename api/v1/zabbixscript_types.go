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

// ZabbixScriptType is the type of a global script.
// +kubebuilder:validation:Enum=Script;IPMI;SSH;Telnet;Webhook;URL
type ZabbixScriptType string

// Values of ZabbixScriptType.
const (
	ZabbixScriptTypeScript  ZabbixScriptType = "Script"
	ZabbixScriptTypeIPMI    ZabbixScriptType = "IPMI"
	ZabbixScriptTypeSSH     ZabbixScriptType = "SSH"
	ZabbixScriptTypeTelnet  ZabbixScriptType = "Telnet"
	ZabbixScriptTypeWebhook ZabbixScriptType = "Webhook"
	ZabbixScriptTypeURL     ZabbixScriptType = "URL"
)

// ZabbixScriptScope is where a global script can be used.
// +kubebuilder:validation:Enum=ActionOperation;ManualHostAction;ManualEventAction
type ZabbixScriptScope string

// Values of ZabbixScriptScope.
const (
	ZabbixScriptScopeActionOperation   ZabbixScriptScope = "ActionOperation"
	ZabbixScriptScopeManualHostAction  ZabbixScriptScope = "ManualHostAction"
	ZabbixScriptScopeManualEventAction ZabbixScriptScope = "ManualEventAction"
)

// ZabbixScriptExecuteOn is where a script of type Script runs.
// +kubebuilder:validation:Enum=Agent;Server;ServerOrProxy
type ZabbixScriptExecuteOn string

// ZabbixScriptAuthType is the SSH authentication method of a script.
// +kubebuilder:validation:Enum=Password;PublicKey
type ZabbixScriptAuthType string

// Values of ZabbixScriptAuthType.
const (
	ZabbixScriptAuthPassword  ZabbixScriptAuthType = "Password"
	ZabbixScriptAuthPublicKey ZabbixScriptAuthType = "PublicKey"
)

// ZabbixScriptHostAccess is the host permission needed to run a manual script.
// +kubebuilder:validation:Enum=Read;Write
type ZabbixScriptHostAccess string

// ZabbixScriptValidatorType is the type of the manual input validator of a script.
// +kubebuilder:validation:Enum=String;List
type ZabbixScriptValidatorType string

// ZabbixScriptManualInput enables user-provided input for manual scripts.
// +kubebuilder:validation:XValidation:rule="!has(self.defaultValue) || !has(self.validatorType) || self.validatorType == 'String'",message="defaultValue requires validatorType String"
type ZabbixScriptManualInput struct {
	// Prompt is the manual input prompt text.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=255
	// +required
	Prompt string `json:"prompt"`

	// Validator is a regular expression (String) or a comma-separated list of values (List)
	// the input is validated with.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=2048
	// +required
	Validator string `json:"validator"`

	// ValidatorType selects how validator is interpreted.
	// +kubebuilder:default=String
	// +optional
	ValidatorType ZabbixScriptValidatorType `json:"validatorType,omitempty"`

	// DefaultValue is the default input. String validator only.
	// +kubebuilder:validation:MaxLength=255
	// +optional
	DefaultValue string `json:"defaultValue,omitempty"`
}

// ZabbixScriptSpec defines the desired state of a Zabbix global script.
// +kubebuilder:validation:XValidation:rule="self.type == 'URL' ? self.scope != 'ActionOperation' : true",message="URL scripts require a manual scope"
// +kubebuilder:validation:XValidation:rule="self.type == 'URL' ? (has(self.url) && !has(self.command)) : (has(self.command) && !has(self.url))",message="URL scripts require url, other scripts require command"
// +kubebuilder:validation:XValidation:rule="self.type == 'Script' || !has(self.executeOn)",message="executeOn can only be set for Script scripts"
// +kubebuilder:validation:XValidation:rule="self.type == 'SSH' || !has(self.authType)",message="authType can only be set for SSH scripts"
// +kubebuilder:validation:XValidation:rule="self.type in ['SSH', 'Telnet'] ? has(self.username) : (!has(self.username) && !has(self.port))",message="username is required for SSH and Telnet scripts, username and port cannot be set otherwise"
// +kubebuilder:validation:XValidation:rule="!has(self.passwordFrom) || self.type == 'Telnet' || (self.type == 'SSH' && (!has(self.authType) || self.authType == 'Password'))",message="passwordFrom requires a Telnet script or an SSH script with Password authentication"
// +kubebuilder:validation:XValidation:rule="self.type == 'SSH' && has(self.authType) && self.authType == 'PublicKey' ? (has(self.publicKey) && has(self.privateKey)) : (!has(self.publicKey) && !has(self.privateKey))",message="publicKey and privateKey are required for SSH scripts with PublicKey authentication and cannot be set otherwise"
// +kubebuilder:validation:XValidation:rule="self.type == 'Webhook' || (!has(self.timeout) && !has(self.parameters))",message="timeout and parameters can only be set for Webhook scripts"
// +kubebuilder:validation:XValidation:rule="self.type == 'URL' || !has(self.newWindow)",message="newWindow can only be set for URL scripts"
// +kubebuilder:validation:XValidation:rule="self.scope != 'ActionOperation' || (!has(self.menuPath) && !has(self.userGroupRef) && !has(self.hostAccess) && !has(self.confirmation) && !has(self.manualInput))",message="menuPath, userGroupRef, hostAccess, confirmation and manualInput require a manual scope"
type ZabbixScriptSpec struct {
	ZabbixSyncSpec `json:",inline"`

	// Name is the name of the script. Zabbix requires the name to be unique within its menuPath.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=255
	// +required
	Name string `json:"name"`

	// Type is the type of the script. URL scripts require a manual scope.
	// +required
	Type ZabbixScriptType `json:"type"`

	// Scope is where the script can be used.
	// +required
	Scope ZabbixScriptScope `json:"scope"`

	// Command is the command to run. Required for all types except URL.
	// +kubebuilder:validation:MaxLength=65535
	// +optional
	Command string `json:"command,omitempty"`

	// ExecuteOn is where a Script script runs. Defaults to ServerOrProxy.
	// +optional
	ExecuteOn ZabbixScriptExecuteOn `json:"executeOn,omitempty"`

	// MenuPath are folders separated by slashes that form the frontend menu of a manual script.
	// +kubebuilder:validation:MaxLength=255
	// +optional
	MenuPath string `json:"menuPath,omitempty"`

	// AuthType is the authentication method of an SSH script. Defaults to Password.
	// +optional
	AuthType ZabbixScriptAuthType `json:"authType,omitempty"`

	// Username is the user name of SSH and Telnet scripts.
	// +kubebuilder:validation:MaxLength=64
	// +optional
	Username string `json:"username,omitempty"`

	// PasswordFrom reads the password of SSH scripts with Password authentication and Telnet
	// scripts from a Secret in the operator namespace. Zabbix does not return passwords, so the
	// operator rewrites the password whenever the Secret value changes.
	// +optional
	PasswordFrom *ZabbixSecretValueSource `json:"passwordFrom,omitempty"`

	// PublicKey is the name of the public key file of SSH scripts with PublicKey authentication.
	// +kubebuilder:validation:MaxLength=64
	// +optional
	PublicKey string `json:"publicKey,omitempty"`

	// PrivateKey is the name of the private key file of SSH scripts with PublicKey authentication.
	// +kubebuilder:validation:MaxLength=64
	// +optional
	PrivateKey string `json:"privateKey,omitempty"`

	// Port is the port of SSH and Telnet scripts.
	// +kubebuilder:validation:MaxLength=64
	// +optional
	Port string `json:"port,omitempty"`

	// HostGroupRef refers to the ZabbixHostGroup resource whose hosts the script can run on.
	// When omitted, the script is available on all host groups.
	// +optional
	HostGroupRef *ZabbixHostGroupReference `json:"hostGroupRef,omitempty"`

	// UserGroupRef refers to the ZabbixUserGroup resource allowed to run a manual script. When
	// omitted, the script is available to all user groups.
	// +optional
	UserGroupRef *ZabbixUserGroupReference `json:"userGroupRef,omitempty"`

	// HostAccess is the host permission needed to run a manual script. Defaults to Read.
	// +optional
	HostAccess ZabbixScriptHostAccess `json:"hostAccess,omitempty"`

	// Confirmation is the confirmation pop-up text of a manual script.
	// +kubebuilder:validation:MaxLength=255
	// +optional
	Confirmation string `json:"confirmation,omitempty"`

	// Timeout is the execution timeout of a Webhook script, e.g. 30s (1-60s). Defaults to 30s.
	// +kubebuilder:validation:MaxLength=32
	// +optional
	Timeout string `json:"timeout,omitempty"`

	// Parameters are the input parameters of a Webhook script.
	// +listType=map
	// +listMapKey=name
	// +kubebuilder:validation:MaxItems=256
	// +optional
	Parameters []ZabbixNameValue `json:"parameters,omitempty"`

	// Description is the description of the script.
	// +kubebuilder:validation:MaxLength=65535
	// +optional
	Description string `json:"description,omitempty"`

	// URL is the URL of a URL script.
	// +kubebuilder:validation:MaxLength=2048
	// +optional
	URL string `json:"url,omitempty"`

	// NewWindow opens the URL of a URL script in a new window. Defaults to true.
	// +optional
	NewWindow *bool `json:"newWindow,omitempty"`

	// ManualInput enables user-provided input for a manual script.
	// +optional
	ManualInput *ZabbixScriptManualInput `json:"manualInput,omitempty"`
}

// ZabbixScriptReference refers to a ZabbixScript resource.
type ZabbixScriptReference struct {
	// Name is the name of the ZabbixScript resource. The script must be reconciled to every
	// ZabbixInstance the referencing object is synchronized to.
	// +kubebuilder:validation:MinLength=1
	// +required
	Name string `json:"name"`
}

// ZabbixScriptStatus defines the observed state of ZabbixScript.
type ZabbixScriptStatus struct {
	ZabbixSyncStatus `json:",inline"`

	// Targets records the result and Zabbix identifier for each selected instance.
	// +listType=map
	// +listMapKey=namespace
	// +listMapKey=name
	Targets []ZabbixScriptTargetStatus `json:"targets,omitempty"`
}

// ZabbixScriptTargetStatus is the script state in a single ZabbixInstance.
type ZabbixScriptTargetStatus struct {
	ZabbixTargetStatus `json:",inline"`

	// ScriptID is the Zabbix ID of the script.
	ScriptID string `json:"scriptID,omitempty"`
	// PasswordChecksum is a keyed checksum of the password last written to Zabbix. Zabbix does
	// not return passwords, so the checksum is used to detect Secret changes.
	// +optional
	PasswordChecksum string `json:"passwordChecksum,omitempty"`
}

// GetTargetStatus returns the synchronization result.
func (t ZabbixScriptTargetStatus) GetTargetStatus() ZabbixTargetStatus { return t.ZabbixTargetStatus }

// WithTargetStatus returns a copy with the given synchronization result.
func (t ZabbixScriptTargetStatus) WithTargetStatus(status ZabbixTargetStatus) ZabbixScriptTargetStatus {
	t.ZabbixTargetStatus = status
	return t
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster
// +kubebuilder:printcolumn:name="Script",type=string,JSONPath=".spec.name"
// +kubebuilder:printcolumn:name="Type",type=string,JSONPath=".spec.type"
// +kubebuilder:printcolumn:name="Scope",type=string,JSONPath=".spec.scope"
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=".status.conditions[?(@.type=='Ready')].status"

// ZabbixScript is the Schema for the zabbixscripts API.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/script/object
type ZabbixScript struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitzero"`

	Spec   ZabbixScriptSpec   `json:"spec"`
	Status ZabbixScriptStatus `json:"status,omitzero"`
}

// GetSyncSpec returns the instance selection and resynchronization settings.
func (s *ZabbixScript) GetSyncSpec() *ZabbixSyncSpec { return &s.Spec.ZabbixSyncSpec }

// GetSyncStatus returns the observed generation and conditions.
func (s *ZabbixScript) GetSyncStatus() *ZabbixSyncStatus { return &s.Status.ZabbixSyncStatus }

// GetTargets returns the per-instance results.
func (s *ZabbixScript) GetTargets() *[]ZabbixScriptTargetStatus { return &s.Status.Targets }

// +kubebuilder:object:root=true

// ZabbixScriptList contains a list of ZabbixScript.
type ZabbixScriptList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []ZabbixScript `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &ZabbixScript{}, &ZabbixScriptList{})
		return nil
	})
}
