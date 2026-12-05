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
	"crypto/rand"
	"encoding/hex"
	"fmt"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
)

func (r *ZabbixInstanceReconciler) reconcileMySQL(ctx context.Context, z *zabbixv1.ZabbixInstance) error {
	name := z.Name + "-mysql"
	labels := r.resourceLabels(z, "mysql")

	secret := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: z.Namespace}}
	_, err := controllerutil.CreateOrUpdate(ctx, r.Client, secret, func() error {
		if secret.Data == nil {
			secret.Data = make(map[string][]byte)
		}
		for _, key := range []string{"MYSQL_PASSWORD", "MYSQL_ROOT_PASSWORD"} {
			if len(secret.Data[key]) == 0 {
				password, err := generatePassword()
				if err != nil {
					return err
				}
				secret.Data[key] = password
			}
		}
		secret.Type = corev1.SecretTypeOpaque
		secret.Labels = labels
		return controllerutil.SetControllerReference(z, secret, r.Scheme)
	})
	if err != nil {
		return fmt.Errorf("reconcile MySQL credentials Secret: %w", err)
	}

	configMap := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: name + "-config", Namespace: z.Namespace}}
	_, err = controllerutil.CreateOrUpdate(ctx, r.Client, configMap, func() error {
		configMap.Data = envValues(mysqlDatabaseConfig())
		configMap.Labels = labels
		return controllerutil.SetControllerReference(z, configMap, r.Scheme)
	})
	if err != nil {
		return fmt.Errorf("reconcile MySQL configuration ConfigMap: %w", err)
	}

	service := &corev1.Service{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: z.Namespace}}
	_, err = controllerutil.CreateOrUpdate(ctx, r.Client, service, func() error {
		service.Labels = labels
		service.Spec.Type = corev1.ServiceTypeClusterIP
		service.Spec.Selector = map[string]string{"app.kubernetes.io/name": name}
		service.Spec.Ports = []corev1.ServicePort{{Name: "mysql", Port: 3306, TargetPort: intstr.FromInt(3306)}}
		return controllerutil.SetControllerReference(z, service, r.Scheme)
	})
	if err != nil {
		return fmt.Errorf("reconcile MySQL Service: %w", err)
	}

	mysql := z.Spec.MySQL
	image := mysql.Image
	if image == "" {
		image = "mysql:8.4"
	}
	storageSizeGi := mysql.StorageSizeGi
	if storageSizeGi <= 0 {
		storageSizeGi = 1
	}
	replicas := int32(1)
	desired := &appsv1.StatefulSet{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: z.Namespace},
		Spec: appsv1.StatefulSetSpec{
			Replicas:    &replicas,
			ServiceName: name,
			Selector:    &metav1.LabelSelector{MatchLabels: map[string]string{"app.kubernetes.io/name": name}},
			PersistentVolumeClaimRetentionPolicy: &appsv1.StatefulSetPersistentVolumeClaimRetentionPolicy{
				WhenDeleted: appsv1.DeletePersistentVolumeClaimRetentionPolicyType,
				WhenScaled:  appsv1.RetainPersistentVolumeClaimRetentionPolicyType,
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{Labels: labels},
				Spec: corev1.PodSpec{Containers: []corev1.Container{{
					Name:            "mysql",
					Image:           image,
					ImagePullPolicy: corev1.PullIfNotPresent,
					Ports:           []corev1.ContainerPort{{Name: "mysql", ContainerPort: 3306}},
					LivenessProbe:   mysqlProbe(),
					ReadinessProbe:  mysqlProbe(),
					StartupProbe:    mysqlStartupProbe(),
					EnvFrom: []corev1.EnvFromSource{{
						ConfigMapRef: &corev1.ConfigMapEnvSource{
							LocalObjectReference: corev1.LocalObjectReference{Name: name + "-config"},
						},
					}},
					Args: []string{
						"--character-set-server=utf8",
						"--collation-server=utf8_bin",
						"--log-bin-trust-function-creators=1",
					},
					Env:          mysqlContainerEnv(name),
					VolumeMounts: []corev1.VolumeMount{{Name: "mysql-data", MountPath: "/var/lib/mysql"}},
				}}},
			},
			VolumeClaimTemplates: []corev1.PersistentVolumeClaim{{
				ObjectMeta: metav1.ObjectMeta{Name: "mysql-data"},
				Spec: corev1.PersistentVolumeClaimSpec{
					AccessModes:      []corev1.PersistentVolumeAccessMode{corev1.ReadWriteOnce},
					StorageClassName: mysql.StorageClassName,
					Resources: corev1.VolumeResourceRequirements{
						Requests: corev1.ResourceList{corev1.ResourceStorage: resource.MustParse(fmt.Sprintf("%dGi", storageSizeGi))},
					},
				},
			}},
		},
	}
	statefulSet := &appsv1.StatefulSet{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: z.Namespace}}
	_, err = controllerutil.CreateOrUpdate(ctx, r.Client, statefulSet, func() error {
		statefulSet.Labels = labels
		statefulSet.Spec = desired.Spec
		return controllerutil.SetControllerReference(z, statefulSet, r.Scheme)
	})
	if err != nil {
		return fmt.Errorf("reconcile MySQL StatefulSet: %w", err)
	}
	return nil
}

func (r *ZabbixInstanceReconciler) deleteMySQLResources(ctx context.Context, z *zabbixv1.ZabbixInstance) error {
	for _, obj := range []client.Object{
		&appsv1.StatefulSet{ObjectMeta: metav1.ObjectMeta{Name: z.Name + "-mysql", Namespace: z.Namespace}},
		&corev1.Service{ObjectMeta: metav1.ObjectMeta{Name: z.Name + "-mysql", Namespace: z.Namespace}},
		&corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: z.Name + "-mysql-config", Namespace: z.Namespace}},
	} {
		key := client.ObjectKeyFromObject(obj)
		if err := r.Get(ctx, key, obj); err != nil {
			if apierrors.IsNotFound(err) {
				continue
			}
			return fmt.Errorf("get MySQL resource %s: %w", key, err)
		}
		owner := metav1.GetControllerOf(obj)
		if owner == nil || owner.UID != z.UID || owner.Name != z.Name {
			continue
		}
		if err := r.Delete(ctx, obj); err != nil && !apierrors.IsNotFound(err) {
			return fmt.Errorf("delete MySQL resource %s: %w", key, err)
		}
	}
	return nil
}

func mysqlConnectionConfig(z *zabbixv1.ZabbixInstance, component string) []corev1.EnvVar {
	if z.Spec.MySQL == nil || !z.Spec.MySQL.Enabled || (component != "server" && component != "web") {
		return nil
	}
	name := z.Name + "-mysql"
	return mergeEnv(mysqlDatabaseConfig(), []corev1.EnvVar{
		{Name: "DB_SERVER_HOST", Value: name},
		{Name: "DB_SERVER_PORT", Value: "3306"},
		secretEnvVar("MYSQL_PASSWORD", name, "MYSQL_PASSWORD"),
	})
}

func mysqlDatabaseConfig() []corev1.EnvVar {
	return []corev1.EnvVar{
		{Name: "MYSQL_DATABASE", Value: "zabbix"},
		{Name: "MYSQL_USER", Value: "zabbix"},
	}
}

func mysqlContainerEnv(secretName string) []corev1.EnvVar {
	return []corev1.EnvVar{
		secretEnvVar("MYSQL_PASSWORD", secretName, "MYSQL_PASSWORD"),
		secretEnvVar("MYSQL_ROOT_PASSWORD", secretName, "MYSQL_ROOT_PASSWORD"),
	}
}

func secretEnvVar(name, secretName, key string) corev1.EnvVar {
	return corev1.EnvVar{
		Name: name,
		ValueFrom: &corev1.EnvVarSource{
			SecretKeyRef: &corev1.SecretKeySelector{
				LocalObjectReference: corev1.LocalObjectReference{Name: secretName},
				Key:                  key,
			},
		},
	}
}

func generatePassword() ([]byte, error) {
	value := make([]byte, 32)
	if _, err := rand.Read(value); err != nil {
		return nil, fmt.Errorf("generate MySQL credential: %w", err)
	}
	encoded := make([]byte, hex.EncodedLen(len(value)))
	hex.Encode(encoded, value)
	return encoded, nil
}

func mysqlProbe() *corev1.Probe {
	return &corev1.Probe{
		ProbeHandler: corev1.ProbeHandler{
			Exec: &corev1.ExecAction{
				Command: []string{"mysqladmin", "ping", "-h", "127.0.0.1"},
			},
		},
	}
}

func mysqlStartupProbe() *corev1.Probe {
	probe := mysqlProbe()
	probe.PeriodSeconds = 10
	probe.FailureThreshold = 30
	return probe
}
