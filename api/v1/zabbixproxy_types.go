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

// ZabbixProxyOperatingMode is the operating mode of a Zabbix proxy.
// +kubebuilder:validation:Enum=Active;Passive
type ZabbixProxyOperatingMode string

const (
	// ZabbixProxyActive is a proxy that connects to Zabbix server.
	ZabbixProxyActive ZabbixProxyOperatingMode = "Active"
	// ZabbixProxyPassive is a proxy that Zabbix server connects to.
	ZabbixProxyPassive ZabbixProxyOperatingMode = "Passive"
)

// ZabbixProxyEncryption is a Zabbix proxy connection encryption type.
// +kubebuilder:validation:Enum=NoEncryption;PSK;Certificate
type ZabbixProxyEncryption string

const (
	// ZabbixProxyNoEncryption is an unencrypted connection.
	ZabbixProxyNoEncryption ZabbixProxyEncryption = "NoEncryption"
	// ZabbixProxyPSK is a connection encrypted with a pre-shared key.
	ZabbixProxyPSK ZabbixProxyEncryption = "PSK"
	// ZabbixProxyCertificate is a connection encrypted with a certificate.
	ZabbixProxyCertificate ZabbixProxyEncryption = "Certificate"
)

// ZabbixProxyTimeout is a timeout in seconds with an optional s or m suffix (1s-10m), or a user macro.
// +kubebuilder:validation:MinLength=1
// +kubebuilder:validation:MaxLength=255
// +kubebuilder:validation:Pattern=`^([0-9]+[sm]?|\{\$.+\})$`
// +kubebuilder:validation:XValidation:rule="!self.matches('^[0-9]+[sm]?$') || ((self.matches('^[0-9]+$') ? duration(self + 's') : duration(self)) >= duration('1s') && (self.matches('^[0-9]+$') ? duration(self + 's') : duration(self)) <= duration('10m'))",message="timeout must be between 1s and 10m"
type ZabbixProxyTimeout string

// ZabbixProxyGroupReference refers to a ZabbixProxyGroup resource.
type ZabbixProxyGroupReference struct {
	// Name is the name of the ZabbixProxyGroup resource. The proxy group must be reconciled to
	// every ZabbixInstance the proxy is synchronized to.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:Required
	Name string `json:"name"`
}

// ZabbixSecretKeySelector selects a key of a Secret in the operator namespace.
type ZabbixSecretKeySelector struct {
	// Name is the name of the Secret in the namespace of the operator.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:Required
	Name string `json:"name"`
	// Key is the key of the Secret data holding the value.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:Required
	Key string `json:"key"`
}

// ZabbixSecretValueSource is a value read from a Secret in the operator namespace.
type ZabbixSecretValueSource struct {
	// SecretKeyRef selects the Secret key holding the value.
	// +kubebuilder:validation:Required
	SecretKeyRef ZabbixSecretKeySelector `json:"secretKeyRef"`
}

// ZabbixProxyTimeouts are the proxy-specific item timeouts. Setting them enables custom timeouts,
// which override the global timeouts for the items monitored by the proxy.
type ZabbixProxyTimeouts struct {
	// ZabbixAgent is the timeout for Zabbix agent checks.
	// +kubebuilder:validation:Required
	ZabbixAgent ZabbixProxyTimeout `json:"zabbixAgent"`

	// SimpleCheck is the timeout for simple checks.
	// +kubebuilder:validation:Required
	SimpleCheck ZabbixProxyTimeout `json:"simpleCheck"`

	// SNMPAgent is the timeout for SNMP agent checks.
	// +kubebuilder:validation:Required
	SNMPAgent ZabbixProxyTimeout `json:"snmpAgent"`

	// ExternalCheck is the timeout for external checks.
	// +kubebuilder:validation:Required
	ExternalCheck ZabbixProxyTimeout `json:"externalCheck"`

	// DBMonitor is the timeout for database monitoring checks.
	// +kubebuilder:validation:Required
	DBMonitor ZabbixProxyTimeout `json:"dbMonitor"`

	// HTTPAgent is the timeout for HTTP agent checks.
	// +kubebuilder:validation:Required
	HTTPAgent ZabbixProxyTimeout `json:"httpAgent"`

	// SSHAgent is the timeout for SSH agent checks.
	// +kubebuilder:validation:Required
	SSHAgent ZabbixProxyTimeout `json:"sshAgent"`

	// TelnetAgent is the timeout for Telnet agent checks.
	// +kubebuilder:validation:Required
	TelnetAgent ZabbixProxyTimeout `json:"telnetAgent"`

	// Script is the timeout for script checks.
	// +kubebuilder:validation:Required
	Script ZabbixProxyTimeout `json:"script"`

	// Browser is the timeout for browser checks.
	// +kubebuilder:validation:Required
	Browser ZabbixProxyTimeout `json:"browser"`
}

// ZabbixProxySpec defines the desired state of a Zabbix proxy.
// Zabbix proxies have no UUID; the operator tracks them by ID and falls back to the unique name.
// +kubebuilder:validation:XValidation:rule="!has(self.proxyGroupRef) || (has(self.localAddress) && size(self.localAddress) != 0)",message="localAddress is required when proxyGroupRef is set"
// +kubebuilder:validation:XValidation:rule="has(self.proxyGroupRef) || !has(self.localAddress) || size(self.localAddress) == 0",message="localAddress can only be set when proxyGroupRef is set"
// +kubebuilder:validation:XValidation:rule="self.operatingMode != 'Passive' || (has(self.address) && size(self.address) != 0)",message="address is required for passive proxies"
// +kubebuilder:validation:XValidation:rule="self.operatingMode == 'Passive' || ((!has(self.address) || size(self.address) == 0) && (!has(self.port) || self.port == '10051') && (!has(self.tlsConnect) || self.tlsConnect == 'NoEncryption'))",message="address, port and tlsConnect can only be set for passive proxies"
// +kubebuilder:validation:XValidation:rule="self.operatingMode == 'Active' || ((!has(self.allowedAddresses) || size(self.allowedAddresses) == 0) && (!has(self.tlsAccept) || self.tlsAccept == ['NoEncryption']))",message="allowedAddresses and tlsAccept can only be set for active proxies"
// +kubebuilder:validation:XValidation:rule="(has(self.tlsConnect) && self.tlsConnect == 'PSK') || (has(self.tlsAccept) && 'PSK' in self.tlsAccept) ? (has(self.tlsPSKIdentity) && has(self.tlsPSK)) : (!has(self.tlsPSKIdentity) && !has(self.tlsPSK))",message="tlsPSKIdentity and tlsPSK are required when PSK encryption is used and cannot be set otherwise"
// +kubebuilder:validation:XValidation:rule="(has(self.tlsConnect) && self.tlsConnect == 'Certificate') || (has(self.tlsAccept) && 'Certificate' in self.tlsAccept) || ((!has(self.tlsIssuer) || size(self.tlsIssuer) == 0) && (!has(self.tlsSubject) || size(self.tlsSubject) == 0))",message="tlsIssuer and tlsSubject can only be set when certificate encryption is used"
type ZabbixProxySpec struct {
	ZabbixSyncSpec `json:",inline"`

	// Name is the proxy name in Zabbix. Zabbix requires it to be unique.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=128
	// +kubebuilder:validation:Required
	Name string `json:"name"`

	// ProxyGroupRef refers to the ZabbixProxyGroup the proxy belongs to. The operator sets the
	// Zabbix ID of the proxy group in each instance. Without it, the proxy belongs to no proxy group.
	// +optional
	ProxyGroupRef *ZabbixProxyGroupReference `json:"proxyGroupRef,omitempty"`

	// LocalAddress is the address for active agents. Required when proxyGroupRef is set and
	// forbidden otherwise. IP address or DNS name.
	// +kubebuilder:validation:MaxLength=255
	// +optional
	LocalAddress string `json:"localAddress,omitempty"`

	// LocalPort is the local proxy port number to connect to for active agents.
	// Used only when proxyGroupRef is set. Accepts a port number or a user macro.
	// +kubebuilder:default="10051"
	// +kubebuilder:validation:MaxLength=64
	// +kubebuilder:validation:Pattern=`^([0-9]{1,5}|\{\$.+\})$`
	// +optional
	LocalPort string `json:"localPort,omitempty"`

	// OperatingMode is the type of the proxy.
	// +kubebuilder:validation:Required
	OperatingMode ZabbixProxyOperatingMode `json:"operatingMode"`

	// Description is the description of the proxy.
	// +optional
	Description string `json:"description,omitempty"`

	// AllowedAddresses is a comma-delimited list of IP addresses or DNS names of active Zabbix proxy.
	// Active proxies only.
	// +kubebuilder:validation:MaxLength=255
	// +optional
	AllowedAddresses string `json:"allowedAddresses,omitempty"`

	// Address is the IP address or DNS name to connect to. Required for passive proxies and forbidden
	// for active ones. Accepts user macros.
	// +kubebuilder:validation:MaxLength=255
	// +optional
	Address string `json:"address,omitempty"`

	// Port is the port number to connect to. Passive proxies only. Accepts a port number or a user macro.
	// +kubebuilder:default="10051"
	// +kubebuilder:validation:MaxLength=64
	// +kubebuilder:validation:Pattern=`^([0-9]{1,5}|\{\$.+\})$`
	// +optional
	Port string `json:"port,omitempty"`

	// TLSConnect is the encryption of connections to the proxy. Passive proxies only.
	// +kubebuilder:default=NoEncryption
	// +optional
	TLSConnect ZabbixProxyEncryption `json:"tlsConnect,omitempty"`

	// TLSAccept is the set of encryption types accepted from the proxy. Active proxies only.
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

	// CustomTimeouts overrides the global item timeouts for the proxy. When omitted, the global
	// timeouts are used.
	// +optional
	CustomTimeouts *ZabbixProxyTimeouts `json:"customTimeouts,omitempty"`
}

// UsesEncryption reports whether the proxy uses the given encryption in tlsConnect or tlsAccept.
func (s *ZabbixProxySpec) UsesEncryption(encryption ZabbixProxyEncryption) bool {
	if s.OperatingMode == ZabbixProxyPassive {
		return s.TLSConnect == encryption
	}
	return slices.Contains(s.TLSAccept, encryption)
}

// ZabbixProxyStatus defines the observed state of ZabbixProxy.
type ZabbixProxyStatus struct {
	ZabbixSyncStatus `json:",inline"`

	// Targets records the result and Zabbix identifiers for each selected instance.
	// +listType=map
	// +listMapKey=namespace
	// +listMapKey=name
	Targets []ZabbixProxyTargetStatus `json:"targets,omitempty"`
}

// ZabbixProxyTargetStatus is the proxy state in a single ZabbixInstance.
type ZabbixProxyTargetStatus struct {
	ZabbixTargetStatus `json:",inline"`

	// ProxyID is the Zabbix ID of the proxy.
	ProxyID string `json:"proxyID,omitempty"`
	// ProxyGroupID is the Zabbix ID of the proxy group of the proxy ("0" when it has none).
	ProxyGroupID string `json:"proxyGroupID,omitempty"`
	// State is the proxy state as observed during the last reconciliation (0 - unknown, 1 - offline, 2 - online).
	State string `json:"state,omitempty"`
	// Version is the proxy version, e.g. 70400, as observed during the last reconciliation.
	Version string `json:"version,omitempty"`
	// Compatibility is the version compatibility with Zabbix server
	// (0 - undefined, 1 - current, 2 - outdated, 3 - unsupported).
	Compatibility string `json:"compatibility,omitempty"`
	// LastAccess is the time the proxy last connected to Zabbix server, as observed during the last reconciliation.
	// +optional
	LastAccess *metav1.Time `json:"lastAccess,omitempty"`
	// TLSPSKChecksum is the SHA-256 checksum of the PSK identity and PSK last written to Zabbix.
	// Zabbix does not return PSKs, so the checksum is used to detect Secret changes.
	// +optional
	TLSPSKChecksum string `json:"tlsPSKChecksum,omitempty"`
}

// GetTargetStatus returns the synchronization result.
func (t ZabbixProxyTargetStatus) GetTargetStatus() ZabbixTargetStatus { return t.ZabbixTargetStatus }

// WithTargetStatus returns a copy with the given synchronization result.
func (t ZabbixProxyTargetStatus) WithTargetStatus(status ZabbixTargetStatus) ZabbixProxyTargetStatus {
	t.ZabbixTargetStatus = status
	return t
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster
// +kubebuilder:printcolumn:name="Proxy",type=string,JSONPath=".spec.name"
// +kubebuilder:printcolumn:name="Mode",type=string,JSONPath=".spec.operatingMode"
// +kubebuilder:printcolumn:name="Proxy Group",type=string,JSONPath=".spec.proxyGroupRef.name"
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=".status.conditions[?(@.type=='Ready')].status"

// ZabbixProxy is the Schema for the zabbixproxies API.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/proxy/object
type ZabbixProxy struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitzero"`

	Spec   ZabbixProxySpec   `json:"spec"`
	Status ZabbixProxyStatus `json:"status,omitzero"`
}

// GetSyncSpec returns the instance selection and resynchronization settings.
func (p *ZabbixProxy) GetSyncSpec() *ZabbixSyncSpec { return &p.Spec.ZabbixSyncSpec }

// GetSyncStatus returns the observed generation and conditions.
func (p *ZabbixProxy) GetSyncStatus() *ZabbixSyncStatus { return &p.Status.ZabbixSyncStatus }

// GetTargets returns the per-instance results.
func (p *ZabbixProxy) GetTargets() *[]ZabbixProxyTargetStatus { return &p.Status.Targets }

// +kubebuilder:object:root=true

// ZabbixProxyList contains a list of ZabbixProxy.
type ZabbixProxyList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []ZabbixProxy `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &ZabbixProxy{}, &ZabbixProxyList{})
		return nil
	})
}
