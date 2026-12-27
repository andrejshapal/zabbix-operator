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
)

// ZabbixSyncSpec selects the ZabbixInstances that receive a Zabbix object and controls its resynchronization.
type ZabbixSyncSpec struct {
	// ResyncPeriod controls how often a successfully reconciled object is
	// checked against Zabbix. Zero disables periodic reconciliation.
	// When omitted, the operator-wide default is used.
	// +kubebuilder:validation:XValidation:rule="duration(self) >= duration('0s')",message="resyncPeriod must not be negative"
	ResyncPeriod *metav1.Duration `json:"resyncPeriod,omitempty"`

	// FullDriftCheckPeriod limits full exports of unchanged hosts and templates.
	// Omitted or zero checks on every reconciliation.
	// +kubebuilder:validation:XValidation:rule="duration(self) >= duration('0s')",message="fullDriftCheckPeriod must not be negative"
	FullDriftCheckPeriod *metav1.Duration `json:"fullDriftCheckPeriod,omitempty"`

	// TODO: add an operator flag to restrict the selection to the namespaces allowed for the object
	// (namespace-wide mode), so that namespaces owned by different teams cannot push objects into each
	// other's instances. Today these resources are cluster-scoped and select instances cluster-wide.

	// ZabbixInstanceSelector selects all ZabbixInstances that receive this object.
	// Instances are selected in all namespaces.
	// +kubebuilder:validation:Required
	ZabbixInstanceSelector metav1.LabelSelector `json:"zabbixInstanceSelector"`
}

// ZabbixGroupSpec defines the desired state of a Zabbix host group or template group.
type ZabbixGroupSpec struct {
	ZabbixSyncSpec `json:",inline"`

	// Name is the group name in Zabbix.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:Required
	Name string `json:"name"`

	// UUID is the Zabbix UUID used to identify the group.
	// Zabbix does not allow changing the UUID after creation.
	// +kubebuilder:validation:Pattern=`^[0-9a-f]{32}$`
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="uuid is immutable"
	// +kubebuilder:validation:Required
	UUID string `json:"uuid"`
}

// ZabbixSyncStatus is the observed state shared by resources synchronized to ZabbixInstances.
type ZabbixSyncStatus struct {
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
	// Conditions represent the current state of the resource.
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// ZabbixTargetStatus is the synchronization result in a single ZabbixInstance.
type ZabbixTargetStatus struct {
	Name               string       `json:"name"`
	Namespace          string       `json:"namespace"`
	Ready              bool         `json:"ready"`
	Message            string       `json:"message,omitempty"`
	ObservedGeneration int64        `json:"observedGeneration,omitempty"`
	InstanceUID        string       `json:"instanceUID,omitempty"`
	Reason             string       `json:"reason,omitempty"`
	LastTransitionTime *metav1.Time `json:"lastTransitionTime,omitempty"`
	LastDriftCheck     *metav1.Time `json:"lastDriftCheck,omitempty"`
	// LastReconcileRequest identifies the last successfully processed manual request.
	LastReconcileRequest string `json:"lastReconcileRequest,omitempty"`
}

// ReadyFor rejects stale IDs when an instance is recreated under the same name.
func (s ZabbixTargetStatus) ReadyFor(instance *ZabbixInstance, generation int64) bool {
	return s.Ready && s.ObservedGeneration == generation && s.Name == instance.Name &&
		s.Namespace == instance.Namespace && s.InstanceUID == string(instance.UID)
}

// ZabbixGroupStatus defines the observed state of a Zabbix host group, template group or proxy group.
type ZabbixGroupStatus struct {
	ZabbixSyncStatus `json:",inline"`

	// Targets records the result and Zabbix identifier for each selected instance.
	// +listType=map
	// +listMapKey=namespace
	// +listMapKey=name
	Targets []ZabbixGroupTargetStatus `json:"targets,omitempty"`
}

// ZabbixGroupTargetStatus is the group state in a single ZabbixInstance.
type ZabbixGroupTargetStatus struct {
	ZabbixTargetStatus `json:",inline"`

	// GroupID is the Zabbix ID of the group (groupid, or proxy_groupid for proxy groups).
	GroupID string `json:"groupID,omitempty"`
	// UUID is the Zabbix UUID of the group. Reported for host groups and template groups only.
	UUID string `json:"uuid,omitempty"`
	// Flags is the Zabbix origin of the group (0 - plain, 4 - discovered). Reported for host groups only.
	Flags string `json:"flags,omitempty"`
	// State is the proxy group state as observed during the last reconciliation
	// (0 - unknown, 1 - offline, 2 - recovering, 3 - online, 4 - degrading). Reported for proxy groups only.
	State string `json:"state,omitempty"`
}

// GetTargetStatus returns the synchronization result.
func (t ZabbixGroupTargetStatus) GetTargetStatus() ZabbixTargetStatus { return t.ZabbixTargetStatus }

// WithTargetStatus returns a copy with the given synchronization result.
func (t ZabbixGroupTargetStatus) WithTargetStatus(status ZabbixTargetStatus) ZabbixGroupTargetStatus {
	t.ZabbixTargetStatus = status
	return t
}
