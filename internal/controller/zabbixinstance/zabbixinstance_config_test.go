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
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
)

const testCredentialsName = "operator-credentials"

var _ = Describe("ZabbixInstance configuration", func() {
	const (
		resourceName      = "config-test-resource"
		resourceNamespace = "default"
		operatorConfig    = "operator-config-test"
	)

	ctx := context.Background()
	instanceKey := types.NamespacedName{Name: resourceName, Namespace: resourceNamespace}
	operatorConfigKey := types.NamespacedName{Name: operatorConfig, Namespace: resourceNamespace}

	BeforeEach(func() {
		secret := &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: testCredentialsName, Namespace: resourceNamespace},
			Data:       map[string][]byte{"password": []byte("first-value")},
		}
		Expect(k8sClient.Create(ctx, secret)).To(Succeed())

		configMap := &corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{Name: operatorConfig, Namespace: resourceNamespace},
			Data: map[string]string{
				operatorConfigDataKey: `global:
  imageRegistry: registry.example.com
  imageRepository: zabbix-operator
  zabbixImageTag: "7.0"
  commonLabels:
    operator-default: "true"
images:
  server:
    name: operator-server
    tag: "7.2"
  webServer:
    name: operator-web
  agent:
    pullPolicy: Always
server:
  - name: ZBX_LOG_LEVEL
    value: "2"
  - name: ZBX_DB_PASSWORD
    valueFrom:
      secretKeyRef:
        name: operator-credentials
        key: password
`,
			},
		}
		Expect(k8sClient.Create(ctx, configMap)).To(Succeed())

		instance := &zabbixv1.ZabbixInstance{
			ObjectMeta: metav1.ObjectMeta{Name: resourceName, Namespace: resourceNamespace},
			Spec: zabbixv1.ZabbixInstanceSpec{
				ZabbixGlobal: &zabbixv1.ZabbixGlobal{
					ImageRepository: "instance-repository",
					ZabbixImageTag:  "7.1",
					CommonLabels:    map[string]string{"operator-default": "overridden", "instance-label": "true"},
				},
				ZabbixServer: &zabbixv1.ZabbixServer{
					ZabbixBase: zabbixv1.ZabbixBase{
						Config:   []corev1.EnvVar{{Name: "ZBX_LOG_LEVEL", Value: "4"}},
						ExtraEnv: []corev1.EnvVar{{Name: "ZBX_LOG_LEVEL", Value: "1"}},
					},
				},
				ZabbixWebServer: &zabbixv1.ZabbixWebServer{
					ZabbixImage: &zabbixv1.ZabbixImage{
						Registry: "instance.registry.example.com",
						Name:     "instance-web",
					},
				},
			},
		}
		Expect(k8sClient.Create(ctx, instance)).To(Succeed())
	})

	AfterEach(func() {
		for _, obj := range []client.Object{
			&appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{Name: resourceName + "-server", Namespace: resourceNamespace}},
			&corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: resourceName + "-server-config", Namespace: resourceNamespace}},
			&corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: operatorConfig, Namespace: resourceNamespace}},
			&corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: testCredentialsName, Namespace: resourceNamespace}},
			&zabbixv1.ZabbixInstance{ObjectMeta: metav1.ObjectMeta{Name: resourceName, Namespace: resourceNamespace}},
		} {
			err := k8sClient.Delete(ctx, obj)
			Expect(err == nil || apierrors.IsNotFound(err)).To(BeTrue(), "delete %T: %v", obj, err)
		}
	})

	It("applies operator defaults, instance overrides, secret references, and rolls pods on config changes", func() {
		controllerReconciler := &ZabbixInstanceReconciler{
			Client:                     k8sClient,
			Scheme:                     k8sClient.Scheme(),
			OperatorConfigMapName:      operatorConfig,
			OperatorConfigMapNamespace: resourceNamespace,
		}
		_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{NamespacedName: instanceKey})
		Expect(err).NotTo(HaveOccurred())

		instanceConfig := &corev1.ConfigMap{}
		instanceConfigKey := types.NamespacedName{Name: resourceName + "-server-config", Namespace: resourceNamespace}
		Expect(k8sClient.Get(ctx, instanceConfigKey, instanceConfig)).To(Succeed())
		Expect(instanceConfig.Data).To(HaveKeyWithValue("ZBX_LOG_LEVEL", "4"))

		deployment := &appsv1.Deployment{}
		deploymentKey := types.NamespacedName{Name: resourceName + "-server", Namespace: resourceNamespace}
		Expect(k8sClient.Get(ctx, deploymentKey, deployment)).To(Succeed())
		container := deployment.Spec.Template.Spec.Containers[0]
		Expect(container.Image).To(Equal("registry.example.com/instance-repository/operator-server:7.2"))
		Expect(deployment.Labels).To(HaveKeyWithValue("operator-default", "overridden"))
		Expect(deployment.Labels).To(HaveKeyWithValue("instance-label", "true"))
		Expect(container.EnvFrom).To(ContainElement(HaveField("ConfigMapRef.Name", instanceConfig.Name)))
		Expect(container.Env).NotTo(ContainElement(HaveField("Name", "ZBX_LOG_LEVEL")))
		var passwordEnv *corev1.EnvVar
		for i := range container.Env {
			if container.Env[i].Name == "ZBX_DB_PASSWORD" {
				passwordEnv = &container.Env[i]
				break
			}
		}
		Expect(passwordEnv).NotTo(BeNil())
		Expect(passwordEnv.ValueFrom.SecretKeyRef.Name).To(Equal(testCredentialsName))
		Expect(passwordEnv.ValueFrom.SecretKeyRef.Key).To(Equal("password"))
		firstHash := deployment.Spec.Template.Annotations[configHashAnnotation]
		Expect(firstHash).NotTo(BeEmpty())

		webDeployment := &appsv1.Deployment{}
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: resourceName + "-web", Namespace: resourceNamespace}, webDeployment)).To(Succeed())
		Expect(webDeployment.Spec.Template.Spec.Containers[0].Image).To(Equal("instance.registry.example.com/instance-repository/instance-web:7.1"))

		agentDeployment := &appsv1.Deployment{}
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: resourceName + "-agent", Namespace: resourceNamespace}, agentDeployment)).To(Succeed())
		Expect(agentDeployment.Spec.Template.Spec.Containers[0].ImagePullPolicy).To(Equal(corev1.PullAlways))

		operatorConfigMap := &corev1.ConfigMap{}
		Expect(k8sClient.Get(ctx, operatorConfigKey, operatorConfigMap)).To(Succeed())
		operatorConfigMap.Data[operatorConfigDataKey] += `  - name: ZBX_TIMEOUT
    value: "30"
`
		Expect(k8sClient.Update(ctx, operatorConfigMap)).To(Succeed())

		_, err = controllerReconciler.Reconcile(ctx, reconcile.Request{NamespacedName: instanceKey})
		Expect(err).NotTo(HaveOccurred())
		Expect(k8sClient.Get(ctx, instanceConfigKey, instanceConfig)).To(Succeed())
		Expect(instanceConfig.Data).To(HaveKeyWithValue("ZBX_LOG_LEVEL", "4"))
		Expect(instanceConfig.Data).To(HaveKeyWithValue("ZBX_TIMEOUT", "30"))
		Expect(k8sClient.Get(ctx, deploymentKey, deployment)).To(Succeed())
		secondHash := deployment.Spec.Template.Annotations[configHashAnnotation]
		Expect(secondHash).NotTo(Equal(firstHash))

		secret := &corev1.Secret{}
		secretKey := types.NamespacedName{Name: testCredentialsName, Namespace: resourceNamespace}
		Expect(k8sClient.Get(ctx, secretKey, secret)).To(Succeed())
		secret.Data["password"] = []byte("second-value")
		Expect(k8sClient.Update(ctx, secret)).To(Succeed())
		Expect(controllerReconciler.mapSecretToInstances(ctx, secret)).To(ContainElement(HaveField("NamespacedName", instanceKey)))
		_, err = controllerReconciler.Reconcile(ctx, reconcile.Request{NamespacedName: instanceKey})
		Expect(err).NotTo(HaveOccurred())
		Expect(k8sClient.Get(ctx, deploymentKey, deployment)).To(Succeed())
		Expect(deployment.Spec.Template.Annotations[configHashAnnotation]).NotTo(Equal(secondHash))
	})
})
