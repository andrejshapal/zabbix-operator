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

// ZabbixTemplateGroupReference refers to a ZabbixTemplateGroup resource.
type ZabbixTemplateGroupReference struct {
	// Name is the name of the ZabbixTemplateGroup resource. The template group must be reconciled
	// to every ZabbixInstance the referencing object is synchronized to.
	// +kubebuilder:validation:MinLength=1
	// +required
	Name string `json:"name"`
}

// ZabbixHostGroupReference refers to a ZabbixHostGroup resource.
type ZabbixHostGroupReference struct {
	// Name is the name of the ZabbixHostGroup resource. The host group must be reconciled to every
	// ZabbixInstance the referencing object is synchronized to.
	// +kubebuilder:validation:MinLength=1
	// +required
	Name string `json:"name"`
}

// ZabbixTemplateReference refers to a ZabbixTemplate resource.
type ZabbixTemplateReference struct {
	// Name is the name of the ZabbixTemplate resource. The template must be reconciled to every
	// ZabbixInstance the referencing object is synchronized to.
	// +kubebuilder:validation:MinLength=1
	// +required
	Name string `json:"name"`
}

// ZabbixTemplateSpec defines the desired state of a Zabbix template. Apart from the operator
// fields (zabbixInstanceSelector, resyncPeriod, templateGroupRefs, templateRefs and the valueFrom
// of macros), its fields match a template of a Zabbix YAML or JSON export, so that an exported
// template can be used as the spec. The groups and templates of the export are replaced by
// templateGroupRefs and templateRefs, and the top-level triggers and graphs of the export that
// belong to the template are moved into the spec.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/template/object
// +kubebuilder:validation:XValidation:rule="has(self.uuid) == has(oldSelf.uuid) && (!has(self.uuid) || self.uuid == oldSelf.uuid)",message="uuid is immutable"
type ZabbixTemplateSpec struct {
	ZabbixSyncSpec `json:",inline"`

	// TemplateGroupRefs are the ZabbixTemplateGroup resources the template belongs to.
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=100
	// +listType=map
	// +listMapKey=name
	// +required
	TemplateGroupRefs []ZabbixTemplateGroupReference `json:"templateGroupRefs"`

	// TemplateRefs are the ZabbixTemplate resources linked to the template.
	// +kubebuilder:validation:MaxItems=100
	// +listType=map
	// +listMapKey=name
	// +optional
	TemplateRefs []ZabbixTemplateReference `json:"templateRefs,omitempty"`

	// UUID is the universal identifier of the template, 32 lowercase hexadecimal characters. Zabbix
	// identifies the template by it in every instance. When omitted, the operator derives it from
	// the resource name. Immutable.
	// +kubebuilder:validation:Pattern=`^[0-9a-f]{32}$`
	// +optional
	UUID string `json:"uuid,omitempty"`

	// Template is the technical name of the template. Zabbix requires it to be unique.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=128
	// +required
	Template string `json:"template"`

	// Name is the visible name of the template. Defaults to the technical name.
	// +kubebuilder:validation:MaxLength=128
	// +optional
	Name string `json:"name,omitempty"`

	// Description is the description of the template.
	// +optional
	Description string `json:"description,omitempty"`

	// WizardReady marks the template as available in the Host Wizard.
	// +optional
	WizardReady ZabbixExportBoolean `json:"wizard_ready,omitempty"`

	// Readme is the setup instructions of the template, displayed in the Host Wizard.
	// +optional
	Readme string `json:"readme,omitempty"`

	// Vendor identifies the vendor of the template.
	// +optional
	Vendor *ZabbixTemplateVendor `json:"vendor,omitempty"`

	// Tags are the tags of the template.
	// +listType=atomic
	// +optional
	Tags []ZabbixTag `json:"tags,omitempty"`

	// Macros are the user macros of the template.
	// +kubebuilder:validation:MaxItems=1000
	// +listType=atomic
	// +optional
	Macros []ZabbixHostMacro `json:"macros,omitempty"`

	// ValueMaps are the value maps of the template.
	// +listType=atomic
	// +optional
	ValueMaps []ZabbixValueMap `json:"valuemaps,omitempty"`

	// Items are the items of the template.
	// +listType=atomic
	// +optional
	Items []ZabbixItem `json:"items,omitempty"`

	// DiscoveryRules are the low-level discovery rules of the template.
	// +kubebuilder:validation:MaxItems=500
	// +listType=atomic
	// +optional
	DiscoveryRules []ZabbixDiscoveryRule `json:"discovery_rules,omitempty"`

	// Triggers are the triggers of the template whose expressions reference more than one item.
	// Zabbix exports them at the top level of the export instead of in the template.
	// +listType=atomic
	// +optional
	Triggers []ZabbixTrigger `json:"triggers,omitempty"`

	// Graphs are the graphs of the template. Zabbix exports them at the top level of the export
	// instead of in the template.
	// +listType=atomic
	// +optional
	Graphs []ZabbixGraph `json:"graphs,omitempty"`

	// HTTPTests are the web scenarios of the template.
	// +listType=atomic
	// +optional
	HTTPTests []ZabbixHTTPTest `json:"httptests,omitempty"`

	// Dashboards are the dashboards of the template.
	// +listType=atomic
	// +optional
	Dashboards []ZabbixDashboard `json:"dashboards,omitempty"`
}

// ZabbixTemplateStatus defines the observed state of ZabbixTemplate.
type ZabbixTemplateStatus struct {
	ZabbixSyncStatus `json:",inline"`

	// Targets records the result and Zabbix identifier for each selected instance.
	// +listType=map
	// +listMapKey=namespace
	// +listMapKey=name
	Targets []ZabbixTemplateTargetStatus `json:"targets,omitempty"`
}

// ZabbixImportStatus identifies the document last imported into an instance and the export of
// the imported object, so that changes of either are detected without comparing the documents.
type ZabbixImportStatus struct {
	// DocumentChecksum identifies the export document last imported. The document contains secret
	// values, which Zabbix does not export, so the checksum is an HMAC-SHA256 keyed with the API
	// token of the operator in the instance.
	// +optional
	DocumentChecksum string `json:"documentChecksum,omitempty"`
	// ExportChecksum is the SHA-256 checksum of the Zabbix export of the object after the last
	// import. A different checksum of the current export means that the object was changed in
	// Zabbix, and the document is imported again.
	// +optional
	ExportChecksum string `json:"exportChecksum,omitempty"`
}

// ZabbixTemplateTargetStatus is the template state in a single ZabbixInstance.
type ZabbixTemplateTargetStatus struct {
	ZabbixTargetStatus `json:",inline"`

	// TemplateID is the Zabbix ID of the template.
	TemplateID string `json:"templateID,omitempty"`

	ZabbixImportStatus `json:",inline"`
}

// GetTargetStatus returns the synchronization result.
func (t ZabbixTemplateTargetStatus) GetTargetStatus() ZabbixTargetStatus {
	return t.ZabbixTargetStatus
}

// WithTargetStatus returns a copy with the given synchronization result.
func (t ZabbixTemplateTargetStatus) WithTargetStatus(status ZabbixTargetStatus) ZabbixTemplateTargetStatus {
	t.ZabbixTargetStatus = status
	return t
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster,path=zabbixtemplates,singular=zabbixtemplate
// +kubebuilder:printcolumn:name="Template",type=string,JSONPath=".spec.template"
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=".status.conditions[?(@.type=='Ready')].status"

// ZabbixTemplate is the Schema for the zabbixtemplates API.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/template/object
type ZabbixTemplate struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitzero"`

	Spec   ZabbixTemplateSpec   `json:"spec"`
	Status ZabbixTemplateStatus `json:"status,omitzero"`
}

// GetSyncSpec returns the instance selection and resynchronization settings.
func (t *ZabbixTemplate) GetSyncSpec() *ZabbixSyncSpec { return &t.Spec.ZabbixSyncSpec }

// GetSyncStatus returns the observed generation and conditions.
func (t *ZabbixTemplate) GetSyncStatus() *ZabbixSyncStatus { return &t.Status.ZabbixSyncStatus }

// GetTargets returns the per-instance results.
func (t *ZabbixTemplate) GetTargets() *[]ZabbixTemplateTargetStatus { return &t.Status.Targets }

// +kubebuilder:object:root=true

// ZabbixTemplateList contains a list of ZabbixTemplate.
type ZabbixTemplateList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []ZabbixTemplate `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &ZabbixTemplate{}, &ZabbixTemplateList{})
		return nil
	})
}
