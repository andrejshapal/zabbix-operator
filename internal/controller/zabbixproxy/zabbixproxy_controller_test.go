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
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
)

var _ = Describe("ZabbixProxy Controller", func() {
	const resourceName = "test-proxy"

	ctx := context.Background()
	key := types.NamespacedName{Name: resourceName}
	syncSpec := zabbixv1.ZabbixSyncSpec{
		ZabbixInstanceSelector: metav1.LabelSelector{MatchLabels: map[string]string{"test": "no-matching-instance"}},
	}
	pskRef := func(key string) *zabbixv1.ZabbixSecretValueSource {
		return &zabbixv1.ZabbixSecretValueSource{SecretKeyRef: zabbixv1.ZabbixSecretKeySelector{Name: "proxy-psk", Key: key}}
	}

	BeforeEach(func() {
		resource := &zabbixv1.ZabbixProxy{}
		err := k8sClient.Get(ctx, key, resource)
		if apierrors.IsNotFound(err) {
			resource = &zabbixv1.ZabbixProxy{
				ObjectMeta: metav1.ObjectMeta{Name: resourceName},
				Spec: zabbixv1.ZabbixProxySpec{
					ZabbixSyncSpec: syncSpec,
					Name:           "proxy-a",
					OperatingMode:  zabbixv1.ZabbixProxyActive,
				},
			}
			Expect(k8sClient.Create(ctx, resource)).To(Succeed())
		} else {
			Expect(err).NotTo(HaveOccurred())
		}
	})

	AfterEach(func() {
		resource := &zabbixv1.ZabbixProxy{}
		err := k8sClient.Get(ctx, key, resource)
		if apierrors.IsNotFound(err) {
			return
		}
		Expect(err).NotTo(HaveOccurred())
		Expect(k8sClient.Delete(ctx, resource)).To(Succeed())
		_, err = (&ZabbixProxyReconciler{Client: k8sClient, Scheme: k8sClient.Scheme()}).
			Reconcile(ctx, reconcile.Request{NamespacedName: key})
		Expect(err).NotTo(HaveOccurred())
	})

	It("defaults the optional proxy properties", func() {
		resource := &zabbixv1.ZabbixProxy{}
		Expect(k8sClient.Get(ctx, key, resource)).To(Succeed())
		Expect(resource.Spec.Port).To(Equal("10051"))
		Expect(resource.Spec.LocalPort).To(Equal("10051"))
		Expect(resource.Spec.TLSConnect).To(Equal(zabbixv1.ZabbixProxyNoEncryption))
		Expect(resource.Spec.TLSAccept).To(Equal([]zabbixv1.ZabbixProxyEncryption{zabbixv1.ZabbixProxyNoEncryption}))
	})

	timeouts := func(value zabbixv1.ZabbixProxyTimeout) *zabbixv1.ZabbixProxyTimeouts {
		return &zabbixv1.ZabbixProxyTimeouts{
			ZabbixAgent: value, SimpleCheck: value, SNMPAgent: value, ExternalCheck: value, DBMonitor: value,
			HTTPAgent: value, SSHAgent: value, TelnetAgent: value, Script: value, Browser: value,
		}
	}

	DescribeTable("validates the proxy properties",
		func(mutate func(*zabbixv1.ZabbixProxySpec), valid bool) {
			resource := &zabbixv1.ZabbixProxy{
				ObjectMeta: metav1.ObjectMeta{GenerateName: "validation-"},
				Spec: zabbixv1.ZabbixProxySpec{
					ZabbixSyncSpec: syncSpec,
					Name:           "Validation",
					OperatingMode:  zabbixv1.ZabbixProxyActive,
				},
			}
			mutate(&resource.Spec)
			err := k8sClient.Create(ctx, resource)
			if valid {
				Expect(err).NotTo(HaveOccurred())
				Expect(k8sClient.Delete(ctx, resource)).To(Succeed())
			} else {
				Expect(apierrors.IsInvalid(err)).To(BeTrue(), "got %v", err)
			}
		},
		Entry("active proxy", func(*zabbixv1.ZabbixProxySpec) {}, true),
		Entry("passive proxy with address", func(s *zabbixv1.ZabbixProxySpec) {
			s.OperatingMode, s.Address, s.Port = zabbixv1.ZabbixProxyPassive, testAddress, "{$PORT}"
		}, true),
		Entry("passive proxy without address", func(s *zabbixv1.ZabbixProxySpec) {
			s.OperatingMode = zabbixv1.ZabbixProxyPassive
		}, false),
		Entry("unknown operating mode", func(s *zabbixv1.ZabbixProxySpec) { s.OperatingMode = "Both" }, false),
		Entry("active proxy with address", func(s *zabbixv1.ZabbixProxySpec) { s.Address = testAddress }, false),
		Entry("active proxy with tlsConnect", func(s *zabbixv1.ZabbixProxySpec) {
			s.TLSConnect = zabbixv1.ZabbixProxyCertificate
		}, false),
		Entry("passive proxy with allowedAddresses", func(s *zabbixv1.ZabbixProxySpec) {
			s.OperatingMode, s.Address, s.AllowedAddresses = zabbixv1.ZabbixProxyPassive, "proxy", testPeerAddress
		}, false),
		Entry("proxy group with local address", func(s *zabbixv1.ZabbixProxySpec) {
			s.ProxyGroupRef = &zabbixv1.ZabbixProxyGroupReference{Name: "eu"}
			s.LocalAddress = testPeerAddress
		}, true),
		Entry("proxy group without local address", func(s *zabbixv1.ZabbixProxySpec) {
			s.ProxyGroupRef = &zabbixv1.ZabbixProxyGroupReference{Name: "eu"}
		}, false),
		Entry("local address without proxy group", func(s *zabbixv1.ZabbixProxySpec) { s.LocalAddress = testPeerAddress }, false),
		Entry("accepted PSK with Secret references", func(s *zabbixv1.ZabbixProxySpec) {
			s.TLSAccept = []zabbixv1.ZabbixProxyEncryption{zabbixv1.ZabbixProxyNoEncryption, zabbixv1.ZabbixProxyPSK}
			s.TLSPSKIdentity, s.TLSPSK = pskRef("identity"), pskRef("psk")
		}, true),
		Entry("PSK without Secret references", func(s *zabbixv1.ZabbixProxySpec) {
			s.TLSAccept = []zabbixv1.ZabbixProxyEncryption{zabbixv1.ZabbixProxyPSK}
		}, false),
		Entry("Secret references without PSK", func(s *zabbixv1.ZabbixProxySpec) {
			s.TLSPSKIdentity, s.TLSPSK = pskRef("identity"), pskRef("psk")
		}, false),
		Entry("duplicate tlsAccept", func(s *zabbixv1.ZabbixProxySpec) {
			s.TLSAccept = []zabbixv1.ZabbixProxyEncryption{zabbixv1.ZabbixProxyPSK, zabbixv1.ZabbixProxyPSK}
		}, false),
		Entry("certificate with issuer", func(s *zabbixv1.ZabbixProxySpec) {
			s.OperatingMode, s.Address, s.TLSConnect = zabbixv1.ZabbixProxyPassive, "proxy", zabbixv1.ZabbixProxyCertificate
			s.TLSIssuer, s.TLSSubject = testIssuer, testSubject
		}, true),
		Entry("issuer without certificate", func(s *zabbixv1.ZabbixProxySpec) { s.TLSIssuer = testIssuer }, false),
		Entry("custom timeouts", func(s *zabbixv1.ZabbixProxySpec) { s.CustomTimeouts = timeouts("10m") }, true),
		Entry("custom timeout macros", func(s *zabbixv1.ZabbixProxySpec) { s.CustomTimeouts = timeouts("{$TIMEOUT}") }, true),
		Entry("custom timeout too long", func(s *zabbixv1.ZabbixProxySpec) { s.CustomTimeouts = timeouts("601") }, false),
		Entry("custom timeout zero", func(s *zabbixv1.ZabbixProxySpec) { s.CustomTimeouts = timeouts("0s") }, false),
	)

	It("adds a finalizer and reports when no instances match", func() {
		controllerReconciler := &ZabbixProxyReconciler{Client: k8sClient, Scheme: k8sClient.Scheme()}

		result, err := controllerReconciler.Reconcile(ctx, reconcile.Request{NamespacedName: key})
		Expect(err).NotTo(HaveOccurred())
		Expect(result.IsZero()).To(BeTrue())

		_, err = controllerReconciler.Reconcile(ctx, reconcile.Request{NamespacedName: key})
		Expect(err).NotTo(HaveOccurred())

		resource := &zabbixv1.ZabbixProxy{}
		Expect(k8sClient.Get(ctx, key, resource)).To(Succeed())
		Expect(resource.Finalizers).To(ContainElement(proxyFinalizer))
		Expect(resource.Status.ObservedGeneration).To(Equal(resource.Generation))
		Expect(resource.Status.Conditions).NotTo(BeEmpty())
		Expect(resource.Status.Conditions[0].Reason).To(Equal("NoMatchingInstances"))
	})
})
