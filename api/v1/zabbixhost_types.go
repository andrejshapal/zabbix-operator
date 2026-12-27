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
	"slices"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// ZabbixHostMonitoredBy is the source that monitors a host, a value of Zabbix exports.
// +kubebuilder:validation:Enum=SERVER;PROXY;PROXY_GROUP
type ZabbixHostMonitoredBy string

// Values of ZabbixHostMonitoredBy.
const (
	ZabbixHostMonitoredByServer     ZabbixHostMonitoredBy = "SERVER"
	ZabbixHostMonitoredByProxy      ZabbixHostMonitoredBy = "PROXY"
	ZabbixHostMonitoredByProxyGroup ZabbixHostMonitoredBy = "PROXY_GROUP"
)

// ZabbixIPMIAuthType is the IPMI authentication algorithm, a value of Zabbix exports.
// +kubebuilder:validation:Enum=DEFAULT;NONE;MD2;MD5;STRAIGHT;OEM;RMCP_PLUS
type ZabbixIPMIAuthType string

// ZabbixIPMIPrivilege is the IPMI privilege level, a value of Zabbix exports.
// +kubebuilder:validation:Enum=CALLBACK;USER;OPERATOR;ADMIN;OEM
type ZabbixIPMIPrivilege string

// ZabbixProxyReference refers to a ZabbixProxy resource.
type ZabbixProxyReference struct {
	// Name is the name of the ZabbixProxy resource. The proxy must be reconciled to every
	// ZabbixInstance the referencing object is synchronized to.
	// +kubebuilder:validation:MinLength=1
	// +required
	Name string `json:"name"`
}

// ZabbixHostSpec defines the desired state of a Zabbix host. Apart from the operator fields
// (zabbixInstanceSelector, resyncPeriod, the references, ipmiPasswordFrom, the TLS fields and the
// valueFrom of macros), its fields match a host of a Zabbix YAML or JSON export, so that an
// exported host can be used as the spec. The groups, templates, proxy and proxy_group of the
// export are replaced by hostGroupRefs, templateRefs, proxyRef and proxyGroupRef, and the
// top-level triggers and graphs of the export that belong to the host are moved into the spec.
// Hosts have no UUIDs: uuid fields of items and other entities must not be set.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/host/object
// +kubebuilder:validation:XValidation:rule="(has(self.monitored_by) && self.monitored_by == 'PROXY') == has(self.proxyRef)",message="proxyRef is required when monitored_by is PROXY and cannot be set otherwise"
// +kubebuilder:validation:XValidation:rule="(has(self.monitored_by) && self.monitored_by == 'PROXY_GROUP') == has(self.proxyGroupRef)",message="proxyGroupRef is required when monitored_by is PROXY_GROUP and cannot be set otherwise"
// +kubebuilder:validation:XValidation:rule="!has(self.ipmi_password) || size(self.ipmi_password) == 0 || !has(self.ipmiPasswordFrom)",message="ipmi_password and ipmiPasswordFrom are mutually exclusive"
// +kubebuilder:validation:XValidation:rule="(has(self.tlsConnect) && self.tlsConnect == 'PSK') || (has(self.tlsAccept) && 'PSK' in self.tlsAccept) ? (has(self.tlsPSKIdentity) && has(self.tlsPSK)) : (!has(self.tlsPSKIdentity) && !has(self.tlsPSK))",message="tlsPSKIdentity and tlsPSK are required when PSK encryption is used and cannot be set otherwise"
// +kubebuilder:validation:XValidation:rule="(has(self.tlsConnect) && self.tlsConnect == 'Certificate') || (has(self.tlsAccept) && 'Certificate' in self.tlsAccept) || ((!has(self.tlsIssuer) || size(self.tlsIssuer) == 0) && (!has(self.tlsSubject) || size(self.tlsSubject) == 0))",message="tlsIssuer and tlsSubject can only be set when certificate encryption is used"
type ZabbixHostSpec struct {
	ZabbixSyncSpec `json:",inline"`

	// Host is the technical name of the host. Zabbix requires it to be unique. Changing it renames
	// the host in Zabbix.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=128
	// +required
	Host string `json:"host"`

	// Name is the visible name of the host. Defaults to the technical name.
	// +kubebuilder:validation:MaxLength=128
	// +optional
	Name string `json:"name,omitempty"`

	// Description is the description of the host.
	// +optional
	Description string `json:"description,omitempty"`

	// MonitoredBy is the source that monitors the host. Defaults to SERVER.
	// +optional
	MonitoredBy ZabbixHostMonitoredBy `json:"monitored_by,omitempty"`

	// ProxyRef is the ZabbixProxy that monitors the host. Replaces the proxy of Zabbix exports.
	// Required when monitored_by is PROXY.
	// +optional
	ProxyRef *ZabbixProxyReference `json:"proxyRef,omitempty"`

	// ProxyGroupRef is the ZabbixProxyGroup that monitors the host. Replaces the proxy_group of
	// Zabbix exports. Required when monitored_by is PROXY_GROUP.
	// +optional
	ProxyGroupRef *ZabbixProxyGroupReference `json:"proxyGroupRef,omitempty"`

	// Status is the status of the host. Defaults to ENABLED.
	// +optional
	Status ZabbixExportStatus `json:"status,omitempty"`

	// IPMIAuthType is the IPMI authentication algorithm. Defaults to DEFAULT.
	// +optional
	IPMIAuthType ZabbixIPMIAuthType `json:"ipmi_authtype,omitempty"`

	// IPMIPrivilege is the IPMI privilege level. Defaults to USER.
	// +optional
	IPMIPrivilege ZabbixIPMIPrivilege `json:"ipmi_privilege,omitempty"`

	// IPMIUsername is the IPMI username.
	// +kubebuilder:validation:MaxLength=16
	// +optional
	IPMIUsername string `json:"ipmi_username,omitempty"`

	// IPMIPassword is the IPMI password. Prefer ipmiPasswordFrom, which reads it from a Secret.
	// +kubebuilder:validation:MaxLength=20
	// +optional
	IPMIPassword string `json:"ipmi_password,omitempty"`

	// IPMIPasswordFrom reads the IPMI password from a Secret in the operator namespace instead of
	// ipmi_password.
	// +optional
	IPMIPasswordFrom *ZabbixSecretValueSource `json:"ipmiPasswordFrom,omitempty"`

	// HostGroupRefs are the ZabbixHostGroups of the host. Replaces the groups of Zabbix exports.
	// +kubebuilder:validation:MinItems=1
	// +listType=atomic
	// +required
	HostGroupRefs []ZabbixHostGroupReference `json:"hostGroupRefs"`

	// TemplateRefs are the ZabbixTemplates linked to the host. Replaces the templates of Zabbix
	// exports.
	// +listType=atomic
	// +optional
	TemplateRefs []ZabbixTemplateReference `json:"templateRefs,omitempty"`

	// Interfaces are the interfaces of the host.
	// +listType=atomic
	// +optional
	Interfaces []ZabbixHostInterface `json:"interfaces,omitempty"`

	// Items are the items of the host.
	// +listType=atomic
	// +optional
	Items []ZabbixItem `json:"items,omitempty"`

	// DiscoveryRules are the low-level discovery rules of the host.
	// +kubebuilder:validation:MaxItems=500
	// +listType=atomic
	// +optional
	DiscoveryRules []ZabbixDiscoveryRule `json:"discovery_rules,omitempty"`

	// HTTPTests are the web scenarios of the host.
	// +listType=atomic
	// +optional
	HTTPTests []ZabbixHTTPTest `json:"httptests,omitempty"`

	// Macros are the user macros of the host.
	// +kubebuilder:validation:MaxItems=1000
	// +listType=atomic
	// +optional
	Macros []ZabbixMacro `json:"macros,omitempty"`

	// InventoryMode is the host inventory mode. Defaults to DISABLED.
	// +optional
	InventoryMode ZabbixInventoryMode `json:"inventory_mode,omitempty"`

	// Inventory is the host inventory. Ignored when inventory_mode is DISABLED. With AUTOMATIC
	// mode, fields populated by items should be omitted.
	// +optional
	Inventory *ZabbixHostInventory `json:"inventory,omitempty"`

	// Tags are the tags of the host.
	// +listType=atomic
	// +optional
	Tags []ZabbixTag `json:"tags,omitempty"`

	// ValueMaps are the value maps of the host.
	// +listType=atomic
	// +optional
	ValueMaps []ZabbixValueMap `json:"valuemaps,omitempty"`

	// Triggers are the triggers of the host whose expressions reference more than one item.
	// Zabbix exports them at the top level of the export instead of in the host.
	// +listType=atomic
	// +optional
	Triggers []ZabbixTrigger `json:"triggers,omitempty"`

	// Graphs are the graphs of the host. Zabbix exports them at the top level of the export
	// instead of in the host.
	// +listType=atomic
	// +optional
	Graphs []ZabbixGraph `json:"graphs,omitempty"`

	// TLSConnect is the encryption of connections to the host. Not part of Zabbix exports.
	// +kubebuilder:default=NoEncryption
	// +optional
	TLSConnect ZabbixProxyEncryption `json:"tlsConnect,omitempty"`

	// TLSAccept is the set of encryption types accepted from the host. Not part of Zabbix exports.
	// +kubebuilder:default={NoEncryption}
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=3
	// +listType=set
	// +optional
	TLSAccept []ZabbixProxyEncryption `json:"tlsAccept,omitempty"`

	// TLSIssuer is the certificate issuer. Used only with certificate encryption.
	// +kubebuilder:validation:MaxLength=1024
	// +optional
	TLSIssuer string `json:"tlsIssuer,omitempty"`

	// TLSSubject is the certificate subject. Used only with certificate encryption.
	// +kubebuilder:validation:MaxLength=1024
	// +optional
	TLSSubject string `json:"tlsSubject,omitempty"`

	// TLSPSKIdentity is the PSK identity, read from a Secret in the operator namespace.
	// Required when PSK encryption is used. The value must not exceed 128 characters.
	// +optional
	TLSPSKIdentity *ZabbixSecretValueSource `json:"tlsPSKIdentity,omitempty"`

	// TLSPSK is the pre-shared key, read from a Secret in the operator namespace. Required when PSK
	// encryption is used. The value must be at least 32 hexadecimal digits.
	// +optional
	TLSPSK *ZabbixSecretValueSource `json:"tlsPSK,omitempty"`
}

// UsesEncryption reports whether the host uses the given encryption in tlsConnect or tlsAccept.
func (s *ZabbixHostSpec) UsesEncryption(encryption ZabbixProxyEncryption) bool {
	return s.TLSConnect == encryption || slices.Contains(s.TLSAccept, encryption)
}

// ZabbixHostInterface is an interface of a host, as in Zabbix exports.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/hostinterface/object
type ZabbixHostInterface struct {
	// Default marks the default interface of its type. Defaults to YES.
	// +optional
	Default ZabbixExportBoolean `json:"default,omitempty"`

	// Type is the interface type. Defaults to ZABBIX.
	// +optional
	Type ZabbixInterfaceType `json:"type,omitempty"`

	// UseIP selects whether connections use the IP address (YES) or the DNS name (NO). Defaults to YES.
	// +optional
	UseIP ZabbixExportBoolean `json:"useip,omitempty"`

	// IP is the IP address of the interface. Defaults to 127.0.0.1.
	// +optional
	IP string `json:"ip,omitempty"`

	// DNS is the DNS name of the interface.
	// +optional
	DNS string `json:"dns,omitempty"`

	// Port is the port of the interface. Defaults to 10050.
	// +optional
	Port string `json:"port,omitempty"`

	// Details are the details of an SNMP interface.
	// +optional
	Details *ZabbixSNMPInterfaceDetails `json:"details,omitempty"`

	// InterfaceRef identifies the interface in the export, e.g. if1. Items and discovery rules
	// refer to it with their interface_ref.
	// +kubebuilder:validation:MinLength=1
	// +required
	InterfaceRef string `json:"interface_ref"`
}

// ZabbixHostInventory is the inventory of a host, as in Zabbix exports.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/host/object#host-inventory
type ZabbixHostInventory struct {
	// Type is the type inventory field.
	// +optional
	Type string `json:"type,omitempty"`

	// TypeFull is the type_full inventory field.
	// +optional
	TypeFull string `json:"type_full,omitempty"`

	// Name is the name inventory field.
	// +optional
	Name string `json:"name,omitempty"`

	// Alias is the alias inventory field.
	// +optional
	Alias string `json:"alias,omitempty"`

	// OS is the os inventory field.
	// +optional
	OS string `json:"os,omitempty"`

	// OSFull is the os_full inventory field.
	// +optional
	OSFull string `json:"os_full,omitempty"`

	// OSShort is the os_short inventory field.
	// +optional
	OSShort string `json:"os_short,omitempty"`

	// SerialnoA is the serialno_a inventory field.
	// +optional
	SerialnoA string `json:"serialno_a,omitempty"`

	// SerialnoB is the serialno_b inventory field.
	// +optional
	SerialnoB string `json:"serialno_b,omitempty"`

	// Tag is the tag inventory field.
	// +optional
	Tag string `json:"tag,omitempty"`

	// AssetTag is the asset_tag inventory field.
	// +optional
	AssetTag string `json:"asset_tag,omitempty"`

	// MacaddressA is the macaddress_a inventory field.
	// +optional
	MacaddressA string `json:"macaddress_a,omitempty"`

	// MacaddressB is the macaddress_b inventory field.
	// +optional
	MacaddressB string `json:"macaddress_b,omitempty"`

	// Hardware is the hardware inventory field.
	// +optional
	Hardware string `json:"hardware,omitempty"`

	// HardwareFull is the hardware_full inventory field.
	// +optional
	HardwareFull string `json:"hardware_full,omitempty"`

	// Software is the software inventory field.
	// +optional
	Software string `json:"software,omitempty"`

	// SoftwareFull is the software_full inventory field.
	// +optional
	SoftwareFull string `json:"software_full,omitempty"`

	// SoftwareAppA is the software_app_a inventory field.
	// +optional
	SoftwareAppA string `json:"software_app_a,omitempty"`

	// SoftwareAppB is the software_app_b inventory field.
	// +optional
	SoftwareAppB string `json:"software_app_b,omitempty"`

	// SoftwareAppC is the software_app_c inventory field.
	// +optional
	SoftwareAppC string `json:"software_app_c,omitempty"`

	// SoftwareAppD is the software_app_d inventory field.
	// +optional
	SoftwareAppD string `json:"software_app_d,omitempty"`

	// SoftwareAppE is the software_app_e inventory field.
	// +optional
	SoftwareAppE string `json:"software_app_e,omitempty"`

	// Contact is the contact inventory field.
	// +optional
	Contact string `json:"contact,omitempty"`

	// Location is the location inventory field.
	// +optional
	Location string `json:"location,omitempty"`

	// LocationLat is the location_lat inventory field.
	// +optional
	LocationLat string `json:"location_lat,omitempty"`

	// LocationLon is the location_lon inventory field.
	// +optional
	LocationLon string `json:"location_lon,omitempty"`

	// Notes is the notes inventory field.
	// +optional
	Notes string `json:"notes,omitempty"`

	// Chassis is the chassis inventory field.
	// +optional
	Chassis string `json:"chassis,omitempty"`

	// Model is the model inventory field.
	// +optional
	Model string `json:"model,omitempty"`

	// HWArch is the hw_arch inventory field.
	// +optional
	HWArch string `json:"hw_arch,omitempty"`

	// Vendor is the vendor inventory field.
	// +optional
	Vendor string `json:"vendor,omitempty"`

	// ContractNumber is the contract_number inventory field.
	// +optional
	ContractNumber string `json:"contract_number,omitempty"`

	// InstallerName is the installer_name inventory field.
	// +optional
	InstallerName string `json:"installer_name,omitempty"`

	// DeploymentStatus is the deployment_status inventory field.
	// +optional
	DeploymentStatus string `json:"deployment_status,omitempty"`

	// URLA is the url_a inventory field.
	// +optional
	URLA string `json:"url_a,omitempty"`

	// URLB is the url_b inventory field.
	// +optional
	URLB string `json:"url_b,omitempty"`

	// URLC is the url_c inventory field.
	// +optional
	URLC string `json:"url_c,omitempty"`

	// HostNetworks is the host_networks inventory field.
	// +optional
	HostNetworks string `json:"host_networks,omitempty"`

	// HostNetmask is the host_netmask inventory field.
	// +optional
	HostNetmask string `json:"host_netmask,omitempty"`

	// HostRouter is the host_router inventory field.
	// +optional
	HostRouter string `json:"host_router,omitempty"`

	// OOBIP is the oob_ip inventory field.
	// +optional
	OOBIP string `json:"oob_ip,omitempty"`

	// OOBNetmask is the oob_netmask inventory field.
	// +optional
	OOBNetmask string `json:"oob_netmask,omitempty"`

	// OOBRouter is the oob_router inventory field.
	// +optional
	OOBRouter string `json:"oob_router,omitempty"`

	// DateHWPurchase is the date_hw_purchase inventory field.
	// +optional
	DateHWPurchase string `json:"date_hw_purchase,omitempty"`

	// DateHWInstall is the date_hw_install inventory field.
	// +optional
	DateHWInstall string `json:"date_hw_install,omitempty"`

	// DateHWExpiry is the date_hw_expiry inventory field.
	// +optional
	DateHWExpiry string `json:"date_hw_expiry,omitempty"`

	// DateHWDecomm is the date_hw_decomm inventory field.
	// +optional
	DateHWDecomm string `json:"date_hw_decomm,omitempty"`

	// SiteAddressA is the site_address_a inventory field.
	// +optional
	SiteAddressA string `json:"site_address_a,omitempty"`

	// SiteAddressB is the site_address_b inventory field.
	// +optional
	SiteAddressB string `json:"site_address_b,omitempty"`

	// SiteAddressC is the site_address_c inventory field.
	// +optional
	SiteAddressC string `json:"site_address_c,omitempty"`

	// SiteCity is the site_city inventory field.
	// +optional
	SiteCity string `json:"site_city,omitempty"`

	// SiteState is the site_state inventory field.
	// +optional
	SiteState string `json:"site_state,omitempty"`

	// SiteCountry is the site_country inventory field.
	// +optional
	SiteCountry string `json:"site_country,omitempty"`

	// SiteZip is the site_zip inventory field.
	// +optional
	SiteZip string `json:"site_zip,omitempty"`

	// SiteRack is the site_rack inventory field.
	// +optional
	SiteRack string `json:"site_rack,omitempty"`

	// SiteNotes is the site_notes inventory field.
	// +optional
	SiteNotes string `json:"site_notes,omitempty"`

	// POC1Name is the poc_1_name inventory field.
	// +optional
	POC1Name string `json:"poc_1_name,omitempty"`

	// POC1Email is the poc_1_email inventory field.
	// +optional
	POC1Email string `json:"poc_1_email,omitempty"`

	// POC1PhoneA is the poc_1_phone_a inventory field.
	// +optional
	POC1PhoneA string `json:"poc_1_phone_a,omitempty"`

	// POC1PhoneB is the poc_1_phone_b inventory field.
	// +optional
	POC1PhoneB string `json:"poc_1_phone_b,omitempty"`

	// POC1Cell is the poc_1_cell inventory field.
	// +optional
	POC1Cell string `json:"poc_1_cell,omitempty"`

	// POC1Screen is the poc_1_screen inventory field.
	// +optional
	POC1Screen string `json:"poc_1_screen,omitempty"`

	// POC1Notes is the poc_1_notes inventory field.
	// +optional
	POC1Notes string `json:"poc_1_notes,omitempty"`

	// POC2Name is the poc_2_name inventory field.
	// +optional
	POC2Name string `json:"poc_2_name,omitempty"`

	// POC2Email is the poc_2_email inventory field.
	// +optional
	POC2Email string `json:"poc_2_email,omitempty"`

	// POC2PhoneA is the poc_2_phone_a inventory field.
	// +optional
	POC2PhoneA string `json:"poc_2_phone_a,omitempty"`

	// POC2PhoneB is the poc_2_phone_b inventory field.
	// +optional
	POC2PhoneB string `json:"poc_2_phone_b,omitempty"`

	// POC2Cell is the poc_2_cell inventory field.
	// +optional
	POC2Cell string `json:"poc_2_cell,omitempty"`

	// POC2Screen is the poc_2_screen inventory field.
	// +optional
	POC2Screen string `json:"poc_2_screen,omitempty"`

	// POC2Notes is the poc_2_notes inventory field.
	// +optional
	POC2Notes string `json:"poc_2_notes,omitempty"`
}

// ZabbixHostStatus defines the observed state of ZabbixHost.
type ZabbixHostStatus struct {
	ZabbixSyncStatus `json:",inline"`

	// Targets records the result and Zabbix identifier for each selected instance.
	// +listType=map
	// +listMapKey=namespace
	// +listMapKey=name
	Targets []ZabbixHostTargetStatus `json:"targets,omitempty"`
}

// ZabbixHostTargetStatus is the host state in a single ZabbixInstance.
type ZabbixHostTargetStatus struct {
	ZabbixTargetStatus `json:",inline"`

	// HostID is the Zabbix ID of the host.
	HostID string `json:"hostID,omitempty"`

	ZabbixImportStatus `json:",inline"`

	// TLSPSKChecksum is the HMAC-SHA256 checksum of the PSK identity and PSK last written to Zabbix,
	// keyed with the API token of the operator in the instance. Zabbix does not return PSKs, so
	// the checksum is used to detect Secret changes.
	// +optional
	TLSPSKChecksum string `json:"tlsPSKChecksum,omitempty"`
}

// GetTargetStatus returns the synchronization result.
func (t ZabbixHostTargetStatus) GetTargetStatus() ZabbixTargetStatus {
	return t.ZabbixTargetStatus
}

// WithTargetStatus returns a copy with the given synchronization result.
func (t ZabbixHostTargetStatus) WithTargetStatus(status ZabbixTargetStatus) ZabbixHostTargetStatus {
	t.ZabbixTargetStatus = status
	return t
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster,path=zabbixhosts,singular=zabbixhost
// +kubebuilder:printcolumn:name="Host",type=string,JSONPath=".spec.host"
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=".status.conditions[?(@.type=='Ready')].status"

// ZabbixHost is the Schema for the zabbixhosts API.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/host/object
type ZabbixHost struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitzero"`

	Spec   ZabbixHostSpec   `json:"spec"`
	Status ZabbixHostStatus `json:"status,omitzero"`
}

// GetSyncSpec returns the instance selection and resynchronization settings.
func (h *ZabbixHost) GetSyncSpec() *ZabbixSyncSpec { return &h.Spec.ZabbixSyncSpec }

// GetSyncStatus returns the observed generation and conditions.
func (h *ZabbixHost) GetSyncStatus() *ZabbixSyncStatus { return &h.Status.ZabbixSyncStatus }

// GetTargets returns the per-instance results.
func (h *ZabbixHost) GetTargets() *[]ZabbixHostTargetStatus { return &h.Status.Targets }

// +kubebuilder:object:root=true

// ZabbixHostList contains a list of ZabbixHost.
type ZabbixHostList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []ZabbixHost `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &ZabbixHost{}, &ZabbixHostList{})
		return nil
	})
}
