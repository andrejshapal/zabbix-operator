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

package zabbixhost

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
)

var _ = Describe("ZabbixHost Controller", func() {
	ctx := context.Background()

	newSample := func() *zabbixv1.ZabbixHost {
		host, err := readSample()
		Expect(err).NotTo(HaveOccurred())
		host.Spec.ZabbixInstanceSelector = metav1.LabelSelector{
			MatchLabels: map[string]string{"test": "no-matching-instance"},
		}
		return host
	}

	cleanup := func(host *zabbixv1.ZabbixHost) {
		err := k8sClient.Get(ctx, client.ObjectKeyFromObject(host), host)
		if apierrors.IsNotFound(err) {
			return
		}
		Expect(err).NotTo(HaveOccurred())
		Expect(k8sClient.Delete(ctx, host)).To(Succeed())
		_, err = (&ZabbixHostReconciler{Client: k8sClient, Scheme: k8sClient.Scheme()}).
			Reconcile(ctx, reconcile.Request{NamespacedName: client.ObjectKeyFromObject(host)})
		Expect(err).NotTo(HaveOccurred())
	}

	It("accepts the sample, defaults encryption and reports when no instances match", func() {
		host := newSample()
		Expect(k8sClient.Create(ctx, host)).To(Succeed())
		DeferCleanup(cleanup, host)

		stored := &zabbixv1.ZabbixHost{}
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(host), stored)).To(Succeed())
		Expect(stored.Spec.TLSConnect).To(Equal(zabbixv1.ZabbixProxyNoEncryption))
		Expect(stored.Spec.TLSAccept).To(Equal([]zabbixv1.ZabbixProxyEncryption{zabbixv1.ZabbixProxyNoEncryption}))
		stored.Spec.TLSConnect, stored.Spec.TLSAccept = host.Spec.TLSConnect, host.Spec.TLSAccept
		Expect(stored.Spec).To(Equal(host.Spec), "the API server must not prune or change sample fields")

		reconciler := &ZabbixHostReconciler{Client: k8sClient, Scheme: k8sClient.Scheme()}
		for range 2 {
			_, err := reconciler.Reconcile(ctx, reconcile.Request{NamespacedName: client.ObjectKeyFromObject(host)})
			Expect(err).NotTo(HaveOccurred())
		}
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(host), stored)).To(Succeed())
		Expect(stored.Finalizers).To(ContainElement(hostFinalizer))
		ready := meta.FindStatusCondition(stored.Status.Conditions, conditionReady)
		Expect(ready).NotTo(BeNil())
		Expect(ready.Reason).To(Equal("NoMatchingInstances"))
	})

	pskSource := func(key string) *zabbixv1.ZabbixSecretValueSource {
		return &zabbixv1.ZabbixSecretValueSource{SecretKeyRef: zabbixv1.ZabbixSecretKeySelector{Name: keyPSK, Key: key}}
	}

	DescribeTable("validates the host",
		func(mutate func(*zabbixv1.ZabbixHost), message string) {
			host := newSample()
			host.Name = "invalid-host"
			mutate(host)
			err := k8sClient.Create(ctx, host)
			if err == nil {
				DeferCleanup(cleanup, host)
			}
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring(message))
		},
		Entry("host groups are required", func(h *zabbixv1.ZabbixHost) {
			h.Spec.HostGroupRefs = nil
		}, "hostGroupRefs"),
		Entry("proxy group requires monitored_by PROXY_GROUP", func(h *zabbixv1.ZabbixHost) {
			h.Spec.MonitoredBy = zabbixv1.ZabbixHostMonitoredByServer
		}, "proxyGroupRef is required when monitored_by is PROXY_GROUP"),
		Entry("monitored_by PROXY requires a proxy", func(h *zabbixv1.ZabbixHost) {
			h.Spec.MonitoredBy, h.Spec.ProxyGroupRef = zabbixv1.ZabbixHostMonitoredByProxy, nil
		}, "proxyRef is required when monitored_by is PROXY"),
		Entry("IPMI password sources are exclusive", func(h *zabbixv1.ZabbixHost) {
			h.Spec.IPMIPassword, h.Spec.IPMIPasswordFrom = "x", pskSource("ipmi")
		}, "ipmi_password and ipmiPasswordFrom are mutually exclusive"),
		Entry("PSK encryption requires the PSK", func(h *zabbixv1.ZabbixHost) {
			h.Spec.TLSConnect = zabbixv1.ZabbixProxyPSK
		}, "tlsPSKIdentity and tlsPSK are required"),
		Entry("PSK is only set with PSK encryption", func(h *zabbixv1.ZabbixHost) {
			h.Spec.TLSPSKIdentity, h.Spec.TLSPSK = pskSource("identity"), pskSource(keyPSK)
		}, "tlsPSKIdentity and tlsPSK are required"),
		Entry("certificate fields require certificates", func(h *zabbixv1.ZabbixHost) {
			h.Spec.TLSIssuer = "CN=CA"
		}, "tlsIssuer and tlsSubject can only be set"),
		Entry("interface type enum", func(h *zabbixv1.ZabbixHost) {
			h.Spec.Interfaces[0].Type = "HTTP"
		}, "type"),
		Entry("interface_ref is required", func(h *zabbixv1.ZabbixHost) {
			h.Spec.Interfaces[0].InterfaceRef = ""
		}, "interface_ref"),
	)
})
