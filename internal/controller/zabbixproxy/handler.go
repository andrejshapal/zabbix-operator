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

package zabbixproxy

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixsync"
)

// Zabbix values of proxy properties.
const (
	noProxyGroup        = "0"
	defaultPort         = "10051"
	modeActive          = "0"
	modePassive         = "1"
	timeoutsDisabled    = "0"
	timeoutsEnabled     = "1"
	encryptionNone      = 1
	encryptionPSK       = 2
	encryptionCert      = 4
	fieldName           = "name"
	fieldProxyGroupID   = "proxy_groupid"
	fieldTLSConnect     = "tls_connect"
	fieldTLSAccept      = "tls_accept"
	fieldPSKIdentity    = "tls_psk_identity"
	fieldPSK            = "tls_psk"
	fieldDescription    = "description"
	fieldOperatingMode  = "operating_mode"
	fieldAllowed        = "allowed_addresses"
	fieldCustomTimeouts = "custom_timeouts"
	maxPSKIdentityLen   = 128
)

var pskPattern = regexp.MustCompile(`^[0-9a-fA-F]{32,512}$`)

var encryptionValues = map[zabbixv1.ZabbixProxyEncryption]int{
	zabbixv1.ZabbixProxyNoEncryption: encryptionNone,
	zabbixv1.ZabbixProxyPSK:          encryptionPSK,
	zabbixv1.ZabbixProxyCertificate:  encryptionCert,
}

// proxyHandler identifies proxies by ID, falling back to the unique name, and manages all writable properties.
type proxyHandler struct {
	api API
	// reader reads the referenced ZabbixProxyGroups and PSK Secrets.
	reader            client.Reader
	instance          *zabbixv1.ZabbixInstance
	operatorNamespace string
}

// pskValue is a PSK identity and PSK read from Secrets.
type pskValue struct {
	identity, key string
}

// checksum identifies the PSK without revealing it.
func (p *pskValue) checksum() string {
	sum := sha256.Sum256([]byte(p.identity + "\x00" + p.key))
	return hex.EncodeToString(sum[:])
}

// desired returns the normalized writable properties requested by the spec. Properties that do
// not apply to the operating mode, proxy group or encryption are omitted: Zabbix resets them to
// their defaults when the mode changes. Write-only PSK properties are not included.
func desired(spec *zabbixv1.ZabbixProxySpec, proxyGroupID string) Proxy {
	want := Proxy{
		fieldName:           spec.Name,
		fieldProxyGroupID:   proxyGroupID,
		fieldDescription:    spec.Description,
		fieldCustomTimeouts: timeoutsDisabled,
	}
	if proxyGroupID != noProxyGroup {
		want["local_address"] = spec.LocalAddress
		want["local_port"] = cmp.Or(spec.LocalPort, defaultPort)
	}
	if spec.OperatingMode == zabbixv1.ZabbixProxyPassive {
		want[fieldOperatingMode] = modePassive
		want["address"] = spec.Address
		want["port"] = cmp.Or(spec.Port, defaultPort)
		want[fieldTLSConnect] = strconv.Itoa(encryptionValues[cmp.Or(spec.TLSConnect, zabbixv1.ZabbixProxyNoEncryption)])
	} else {
		want[fieldOperatingMode] = modeActive
		want[fieldAllowed] = spec.AllowedAddresses
		accept := 0
		for _, encryption := range spec.TLSAccept {
			accept |= encryptionValues[encryption]
		}
		want[fieldTLSAccept] = strconv.Itoa(cmp.Or(accept, encryptionNone))
	}
	if spec.UsesEncryption(zabbixv1.ZabbixProxyCertificate) {
		want["tls_issuer"] = spec.TLSIssuer
		want["tls_subject"] = spec.TLSSubject
	}
	if t := spec.CustomTimeouts; t != nil {
		want[fieldCustomTimeouts] = timeoutsEnabled
		maps.Copy(want, Proxy{
			"timeout_zabbix_agent":   string(t.ZabbixAgent),
			"timeout_simple_check":   string(t.SimpleCheck),
			"timeout_snmp_agent":     string(t.SNMPAgent),
			"timeout_external_check": string(t.ExternalCheck),
			"timeout_db_monitor":     string(t.DBMonitor),
			"timeout_http_agent":     string(t.HTTPAgent),
			"timeout_ssh_agent":      string(t.SSHAgent),
			"timeout_telnet_agent":   string(t.TelnetAgent),
			"timeout_script":         string(t.Script),
			"timeout_browser":        string(t.Browser),
		})
	}
	return want
}

// changedFields lists the desired properties that differ in Zabbix.
func changedFields(current, want Proxy) []string {
	var changed []string
	for _, field := range slices.Sorted(maps.Keys(want)) {
		observed := current[field]
		if field == fieldProxyGroupID {
			observed = cmp.Or(observed, noProxyGroup)
		}
		if observed != want[field] {
			changed = append(changed, field)
		}
	}
	return changed
}

// usesPSK reports whether the proxy in Zabbix uses PSK encryption.
func usesPSK(proxy Proxy) bool {
	accept, _ := strconv.Atoi(proxy[fieldTLSAccept])
	return proxy[fieldTLSConnect] == strconv.Itoa(encryptionPSK) || accept&encryptionPSK != 0
}

// Ensure creates or updates the proxy.
func (h *proxyHandler) Ensure(
	ctx context.Context,
	obj *zabbixv1.ZabbixProxy,
	target zabbixv1.ZabbixProxyTargetStatus,
) (zabbixv1.ZabbixProxyTargetStatus, error) {
	spec := &obj.Spec
	proxyGroupID, err := h.proxyGroupID(ctx, spec.ProxyGroupRef)
	if err != nil {
		return target, err
	}
	psk, err := h.psk(ctx, spec)
	if err != nil {
		return target, err
	}
	want := desired(spec, proxyGroupID)
	proxy, err := h.find(ctx, spec.Name, target.ProxyID)
	if err != nil {
		return target, fmt.Errorf("get proxy: %w", err)
	}
	logger := log.FromContext(ctx)
	if proxy == nil {
		params := maps.Clone(want)
		if psk != nil {
			params[fieldPSKIdentity], params[fieldPSK] = psk.identity, psk.key
		}
		proxyID, err := h.api.Create(ctx, params)
		if err != nil {
			return target, fmt.Errorf("create proxy %q: %w", spec.Name, err)
		}
		target.ProxyID = proxyID
		if proxy, err = h.confirm(ctx, proxyID, "created"); err != nil {
			return target, err
		}
		logger.Info("Created Zabbix proxy", "name", spec.Name, "proxyID", proxyID)
	} else {
		changed := changedFields(proxy, want)
		// Zabbix does not return PSKs, so they are written when the Secrets change or PSK is enabled.
		writePSK := psk != nil && (psk.checksum() != target.TLSPSKChecksum || !usesPSK(proxy))
		if len(changed) > 0 || writePSK {
			proxyID := proxy[fieldProxyID]
			// All desired properties are sent, because Zabbix validates them against the new mode.
			params := maps.Clone(want)
			params[fieldProxyID] = proxyID
			if writePSK {
				params[fieldPSKIdentity], params[fieldPSK] = psk.identity, psk.key
				changed = append(changed, fieldPSKIdentity, fieldPSK)
			}
			if err := h.api.Update(ctx, params); err != nil {
				return target, fmt.Errorf("update proxy %q: %w", proxyID, err)
			}
			if proxy, err = h.confirm(ctx, proxyID, "updated"); err != nil {
				return target, err
			}
			logger.Info("Updated Zabbix proxy", "name", spec.Name, "proxyID", proxyID, "fields", changed)
		}
	}

	target.ProxyID = proxy[fieldProxyID]
	target.ProxyGroupID = cmp.Or(proxy[fieldProxyGroupID], noProxyGroup)
	target.State = proxy[fieldState]
	target.Version = proxy[fieldVersion]
	target.Compatibility = proxy[fieldCompatibility]
	target.LastAccess = nil
	if lastAccess, err := strconv.ParseInt(proxy[fieldLastAccess], 10, 64); err == nil && lastAccess > 0 {
		t := metav1.NewTime(time.Unix(lastAccess, 0))
		target.LastAccess = &t
	}
	target.TLSPSKChecksum = ""
	if psk != nil {
		target.TLSPSKChecksum = psk.checksum()
	}
	return target, nil
}

// confirm reads a proxy back after it was written.
func (h *proxyHandler) confirm(ctx context.Context, proxyID, action string) (Proxy, error) {
	proxy, err := h.api.Get(ctx, proxyID)
	if err != nil {
		return nil, fmt.Errorf("verify %s proxy %q: %w", action, proxyID, err)
	}
	if proxy == nil {
		return nil, fmt.Errorf("%s proxy %q could not be confirmed", action, proxyID)
	}
	return proxy, nil
}

// Delete deletes the proxy and confirms that it is gone.
func (h *proxyHandler) Delete(ctx context.Context, obj *zabbixv1.ZabbixProxy, target zabbixv1.ZabbixProxyTargetStatus) error {
	proxy, err := h.find(ctx, obj.Spec.Name, target.ProxyID)
	if err != nil {
		return fmt.Errorf("get proxy before delete: %w", err)
	}
	if proxy == nil {
		return nil
	}
	proxyID := proxy[fieldProxyID]
	if err := h.api.Delete(ctx, proxyID); err != nil {
		return fmt.Errorf("delete proxy %q: %w", proxyID, err)
	}
	log.FromContext(ctx).Info("Deleted Zabbix proxy", "name", proxy[fieldName], "proxyID", proxyID)
	remaining, err := h.api.Get(ctx, proxyID)
	if err != nil {
		return fmt.Errorf("confirm deletion of proxy %q: %w", proxyID, err)
	}
	if remaining != nil {
		return fmt.Errorf("proxy %q still exists after delete", proxyID)
	}
	return nil
}

// find looks the proxy up by its last known ID and falls back to the name, which Zabbix keeps unique.
func (h *proxyHandler) find(ctx context.Context, name, proxyID string) (Proxy, error) {
	if proxyID != "" {
		proxy, err := h.api.Get(ctx, proxyID)
		if err != nil || proxy != nil {
			return proxy, err
		}
	}
	return h.api.GetByName(ctx, name)
}

// proxyGroupID resolves the Zabbix ID of the referenced proxy group in the instance of the handler.
func (h *proxyHandler) proxyGroupID(ctx context.Context, ref *zabbixv1.ZabbixProxyGroupReference) (string, error) {
	if ref == nil {
		return noProxyGroup, nil
	}
	group := &zabbixv1.ZabbixProxyGroup{}
	if err := h.reader.Get(ctx, client.ObjectKey{Name: ref.Name}, group); err != nil {
		if apierrors.IsNotFound(err) {
			return "", zabbixsync.NewDependencyError("ZabbixProxyGroup %q does not exist", ref.Name)
		}
		return "", fmt.Errorf("get ZabbixProxyGroup %q: %w", ref.Name, err)
	}
	if !group.DeletionTimestamp.IsZero() {
		return "", zabbixsync.NewDependencyError("ZabbixProxyGroup %q is being deleted", ref.Name)
	}
	for _, target := range group.Status.Targets {
		if target.ReadyFor(h.instance, group.Generation) && target.GroupID != "" {
			return target.GroupID, nil
		}
	}
	return "", zabbixsync.NewDependencyError("ZabbixProxyGroup %q is not ready in ZabbixInstance %s/%s",
		ref.Name, h.instance.Namespace, h.instance.Name)
}

// psk reads the PSK identity and PSK from Secrets in the operator namespace when PSK encryption is used.
// Errors never include the values.
func (h *proxyHandler) psk(ctx context.Context, spec *zabbixv1.ZabbixProxySpec) (*pskValue, error) {
	if !spec.UsesEncryption(zabbixv1.ZabbixProxyPSK) {
		return nil, nil
	}
	if spec.TLSPSKIdentity == nil || spec.TLSPSK == nil {
		return nil, zabbixsync.NewDependencyError("tlsPSKIdentity and tlsPSK are required when PSK encryption is used")
	}
	identity, err := h.secretValue(ctx, spec.TLSPSKIdentity.SecretKeyRef)
	if err != nil {
		return nil, err
	}
	key, err := h.secretValue(ctx, spec.TLSPSK.SecretKeyRef)
	if err != nil {
		return nil, err
	}
	// Hexadecimal PSKs cannot contain whitespace; trim the trailing newline of Secrets created from files.
	key = strings.TrimSpace(key)
	if identity == "" || len(identity) > maxPSKIdentityLen {
		return nil, zabbixsync.NewDependencyError("PSK identity in Secret %s/%s key %q must have 1-%d characters",
			h.operatorNamespace, spec.TLSPSKIdentity.SecretKeyRef.Name, spec.TLSPSKIdentity.SecretKeyRef.Key, maxPSKIdentityLen)
	}
	if !pskPattern.MatchString(key) {
		return nil, zabbixsync.NewDependencyError("PSK in Secret %s/%s key %q must have 32-512 hexadecimal digits",
			h.operatorNamespace, spec.TLSPSK.SecretKeyRef.Name, spec.TLSPSK.SecretKeyRef.Key)
	}
	return &pskValue{identity: identity, key: key}, nil
}

func (h *proxyHandler) secretValue(ctx context.Context, selector zabbixv1.ZabbixSecretKeySelector) (string, error) {
	return zabbixsync.ReadSecretValue(ctx, h.reader, h.operatorNamespace, selector)
}
