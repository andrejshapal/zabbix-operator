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

// ZabbixGlobalMacroSpec defines the desired state of a Zabbix global macro.
// Global macros have no UUID; the operator tracks them by ID and falls back to the macro name and
// context, which Zabbix keeps unique.
type ZabbixGlobalMacroSpec struct {
	ZabbixSyncSpec `json:",inline"`
	ZabbixMacro    `json:",inline"`
}

// ZabbixGlobalMacroStatus defines the observed state of ZabbixGlobalMacro.
type ZabbixGlobalMacroStatus struct {
	ZabbixSyncStatus `json:",inline"`

	// Targets records the result and Zabbix identifier for each selected instance.
	// +listType=map
	// +listMapKey=namespace
	// +listMapKey=name
	Targets []ZabbixGlobalMacroTargetStatus `json:"targets,omitempty"`
}

// ZabbixGlobalMacroTargetStatus is the global macro state in a single ZabbixInstance.
type ZabbixGlobalMacroTargetStatus struct {
	ZabbixTargetStatus `json:",inline"`

	// GlobalMacroID is the Zabbix ID of the global macro.
	GlobalMacroID string `json:"globalMacroID,omitempty"`
	// ValueChecksum identifies the value of a secret macro last written to Zabbix. Zabbix does not
	// return secret values, so the checksum is used to detect changes. It is an HMAC-SHA256 keyed
	// with the API token of the operator in the instance.
	// +optional
	ValueChecksum string `json:"valueChecksum,omitempty"`
}

// GetTargetStatus returns the synchronization result.
func (t ZabbixGlobalMacroTargetStatus) GetTargetStatus() ZabbixTargetStatus {
	return t.ZabbixTargetStatus
}

// WithTargetStatus returns a copy with the given synchronization result.
func (t ZabbixGlobalMacroTargetStatus) WithTargetStatus(status ZabbixTargetStatus) ZabbixGlobalMacroTargetStatus {
	t.ZabbixTargetStatus = status
	return t
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster,path=zabbixglobalmacros,singular=zabbixglobalmacro
// +kubebuilder:printcolumn:name="Macro",type=string,JSONPath=".spec.macro"
// +kubebuilder:printcolumn:name="Type",type=string,JSONPath=".spec.type"
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=".status.conditions[?(@.type=='Ready')].status"

// ZabbixGlobalMacro is the Schema for the zabbixglobalmacros API.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/usermacro/object#global-macro
type ZabbixGlobalMacro struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitzero"`

	Spec   ZabbixGlobalMacroSpec   `json:"spec"`
	Status ZabbixGlobalMacroStatus `json:"status,omitzero"`
}

// GetSyncSpec returns the instance selection and resynchronization settings.
func (m *ZabbixGlobalMacro) GetSyncSpec() *ZabbixSyncSpec { return &m.Spec.ZabbixSyncSpec }

// GetSyncStatus returns the observed generation and conditions.
func (m *ZabbixGlobalMacro) GetSyncStatus() *ZabbixSyncStatus { return &m.Status.ZabbixSyncStatus }

// GetTargets returns the per-instance results.
func (m *ZabbixGlobalMacro) GetTargets() *[]ZabbixGlobalMacroTargetStatus { return &m.Status.Targets }

// +kubebuilder:object:root=true

// ZabbixGlobalMacroList contains a list of ZabbixGlobalMacro.
type ZabbixGlobalMacroList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []ZabbixGlobalMacro `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &ZabbixGlobalMacro{}, &ZabbixGlobalMacroList{})
		return nil
	})
}
