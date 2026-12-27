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

package zabbixtemplategroup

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

var _ = Describe("ZabbixTemplateGroup Controller", func() {
	const (
		resourceName = "test-template-group"
	)

	ctx := context.Background()
	key := types.NamespacedName{Name: resourceName}

	BeforeEach(func() {
		resource := &zabbixv1.ZabbixTemplateGroup{}
		err := k8sClient.Get(ctx, key, resource)
		if apierrors.IsNotFound(err) {
			resource = &zabbixv1.ZabbixTemplateGroup{
				ObjectMeta: metav1.ObjectMeta{Name: resourceName},
				Spec: zabbixv1.ZabbixGroupSpec{
					Name: "Linux templates",
					UUID: "00000000000000000000000000000002",
					ZabbixSyncSpec: zabbixv1.ZabbixSyncSpec{
						ZabbixInstanceSelector: metav1.LabelSelector{
							MatchLabels: map[string]string{"test": "no-matching-instance"},
						},
					},
				},
			}
			Expect(k8sClient.Create(ctx, resource)).To(Succeed())
		} else {
			Expect(err).NotTo(HaveOccurred())
		}
	})

	AfterEach(func() {
		resource := &zabbixv1.ZabbixTemplateGroup{}
		err := k8sClient.Get(ctx, key, resource)
		if apierrors.IsNotFound(err) {
			return
		}
		Expect(err).NotTo(HaveOccurred())
		Expect(k8sClient.Delete(ctx, resource)).To(Succeed())
		_, err = (&ZabbixTemplateGroupReconciler{Client: k8sClient, Scheme: k8sClient.Scheme()}).
			Reconcile(ctx, reconcile.Request{NamespacedName: key})
		Expect(err).NotTo(HaveOccurred())
	})

	It("adds a finalizer and reports when no instances match", func() {
		controllerReconciler := &ZabbixTemplateGroupReconciler{Client: k8sClient, Scheme: k8sClient.Scheme()}

		result, err := controllerReconciler.Reconcile(ctx, reconcile.Request{NamespacedName: key})
		Expect(err).NotTo(HaveOccurred())
		Expect(result.IsZero()).To(BeTrue())

		_, err = controllerReconciler.Reconcile(ctx, reconcile.Request{NamespacedName: key})
		Expect(err).NotTo(HaveOccurred())

		resource := &zabbixv1.ZabbixTemplateGroup{}
		Expect(k8sClient.Get(ctx, key, resource)).To(Succeed())
		Expect(resource.Finalizers).To(ContainElement(templateGroupFinalizer))
		Expect(resource.Status.ObservedGeneration).To(Equal(resource.Generation))
		Expect(resource.Status.Conditions).NotTo(BeEmpty())
		Expect(resource.Status.Conditions[0].Reason).To(Equal("NoMatchingInstances"))
	})
})
