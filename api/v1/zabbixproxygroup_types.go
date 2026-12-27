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

// ZabbixProxyGroupSpec defines the desired state of a Zabbix proxy group.
// Zabbix proxy groups have no UUID; the operator tracks them by ID and falls back to the unique name.
type ZabbixProxyGroupSpec struct {
	ZabbixSyncSpec `json:",inline"`

	// Name is the proxy group name in Zabbix. Zabbix requires it to be unique.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=255
	// +kubebuilder:validation:Required
	Name string `json:"name"`

	// Description is the description of the proxy group.
	// +optional
	Description string `json:"description,omitempty"`

	// FailoverDelay is the period during which a proxy in the proxy group must communicate with
	// Zabbix server to be considered online. Accepts seconds with an optional s, m or h suffix
	// (10s-15m) or a user macro.
	// +kubebuilder:default="1m"
	// +kubebuilder:validation:MaxLength=255
	// +kubebuilder:validation:Pattern=`^([0-9]+[smh]?|\{\$.+\})$`
	// +kubebuilder:validation:XValidation:rule="!self.matches('^[0-9]+[smh]?$') || ((self.matches('^[0-9]+$') ? duration(self + 's') : duration(self)) >= duration('10s') && (self.matches('^[0-9]+$') ? duration(self + 's') : duration(self)) <= duration('15m'))",message="failoverDelay must be between 10s and 15m"
	// +optional
	FailoverDelay string `json:"failoverDelay,omitempty"`

	// MinOnline is the minimum number of online proxies required to keep the proxy group online.
	// Accepts a number (1-1000) or a user macro.
	// +kubebuilder:default="1"
	// +kubebuilder:validation:MaxLength=255
	// +kubebuilder:validation:Pattern=`^([0-9]+|\{\$.+\})$`
	// +kubebuilder:validation:XValidation:rule="!self.matches('^[0-9]+$') || (int(self) >= 1 && int(self) <= 1000)",message="minOnline must be between 1 and 1000"
	// +optional
	MinOnline string `json:"minOnline,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster

// ZabbixProxyGroup is the Schema for the zabbixproxygroups API.
// https://www.zabbix.com/documentation/current/en/manual/api/reference/proxygroup/object
type ZabbixProxyGroup struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitzero"`

	Spec   ZabbixProxyGroupSpec `json:"spec"`
	Status ZabbixGroupStatus    `json:"status,omitzero"`
}

// GetSyncSpec returns the instance selection and resynchronization settings.
func (g *ZabbixProxyGroup) GetSyncSpec() *ZabbixSyncSpec { return &g.Spec.ZabbixSyncSpec }

// GetSyncStatus returns the observed generation and conditions.
func (g *ZabbixProxyGroup) GetSyncStatus() *ZabbixSyncStatus { return &g.Status.ZabbixSyncStatus }

// GetTargets returns the per-instance results.
func (g *ZabbixProxyGroup) GetTargets() *[]ZabbixGroupTargetStatus { return &g.Status.Targets }

// +kubebuilder:object:root=true

// ZabbixProxyGroupList contains a list of ZabbixProxyGroup.
type ZabbixProxyGroupList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []ZabbixProxyGroup `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &ZabbixProxyGroup{}, &ZabbixProxyGroupList{})
		return nil
	})
}
