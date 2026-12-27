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

package zabbixglobalmacro

import (
	"context"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
)

var _ = Describe("ZabbixGlobalMacro Controller", func() {
	const resourceName = "test-global-macro"

	ctx := context.Background()
	key := types.NamespacedName{Name: resourceName}
	syncSpec := zabbixv1.ZabbixSyncSpec{
		ZabbixInstanceSelector: metav1.LabelSelector{MatchLabels: map[string]string{"test": "no-matching-instance"}},
	}
	valueFrom := &zabbixv1.ZabbixSecretValueSource{
		SecretKeyRef: zabbixv1.ZabbixSecretKeySelector{Name: "macros", Key: "community"},
	}

	BeforeEach(func() {
		resource := &zabbixv1.ZabbixGlobalMacro{}
		err := k8sClient.Get(ctx, key, resource)
		if apierrors.IsNotFound(err) {
			resource = &zabbixv1.ZabbixGlobalMacro{
				ObjectMeta: metav1.ObjectMeta{Name: resourceName},
				Spec: zabbixv1.ZabbixGlobalMacroSpec{
					ZabbixSyncSpec: syncSpec,
					ZabbixMacro:    zabbixv1.ZabbixMacro{Macro: "{$SNMP_COMMUNITY}", Value: testValue},
				},
			}
			Expect(k8sClient.Create(ctx, resource)).To(Succeed())
		} else {
			Expect(err).NotTo(HaveOccurred())
		}
	})

	AfterEach(func() {
		resource := &zabbixv1.ZabbixGlobalMacro{}
		err := k8sClient.Get(ctx, key, resource)
		if apierrors.IsNotFound(err) {
			return
		}
		Expect(err).NotTo(HaveOccurred())
		Expect(k8sClient.Delete(ctx, resource)).To(Succeed())
		_, err = (&ZabbixGlobalMacroReconciler{Client: k8sClient, Scheme: k8sClient.Scheme()}).
			Reconcile(ctx, reconcile.Request{NamespacedName: key})
		Expect(err).NotTo(HaveOccurred())
	})

	It("defaults the macro type to Text", func() {
		resource := &zabbixv1.ZabbixGlobalMacro{}
		Expect(k8sClient.Get(ctx, key, resource)).To(Succeed())
		Expect(resource.Spec.Type).To(Equal(zabbixv1.ZabbixMacroText))
	})

	DescribeTable("validates the macro properties",
		func(mutate func(*zabbixv1.ZabbixMacro), valid bool) {
			resource := &zabbixv1.ZabbixGlobalMacro{
				ObjectMeta: metav1.ObjectMeta{GenerateName: "validation-"},
				Spec: zabbixv1.ZabbixGlobalMacroSpec{
					ZabbixSyncSpec: syncSpec,
					ZabbixMacro:    zabbixv1.ZabbixMacro{Macro: "{$MACRO}"},
				},
			}
			mutate(&resource.Spec.ZabbixMacro)
			err := k8sClient.Create(ctx, resource)
			if valid {
				Expect(err).NotTo(HaveOccurred())
				Expect(k8sClient.Delete(ctx, resource)).To(Succeed())
			} else {
				Expect(apierrors.IsInvalid(err)).To(BeTrue(), "got %v", err)
			}
		},
		Entry("text macro without value", func(*zabbixv1.ZabbixMacro) {}, true),
		Entry("macro with context", func(m *zabbixv1.ZabbixMacro) { m.Macro = `{$LOW_SPACE_LIMIT:"/tmp"}` }, true),
		Entry("macro with regex context", func(m *zabbixv1.ZabbixMacro) { m.Macro = `{$LOW_SPACE_LIMIT:regex:"^/var"}` }, true),
		Entry("lowercase macro", func(m *zabbixv1.ZabbixMacro) { m.Macro = "{$macro}" }, false),
		Entry("macro without braces", func(m *zabbixv1.ZabbixMacro) { m.Macro = "$MACRO" }, false),
		Entry("value from Secret", func(m *zabbixv1.ZabbixMacro) { m.ValueFrom = valueFrom }, true),
		Entry("value and valueFrom", func(m *zabbixv1.ZabbixMacro) { m.Value, m.ValueFrom = testValue, valueFrom }, false),
		Entry("secret macro from Secret", func(m *zabbixv1.ZabbixMacro) {
			m.Type, m.ValueFrom = zabbixv1.ZabbixMacroSecret, valueFrom
		}, true),
		Entry("secret macro with inline value", func(m *zabbixv1.ZabbixMacro) {
			m.Type, m.Value = zabbixv1.ZabbixMacroSecret, testValue
		}, false),
		Entry("vault macro with path", func(m *zabbixv1.ZabbixMacro) {
			m.Type, m.Value = zabbixv1.ZabbixMacroVault, "secret/zabbix:password"
		}, true),
		Entry("vault macro without value", func(m *zabbixv1.ZabbixMacro) { m.Type = zabbixv1.ZabbixMacroVault }, false),
		Entry("unknown type", func(m *zabbixv1.ZabbixMacro) { m.Type = "Plain" }, false),
		Entry("value too long", func(m *zabbixv1.ZabbixMacro) { m.Value = strings.Repeat("a", 2049) }, false),
	)

	It("adds a finalizer and reports when no instances match", func() {
		controllerReconciler := &ZabbixGlobalMacroReconciler{Client: k8sClient, Scheme: k8sClient.Scheme()}

		result, err := controllerReconciler.Reconcile(ctx, reconcile.Request{NamespacedName: key})
		Expect(err).NotTo(HaveOccurred())
		Expect(result.IsZero()).To(BeTrue())

		_, err = controllerReconciler.Reconcile(ctx, reconcile.Request{NamespacedName: key})
		Expect(err).NotTo(HaveOccurred())

		resource := &zabbixv1.ZabbixGlobalMacro{}
		Expect(k8sClient.Get(ctx, key, resource)).To(Succeed())
		Expect(resource.Finalizers).To(ContainElement(globalMacroFinalizer))
		Expect(resource.Status.ObservedGeneration).To(Equal(resource.Generation))
		Expect(resource.Status.Conditions).NotTo(BeEmpty())
		Expect(resource.Status.Conditions[0].Reason).To(Equal("NoMatchingInstances"))
	})
})
