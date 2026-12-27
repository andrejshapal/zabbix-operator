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

package zabbixtemplate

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

var _ = Describe("ZabbixTemplate Controller", func() {
	ctx := context.Background()

	newSample := func() *zabbixv1.ZabbixTemplate {
		template, err := readSample()
		Expect(err).NotTo(HaveOccurred())
		template.Spec.ZabbixInstanceSelector = metav1.LabelSelector{
			MatchLabels: map[string]string{"test": "no-matching-instance"},
		}
		return template
	}

	cleanup := func(template *zabbixv1.ZabbixTemplate) {
		err := k8sClient.Get(ctx, client.ObjectKeyFromObject(template), template)
		if apierrors.IsNotFound(err) {
			return
		}
		Expect(err).NotTo(HaveOccurred())
		Expect(k8sClient.Delete(ctx, template)).To(Succeed())
		_, err = (&ZabbixTemplateReconciler{Client: k8sClient, Scheme: k8sClient.Scheme()}).
			Reconcile(ctx, reconcile.Request{NamespacedName: client.ObjectKeyFromObject(template)})
		Expect(err).NotTo(HaveOccurred())
	}

	It("accepts the sample, keeps uuid immutable and reports when no instances match", func() {
		template := newSample()
		Expect(k8sClient.Create(ctx, template)).To(Succeed())
		DeferCleanup(cleanup, template)

		stored := &zabbixv1.ZabbixTemplate{}
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(template), stored)).To(Succeed())
		Expect(stored.Spec).To(Equal(template.Spec), "the API server must not prune or change sample fields")

		stored.Spec.UUID = "0123456789abcdef0123456789abcdef"
		err := k8sClient.Update(ctx, stored)
		Expect(err).To(HaveOccurred())
		Expect(err.Error()).To(ContainSubstring("uuid is immutable"))

		reconciler := &ZabbixTemplateReconciler{Client: k8sClient, Scheme: k8sClient.Scheme()}
		for range 2 {
			_, err = reconciler.Reconcile(ctx, reconcile.Request{NamespacedName: client.ObjectKeyFromObject(template)})
			Expect(err).NotTo(HaveOccurred())
		}
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(template), stored)).To(Succeed())
		Expect(stored.Finalizers).To(ContainElement(templateFinalizer))
		ready := meta.FindStatusCondition(stored.Status.Conditions, conditionReady)
		Expect(ready).NotTo(BeNil())
		Expect(ready.Reason).To(Equal("NoMatchingInstances"))
	})

	DescribeTable("validates the template",
		func(mutate func(*zabbixv1.ZabbixTemplate), message string) {
			template := newSample()
			template.Name = "invalid-template"
			mutate(template)
			err := k8sClient.Create(ctx, template)
			if err == nil {
				DeferCleanup(cleanup, template)
			}
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring(message))
		},
		Entry("template groups are required", func(t *zabbixv1.ZabbixTemplate) {
			t.Spec.TemplateGroupRefs = nil
		}, "templateGroupRefs"),
		Entry("uuid format", func(t *zabbixv1.ZabbixTemplate) {
			t.Spec.UUID = "not-a-uuid"
		}, "spec.uuid"),
		Entry("item value type enum", func(t *zabbixv1.ZabbixTemplate) {
			t.Spec.Items[0].ValueType = "STRING"
		}, "value_type"),
		Entry("secret macros read their value from a Secret", func(t *zabbixv1.ZabbixTemplate) {
			macro := &t.Spec.Macros[len(t.Spec.Macros)-1]
			macro.ValueFrom, macro.Value = nil, "inline"
		}, "valueFrom"),
		Entry("host prototypes need a host group", func(t *zabbixv1.ZabbixTemplate) {
			t.Spec.DiscoveryRules[0].HostPrototypes[0].HostGroupRefs = nil
		}, "hostGroupRefs"),
	)
})
