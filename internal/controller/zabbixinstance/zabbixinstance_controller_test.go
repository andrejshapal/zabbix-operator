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

package zabbixinstance

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/intstr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
)

var _ = Describe("ZabbixInstance Controller", func() {
	Context("When reconciling a resource", func() {
		const (
			resourceName      = "test-resource"
			resourceNamespace = "default"
		)

		ctx := context.Background()

		typeNamespacedName := types.NamespacedName{
			Name:      resourceName,
			Namespace: resourceNamespace,
		}
		zabbixinstance := &zabbixv1.ZabbixInstance{}

		BeforeEach(func() {
			By("creating the custom resource for the Kind ZabbixInstance")
			err := k8sClient.Get(ctx, typeNamespacedName, zabbixinstance)
			if err != nil && errors.IsNotFound(err) {
				resource := &zabbixv1.ZabbixInstance{
					ObjectMeta: metav1.ObjectMeta{
						Name:      resourceName,
						Namespace: resourceNamespace,
					},
					// TODO(user): Specify other spec details if needed.
				}
				Expect(k8sClient.Create(ctx, resource)).To(Succeed())
			}
		})

		AfterEach(func() {
			// TODO(user): Cleanup logic after each test, like removing the resource instance.
			resource := &zabbixv1.ZabbixInstance{}
			err := k8sClient.Get(ctx, typeNamespacedName, resource)
			Expect(err).NotTo(HaveOccurred())

			instance := &zabbixv1.ZabbixInstance{}
			Expect(k8sClient.Get(ctx, typeNamespacedName, instance)).To(Succeed())
			ready := meta.FindStatusCondition(instance.Status.Conditions, "Ready")
			Expect(ready).NotTo(BeNil())
			Expect(ready.Status).To(Equal(metav1.ConditionFalse))
			Expect(ready.Reason).To(Equal("WebDeploymentUnavailable"))
			Expect(ready.ObservedGeneration).To(Equal(instance.Generation))

			By("Cleanup the specific resource instance ZabbixInstance")
			Expect(k8sClient.Delete(ctx, resource)).To(Succeed())
		})
		It("should successfully reconcile the resource", func() {
			By("Reconciling the created resource")
			controllerReconciler := &ZabbixInstanceReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
			}

			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())

			expectedImages := map[string]string{
				componentServer: "docker.io/zabbix/zabbix-server-mysql:alpine-latest",
				componentWeb:    "docker.io/zabbix/zabbix-web-nginx-mysql:alpine-latest",
				componentAgent:  "docker.io/zabbix/zabbix-agent2:alpine-latest",
			}
			for deploymentType, expectedImage := range expectedImages {
				deployment := &appsv1.Deployment{}
				Expect(k8sClient.Get(ctx, types.NamespacedName{
					Name:      resourceName + "-" + deploymentType,
					Namespace: resourceNamespace,
				}, deployment)).To(Succeed())
				Expect(deployment.Spec.Template.Spec.Containers[0].Image).To(Equal(expectedImage))
				Expect(deployment.OwnerReferences).To(HaveLen(1))
				Expect(deployment.OwnerReferences[0].Controller).NotTo(BeNil())
				Expect(*deployment.OwnerReferences[0].Controller).To(BeTrue())
			}

			expectedPorts := map[string]struct {
				servicePort   int32
				containerPort int32
			}{
				componentServer: {servicePort: 10051, containerPort: 10051},
				componentWeb:    {servicePort: 80, containerPort: 8080},
				componentAgent:  {servicePort: 10050, containerPort: 10050},
			}
			for component, ports := range expectedPorts {
				service := &corev1.Service{}
				Expect(k8sClient.Get(ctx, types.NamespacedName{
					Name:      resourceName + "-" + component,
					Namespace: resourceNamespace,
				}, service)).To(Succeed())
				Expect(service.Spec.Type).To(Equal(corev1.ServiceTypeClusterIP))
				Expect(service.Spec.Ports).To(HaveLen(1))
				Expect(service.Spec.Ports[0].Port).To(Equal(ports.servicePort))
				Expect(service.Spec.Ports[0].TargetPort.IntValue()).To(Equal(int(ports.containerPort)))
				Expect(service.Spec.Selector).To(HaveKeyWithValue(appNameLabel, resourceName+"-"+component))

				deployment := &appsv1.Deployment{}
				Expect(k8sClient.Get(ctx, types.NamespacedName{
					Name:      resourceName + "-" + component,
					Namespace: resourceNamespace,
				}, deployment)).To(Succeed())
				container := deployment.Spec.Template.Spec.Containers[0]
				Expect(container.Ports).To(ContainElement(HaveField("ContainerPort", ports.containerPort)))
				Expect(container.LivenessProbe).NotTo(BeNil())
				Expect(container.ReadinessProbe).NotTo(BeNil())
				Expect(container.StartupProbe).NotTo(BeNil())
				Expect(container.StartupProbe.PeriodSeconds).To(Equal(int32(10)))
				Expect(container.StartupProbe.FailureThreshold).To(Equal(int32(40)))
				if component == componentWeb {
					expectedHTTPProbe := &corev1.HTTPGetAction{
						Path:   "/",
						Port:   intstr.FromInt(8080),
						Scheme: corev1.URISchemeHTTP,
					}
					Expect(container.LivenessProbe.HTTPGet).To(Equal(expectedHTTPProbe))
					Expect(container.ReadinessProbe.HTTPGet).To(Equal(expectedHTTPProbe))
					Expect(container.StartupProbe.HTTPGet).To(Equal(expectedHTTPProbe))
				} else {
					expectedProbe := &corev1.TCPSocketAction{Port: intstr.FromInt32(ports.containerPort)}
					Expect(container.LivenessProbe.TCPSocket).To(Equal(expectedProbe))
					Expect(container.ReadinessProbe.TCPSocket).To(Equal(expectedProbe))
					Expect(container.StartupProbe.TCPSocket).To(Equal(expectedProbe))
				}
			}

			for _, component := range []string{componentWeb, componentAgent} {
				deployment := &appsv1.Deployment{}
				Expect(k8sClient.Get(ctx, types.NamespacedName{
					Name:      resourceName + "-" + component,
					Namespace: resourceNamespace,
				}, deployment)).To(Succeed())
				configMap := &corev1.ConfigMap{}
				Expect(k8sClient.Get(ctx, types.NamespacedName{
					Name:      resourceName + "-" + component + "-config",
					Namespace: resourceNamespace,
				}, configMap)).To(Succeed())
				Expect(configMap.Data).To(HaveKeyWithValue("ZBX_SERVER_HOST", resourceName+"-server"))
				Expect(configMap.Data).To(HaveKeyWithValue("ZBX_SERVER_PORT", "10051"))
				Expect(deployment.Spec.Template.Spec.Containers[0].EnvFrom).To(ContainElement(HaveField("ConfigMapRef.Name", configMap.Name)))
			}

			server := &appsv1.Deployment{}
			serverKey := types.NamespacedName{Name: resourceName + "-server", Namespace: resourceNamespace}
			Expect(k8sClient.Get(ctx, serverKey, server)).To(Succeed())
			originalSelector := server.Spec.Selector.DeepCopy()
			instance := &zabbixv1.ZabbixInstance{}
			Expect(k8sClient.Get(ctx, typeNamespacedName, instance)).To(Succeed())
			if instance.Labels == nil {
				instance.Labels = make(map[string]string)
			}
			instance.Labels["custom-label"] = "custom-value"
			Expect(k8sClient.Update(ctx, instance)).To(Succeed())

			_, err = controllerReconciler.Reconcile(ctx, reconcile.Request{NamespacedName: typeNamespacedName})
			Expect(err).NotTo(HaveOccurred())
			Expect(k8sClient.Get(ctx, serverKey, server)).To(Succeed())
			Expect(server.Spec.Selector).To(Equal(originalSelector))
			Expect(server.Spec.Template.Labels).To(HaveKeyWithValue("custom-label", "custom-value"))
		})

		It("defaults the web image when webServer is configured without image", func() {
			instance := &zabbixv1.ZabbixInstance{}
			Expect(k8sClient.Get(ctx, typeNamespacedName, instance)).To(Succeed())
			instance.Spec.ZabbixWebServer = &zabbixv1.ZabbixWebServer{
				ZabbixBase: zabbixv1.ZabbixBase{
					Service: &zabbixv1.ZabbixService{Port: 8088},
				},
			}
			Expect(k8sClient.Update(ctx, instance)).To(Succeed())

			Expect(k8sClient.Get(ctx, typeNamespacedName, instance)).To(Succeed())
			Expect(instance.Spec.ZabbixWebServer.ZabbixImage).To(BeNil())

			controllerReconciler := &ZabbixInstanceReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
			}
			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{NamespacedName: typeNamespacedName})
			Expect(err).NotTo(HaveOccurred())

			deployment := &appsv1.Deployment{}
			Expect(k8sClient.Get(ctx, types.NamespacedName{
				Name:      resourceName + "-web",
				Namespace: resourceNamespace,
			}, deployment)).To(Succeed())
			Expect(deployment.Spec.Template.Spec.Containers[0].Image).To(Equal("docker.io/zabbix/zabbix-web-nginx-mysql:alpine-latest"))
		})

		It("applies web Service exposure settings", func() {
			instance := &zabbixv1.ZabbixInstance{}
			Expect(k8sClient.Get(ctx, typeNamespacedName, instance)).To(Succeed())
			instance.Spec.ZabbixWebServer.Service = &zabbixv1.ZabbixService{
				Type: corev1.ServiceTypeNodePort,
				Port: 8088,
			}
			instance.Spec.ZabbixServer.Service = &zabbixv1.ZabbixService{Port: 10052}
			Expect(k8sClient.Update(ctx, instance)).To(Succeed())

			controllerReconciler := &ZabbixInstanceReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
			}
			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{NamespacedName: typeNamespacedName})
			Expect(err).NotTo(HaveOccurred())

			service := &corev1.Service{}
			Expect(k8sClient.Get(ctx, types.NamespacedName{
				Name:      resourceName + "-web",
				Namespace: resourceNamespace,
			}, service)).To(Succeed())
			Expect(service.Spec.Type).To(Equal(corev1.ServiceTypeNodePort))
			Expect(service.Spec.Ports[0].Port).To(Equal(int32(8088)))
			Expect(service.Spec.Ports[0].NodePort).To(BeNumerically(">=", 30000))

			serverService := &corev1.Service{}
			Expect(k8sClient.Get(ctx, types.NamespacedName{
				Name:      resourceName + "-server",
				Namespace: resourceNamespace,
			}, serverService)).To(Succeed())
			Expect(serverService.Spec.Ports[0].Port).To(Equal(int32(10052)))
			Expect(serverService.Spec.Ports[0].TargetPort.IntValue()).To(Equal(10051))
			for _, component := range []string{componentWeb, componentAgent} {
				deployment := &appsv1.Deployment{}
				Expect(k8sClient.Get(ctx, types.NamespacedName{
					Name:      resourceName + "-" + component,
					Namespace: resourceNamespace,
				}, deployment)).To(Succeed())
				configMap := &corev1.ConfigMap{}
				Expect(k8sClient.Get(ctx, types.NamespacedName{
					Name:      resourceName + "-" + component + "-config",
					Namespace: resourceNamespace,
				}, configMap)).To(Succeed())
				Expect(configMap.Data).To(HaveKeyWithValue("ZBX_SERVER_PORT", "10052"))
			}
		})

		It("keeps server defaults and foreign changes and is a no-op without spec changes", func() {
			instance := &zabbixv1.ZabbixInstance{}
			Expect(k8sClient.Get(ctx, typeNamespacedName, instance)).To(Succeed())
			instance.Spec.ZabbixWebServer = &zabbixv1.ZabbixWebServer{ZabbixBase: zabbixv1.ZabbixBase{
				Service: &zabbixv1.ZabbixService{
					Type:        corev1.ServiceTypeNodePort,
					Annotations: map[string]string{"operator-managed": "yes"},
				},
			}}
			Expect(k8sClient.Update(ctx, instance)).To(Succeed())

			controllerReconciler := &ZabbixInstanceReconciler{Client: k8sClient, Scheme: k8sClient.Scheme()}
			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{NamespacedName: typeNamespacedName})
			Expect(err).NotTo(HaveOccurred())

			serviceKey := types.NamespacedName{Name: resourceName + "-web", Namespace: resourceNamespace}
			service := &corev1.Service{}
			Expect(k8sClient.Get(ctx, serviceKey, service)).To(Succeed())
			allocatedNodePort := service.Spec.Ports[0].NodePort
			Expect(allocatedNodePort).To(BeNumerically(">=", 30000))

			By("another tool annotating the Service")
			patch := []byte(`{"metadata":{"annotations":{"other-tool":"keep"}}}`)
			Expect(k8sClient.Patch(ctx, service, client.RawPatch(types.MergePatchType, patch))).To(Succeed())

			deploymentKey := types.NamespacedName{Name: resourceName + "-server", Namespace: resourceNamespace}
			deployment := &appsv1.Deployment{}
			Expect(k8sClient.Get(ctx, deploymentKey, deployment)).To(Succeed())
			deploymentVersion := deployment.ResourceVersion
			Expect(deployment.Spec.RevisionHistoryLimit).NotTo(BeNil())

			_, err = controllerReconciler.Reconcile(ctx, reconcile.Request{NamespacedName: typeNamespacedName})
			Expect(err).NotTo(HaveOccurred())

			Expect(k8sClient.Get(ctx, deploymentKey, deployment)).To(Succeed())
			Expect(deployment.ResourceVersion).To(Equal(deploymentVersion), "reconcile without changes must not write")
			Expect(k8sClient.Get(ctx, serviceKey, service)).To(Succeed())
			Expect(service.Annotations).To(HaveKeyWithValue("other-tool", "keep"))
			Expect(service.Annotations).To(HaveKeyWithValue("operator-managed", "yes"))
			Expect(service.Spec.Ports[0].NodePort).To(Equal(allocatedNodePort))

			By("removing the annotation from the spec")
			Expect(k8sClient.Get(ctx, typeNamespacedName, instance)).To(Succeed())
			instance.Spec.ZabbixWebServer.Service.Annotations = nil
			Expect(k8sClient.Update(ctx, instance)).To(Succeed())
			_, err = controllerReconciler.Reconcile(ctx, reconcile.Request{NamespacedName: typeNamespacedName})
			Expect(err).NotTo(HaveOccurred())

			Expect(k8sClient.Get(ctx, serviceKey, service)).To(Succeed())
			Expect(service.Annotations).NotTo(HaveKey("operator-managed"))
			Expect(service.Annotations).To(HaveKeyWithValue("other-tool", "keep"))
		})
	})
})
