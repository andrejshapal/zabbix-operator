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

var _ = Describe("ZabbixInstance MySQL", func() {
	const (
		resourceName      = "mysql-test-resource"
		resourceNamespace = "default"
	)

	ctx := context.Background()
	instanceKey := types.NamespacedName{Name: resourceName, Namespace: resourceNamespace}

	BeforeEach(func() {
		instance := &zabbixv1.ZabbixInstance{
			ObjectMeta: metav1.ObjectMeta{
				Name:      resourceName,
				Namespace: resourceNamespace,
			},
		}
		Expect(k8sClient.Create(ctx, instance)).To(Succeed())
	})

	AfterEach(func() {
		for _, obj := range []client.Object{
			&appsv1.StatefulSet{ObjectMeta: metav1.ObjectMeta{Name: resourceName + "-mysql", Namespace: resourceNamespace}},
			&corev1.Service{ObjectMeta: metav1.ObjectMeta{Name: resourceName + "-mysql", Namespace: resourceNamespace}},
			&corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: resourceName + "-mysql-config", Namespace: resourceNamespace}},
			&corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: resourceName + "-mysql", Namespace: resourceNamespace}},
			&zabbixv1.ZabbixInstance{ObjectMeta: metav1.ObjectMeta{Name: resourceName, Namespace: resourceNamespace}},
		} {
			err := k8sClient.Delete(ctx, obj)
			Expect(err == nil || apierrors.IsNotFound(err)).To(BeTrue(), "delete %T: %v", obj, err)
		}
	})

	It("creates MySQL and connects it to the Zabbix server and webserver", func() {
		instance := &zabbixv1.ZabbixInstance{}
		Expect(k8sClient.Get(ctx, instanceKey, instance)).To(Succeed())
		instance.Spec.MySQL = &zabbixv1.ZabbixMySQL{Enabled: true}
		Expect(k8sClient.Update(ctx, instance)).To(Succeed())

		controllerReconciler := &ZabbixInstanceReconciler{
			Client: k8sClient,
			Scheme: k8sClient.Scheme(),
		}
		_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{NamespacedName: instanceKey})
		Expect(err).NotTo(HaveOccurred())

		mysqlKey := types.NamespacedName{Name: resourceName + "-mysql", Namespace: resourceNamespace}
		mysqlService := &corev1.Service{}
		Expect(k8sClient.Get(ctx, mysqlKey, mysqlService)).To(Succeed())
		Expect(mysqlService.Spec.Ports).To(ContainElement(HaveField("Port", int32(3306))))

		credentials := &corev1.Secret{}
		Expect(k8sClient.Get(ctx, mysqlKey, credentials)).To(Succeed())
		Expect(credentials.Data[mysqlPasswordKey]).To(HaveLen(64))
		Expect(credentials.Data["MYSQL_ROOT_PASSWORD"]).To(HaveLen(64))
		Expect(credentials.Data).NotTo(HaveKey("MYSQL_DATABASE"))
		Expect(credentials.Data).NotTo(HaveKey("MYSQL_USER"))

		mysqlConfig := &corev1.ConfigMap{}
		mysqlConfigKey := types.NamespacedName{Name: resourceName + "-mysql-config", Namespace: resourceNamespace}
		Expect(k8sClient.Get(ctx, mysqlConfigKey, mysqlConfig)).To(Succeed())
		Expect(mysqlConfig.Data).To(HaveKeyWithValue("MYSQL_DATABASE", "zabbix"))
		Expect(mysqlConfig.Data).To(HaveKeyWithValue("MYSQL_USER", "zabbix"))

		mysqlStatefulSet := &appsv1.StatefulSet{}
		Expect(k8sClient.Get(ctx, mysqlKey, mysqlStatefulSet)).To(Succeed())
		mysqlContainer := mysqlStatefulSet.Spec.Template.Spec.Containers[0]
		Expect(mysqlContainer.Image).To(Equal("mysql:8.4"))
		mysqlProbeCommand := []string{"mysqladmin", "ping", "-h", "127.0.0.1"}
		Expect(mysqlContainer.LivenessProbe.Exec.Command).To(Equal(mysqlProbeCommand))
		Expect(mysqlContainer.ReadinessProbe.Exec.Command).To(Equal(mysqlProbeCommand))
		Expect(mysqlContainer.StartupProbe.Exec.Command).To(Equal(mysqlProbeCommand))
		Expect(mysqlContainer.StartupProbe.PeriodSeconds).To(Equal(int32(10)))
		Expect(mysqlContainer.StartupProbe.FailureThreshold).To(Equal(int32(30)))
		Expect(mysqlContainer.EnvFrom).To(ContainElement(HaveField("ConfigMapRef.Name", mysqlConfig.Name)))
		Expect(mysqlStatefulSet.Spec.PersistentVolumeClaimRetentionPolicy.WhenDeleted).To(Equal(appsv1.DeletePersistentVolumeClaimRetentionPolicyType))
		Expect(mysqlContainer.Args).To(ContainElements(
			"--character-set-server=utf8",
			"--collation-server=utf8_bin",
			"--log-bin-trust-function-creators=1",
		))
		var mysqlPasswordEnv *corev1.EnvVar
		for i := range mysqlContainer.Env {
			if mysqlContainer.Env[i].Name == mysqlPasswordKey {
				mysqlPasswordEnv = &mysqlContainer.Env[i]
				break
			}
		}
		Expect(mysqlPasswordEnv).NotTo(BeNil())
		Expect(mysqlPasswordEnv.ValueFrom.SecretKeyRef.Name).To(Equal(credentials.Name))

		for _, deploymentType := range []string{componentServer, componentWeb} {
			deployment := &appsv1.Deployment{}
			Expect(k8sClient.Get(ctx, types.NamespacedName{
				Name:      resourceName + "-" + deploymentType,
				Namespace: resourceNamespace,
			}, deployment)).To(Succeed())
			env := deployment.Spec.Template.Spec.Containers[0].Env
			expectedSecretEnv := map[string]string{mysqlPasswordKey: mysqlPasswordKey}
			for i := range env {
				expectedKey, ok := expectedSecretEnv[env[i].Name]
				if !ok {
					continue
				}
				Expect(env[i].ValueFrom).NotTo(BeNil())
				Expect(env[i].ValueFrom.SecretKeyRef.Name).To(Equal(credentials.Name))
				Expect(env[i].ValueFrom.SecretKeyRef.Key).To(Equal(expectedKey))
				delete(expectedSecretEnv, env[i].Name)
			}
			Expect(expectedSecretEnv).To(BeEmpty())
			serviceConfig := &corev1.ConfigMap{}
			Expect(k8sClient.Get(ctx, types.NamespacedName{
				Name:      resourceName + "-" + deploymentType + "-config",
				Namespace: resourceNamespace,
			}, serviceConfig)).To(Succeed())
			Expect(serviceConfig.Data).To(HaveKeyWithValue("MYSQL_DATABASE", "zabbix"))
			Expect(serviceConfig.Data).To(HaveKeyWithValue("MYSQL_USER", "zabbix"))
			Expect(serviceConfig.Data).To(HaveKeyWithValue("DB_SERVER_HOST", resourceName+"-mysql"))
			Expect(serviceConfig.Data).To(HaveKeyWithValue("DB_SERVER_PORT", "3306"))
			Expect(deployment.Spec.Template.Spec.Containers[0].EnvFrom).To(ContainElement(HaveField("ConfigMapRef.Name", serviceConfig.Name)))
		}

		firstPassword := string(credentials.Data[mysqlPasswordKey])
		Expect(k8sClient.Get(ctx, instanceKey, instance)).To(Succeed())
		resourceVersion := instance.ResourceVersion
		_, err = controllerReconciler.Reconcile(ctx, reconcile.Request{NamespacedName: instanceKey})
		Expect(err).NotTo(HaveOccurred())
		Expect(k8sClient.Get(ctx, instanceKey, instance)).To(Succeed())
		Expect(instance.ResourceVersion).To(Equal(resourceVersion), "unchanged readiness should not write status")
		Expect(k8sClient.Get(ctx, mysqlKey, credentials)).To(Succeed())
		Expect(string(credentials.Data[mysqlPasswordKey])).To(Equal(firstPassword))

		instance.Spec.MySQL.Enabled = false
		Expect(k8sClient.Update(ctx, instance)).To(Succeed())
		_, err = controllerReconciler.Reconcile(ctx, reconcile.Request{NamespacedName: instanceKey})
		Expect(err).NotTo(HaveOccurred())
		err = k8sClient.Get(ctx, mysqlKey, mysqlService)
		Expect(apierrors.IsNotFound(err)).To(BeTrue())
		err = k8sClient.Get(ctx, mysqlKey, mysqlStatefulSet)
		Expect(apierrors.IsNotFound(err)).To(BeTrue())
		err = k8sClient.Get(ctx, mysqlConfigKey, mysqlConfig)
		Expect(apierrors.IsNotFound(err)).To(BeTrue())
		err = k8sClient.Get(ctx, mysqlKey, credentials)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(credentials.Data[mysqlPasswordKey])).To(Equal(firstPassword))
	})
})
