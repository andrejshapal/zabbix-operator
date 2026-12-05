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

// ZabbixHostGroupSpec defines the desired state of ZabbixHostGroup.
type ZabbixHostGroupSpec struct {
	// ResyncPeriod controls how often a successfully reconciled host group is
	// checked against Zabbix. Zero disables periodic reconciliation.
	// When omitted, the operator-wide default is used.
	ResyncPeriod *metav1.Duration `json:"resyncPeriod,omitempty"`

	// ZabbixInstanceSelector selects all ZabbixInstances that receive this host group.
	// +kubebuilder:validation:Required
	ZabbixInstanceSelector metav1.LabelSelector `json:"zabbixInstanceSelector"`

	// Name is the host group name in Zabbix.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:Required
	Name string `json:"name"`

	// UUID is the Zabbix UUID used to identify the host group.
	// Zabbix does not allow changing the UUID after creation.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:Required
	UUID string `json:"uuid"`
}

// ZabbixHostGroupStatus defines the observed state of ZabbixHostGroup.
type ZabbixHostGroupStatus struct {
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// Targets records the result and Zabbix identifier for each selected instance.
	// +listType=map
	// +listMapKey=namespace
	// +listMapKey=name
	Targets []ZabbixHostGroupTargetStatus `json:"targets,omitempty"`

	// Conditions represent the current state of the resource.
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

type ZabbixHostGroupTargetStatus struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	GroupID   string `json:"groupID,omitempty"`
	Flags     string `json:"flags,omitempty"`
	UUID      string `json:"uuid,omitempty"`
	Ready     bool   `json:"ready"`
	Message   string `json:"message,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster

// ZabbixHostGroup is the Schema for the zabbixhostgroups API.
type ZabbixHostGroup struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitzero"`

	Spec   ZabbixHostGroupSpec   `json:"spec"`
	Status ZabbixHostGroupStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// ZabbixHostGroupList contains a list of ZabbixHostGroup.
type ZabbixHostGroupList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []ZabbixHostGroup `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &ZabbixHostGroup{}, &ZabbixHostGroupList{})
		return nil
	})
}
