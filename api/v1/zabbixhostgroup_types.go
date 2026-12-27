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

//nolint:dupl // Host and template groups are separate kinds with the same schema.
package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster

// ZabbixHostGroup is the Schema for the zabbixhostgroups API.
// https://www.zabbix.com/documentation/current/en/manual/api/reference/hostgroup/object
type ZabbixHostGroup struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitzero"`

	Spec   ZabbixGroupSpec   `json:"spec"`
	Status ZabbixGroupStatus `json:"status,omitzero"`
}

// GetGroupSpec returns the desired group state.
func (g *ZabbixHostGroup) GetGroupSpec() *ZabbixGroupSpec { return &g.Spec }

// GetSyncSpec returns the instance selection and resynchronization settings.
func (g *ZabbixHostGroup) GetSyncSpec() *ZabbixSyncSpec { return &g.Spec.ZabbixSyncSpec }

// GetSyncStatus returns the observed generation and conditions.
func (g *ZabbixHostGroup) GetSyncStatus() *ZabbixSyncStatus { return &g.Status.ZabbixSyncStatus }

// GetTargets returns the per-instance results.
func (g *ZabbixHostGroup) GetTargets() *[]ZabbixGroupTargetStatus { return &g.Status.Targets }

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
