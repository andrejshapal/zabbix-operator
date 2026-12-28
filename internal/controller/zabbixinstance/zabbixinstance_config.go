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
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
	"sigs.k8s.io/yaml"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
)

const (
	operatorConfigDataKey = "config.yaml"
	configHashAnnotation  = "zabbix.swisscom.com/config-hash"
)

type operatorZabbixConfig struct {
	Global    *zabbixv1.ZabbixGlobal `json:"global,omitempty" yaml:"global,omitempty"`
	Images    operatorImages         `json:"images,omitempty" yaml:"images,omitempty"`
	Server    []corev1.EnvVar        `json:"server,omitempty" yaml:"server,omitempty"`
	WebServer []corev1.EnvVar        `json:"webServer,omitempty" yaml:"webServer,omitempty"`
	Agent     []corev1.EnvVar        `json:"agent,omitempty" yaml:"agent,omitempty"`
}

type operatorImages struct {
	Server    *zabbixv1.ZabbixImage `json:"server,omitempty" yaml:"server,omitempty"`
	WebServer *zabbixv1.ZabbixImage `json:"webServer,omitempty" yaml:"webServer,omitempty"`
	Agent     *zabbixv1.ZabbixImage `json:"agent,omitempty" yaml:"agent,omitempty"`
}

type serviceConfig struct {
	ConfigMapName string
	ConfigHash    string
	SecretEnv     []corev1.EnvVar
}

func envValues(values []corev1.EnvVar) map[string]string {
	data := make(map[string]string, len(values))
	for _, value := range values {
		if value.ValueFrom == nil {
			data[value.Name] = value.Value
		}
	}
	return data
}

func (r *ZabbixInstanceReconciler) loadOperatorConfig(ctx context.Context) (*operatorZabbixConfig, error) {
	config := &operatorZabbixConfig{}
	if r.OperatorConfigMapName == "" {
		return config, nil
	}

	var configMap corev1.ConfigMap
	key := client.ObjectKey{Name: r.OperatorConfigMapName, Namespace: r.OperatorConfigMapNamespace}
	if err := r.Get(ctx, key, &configMap); err != nil {
		return nil, fmt.Errorf("get operator configuration ConfigMap %s: %w", key, err)
	}

	data := configMap.Data[operatorConfigDataKey]
	if data == "" {
		return config, nil
	}
	if err := yaml.UnmarshalStrict([]byte(data), config); err != nil {
		return nil, fmt.Errorf("parse operator configuration ConfigMap %s key %q: %w", key, operatorConfigDataKey, err)
	}
	return config, nil
}

func applyOperatorDefaults(z *zabbixv1.ZabbixInstance, config *operatorZabbixConfig) {
	instanceGlobal := z.Spec.ZabbixGlobal
	operatorGlobal := config.Global
	global := &zabbixv1.ZabbixGlobal{
		ImageRegistry:   "docker.io",
		ImageRepository: "zabbix",
		ZabbixImageTag:  "alpine-latest",
	}
	if operatorGlobal != nil {
		if operatorGlobal.ImageRegistry != "" {
			global.ImageRegistry = operatorGlobal.ImageRegistry
		}
		if operatorGlobal.ImageRepository != "" {
			global.ImageRepository = operatorGlobal.ImageRepository
		}
		if operatorGlobal.ZabbixImageTag != "" {
			global.ZabbixImageTag = operatorGlobal.ZabbixImageTag
		}
		if len(operatorGlobal.CommonLabels) > 0 {
			global.CommonLabels = maps.Clone(operatorGlobal.CommonLabels)
		}
	}
	if instanceGlobal != nil {
		if instanceGlobal.ImageRegistry != "" {
			global.ImageRegistry = instanceGlobal.ImageRegistry
		}
		if instanceGlobal.ImageRepository != "" {
			global.ImageRepository = instanceGlobal.ImageRepository
		}
		if instanceGlobal.ZabbixImageTag != "" {
			global.ZabbixImageTag = instanceGlobal.ZabbixImageTag
		}
		if len(instanceGlobal.CommonLabels) > 0 {
			if global.CommonLabels == nil {
				global.CommonLabels = make(map[string]string)
			}
			maps.Copy(global.CommonLabels, instanceGlobal.CommonLabels)
		}
	}
	z.Spec.ZabbixGlobal = global

	if z.Spec.ZabbixServer == nil {
		z.Spec.ZabbixServer = &zabbixv1.ZabbixServer{}
	}
	if z.Spec.ZabbixWebServer == nil {
		z.Spec.ZabbixWebServer = &zabbixv1.ZabbixWebServer{}
	}
	if z.Spec.ZabbixAgent == nil {
		z.Spec.ZabbixAgent = &zabbixv1.ZabbixAgent{}
	}
	for _, service := range []*zabbixv1.ZabbixBase{
		&z.Spec.ZabbixServer.ZabbixBase,
		&z.Spec.ZabbixWebServer.ZabbixBase,
		&z.Spec.ZabbixAgent.ZabbixBase,
	} {
		if service.Resources == nil {
			service.Resources = &corev1.ResourceRequirements{}
		}
	}
	z.Spec.ZabbixServer.ZabbixImage = mergeImageDefaults(z.Spec.ZabbixServer.ZabbixImage, config.Images.Server, "zabbix-server-mysql")
	z.Spec.ZabbixWebServer.ZabbixImage = mergeImageDefaults(z.Spec.ZabbixWebServer.ZabbixImage, config.Images.WebServer, "zabbix-web-nginx-mysql")
	z.Spec.ZabbixAgent.ZabbixImage = mergeImageDefaults(z.Spec.ZabbixAgent.ZabbixImage, config.Images.Agent, "zabbix-agent2")
}

func mergeImageDefaults(instance, operator *zabbixv1.ZabbixImage, defaultName string) *zabbixv1.ZabbixImage {
	image := &zabbixv1.ZabbixImage{Name: defaultName, PullPolicy: corev1.PullIfNotPresent}
	mergeImage := func(source *zabbixv1.ZabbixImage) {
		if source == nil {
			return
		}
		if source.Registry != "" {
			image.Registry = source.Registry
		}
		if source.Repository != "" {
			image.Repository = source.Repository
		}
		if source.Name != "" {
			image.Name = source.Name
		}
		if source.Tag != "" {
			image.Tag = source.Tag
		}
		if source.PullPolicy != "" {
			image.PullPolicy = source.PullPolicy
		}
		if len(source.PullSecrets) > 0 {
			image.PullSecrets = append([]corev1.LocalObjectReference(nil), source.PullSecrets...)
		}
	}
	mergeImage(operator)
	mergeImage(instance)
	return image
}

func (r *ZabbixInstanceReconciler) mapOperatorConfigToInstances(ctx context.Context, object client.Object) []reconcile.Request {
	if object.GetName() != r.OperatorConfigMapName || object.GetNamespace() != r.OperatorConfigMapNamespace {
		return nil
	}
	var instances zabbixv1.ZabbixInstanceList
	if err := r.List(ctx, &instances); err != nil {
		logf.FromContext(ctx).Error(err, "Failed to list ZabbixInstances after operator configuration changed")
		return nil
	}
	requests := make([]reconcile.Request, 0, len(instances.Items))
	for i := range instances.Items {
		requests = append(requests, reconcile.Request{
			NamespacedName: client.ObjectKeyFromObject(&instances.Items[i]),
		})
	}
	return requests
}

func (r *ZabbixInstanceReconciler) reconcileServiceConfigs(
	ctx context.Context,
	z *zabbixv1.ZabbixInstance,
	operatorConfig *operatorZabbixConfig,
	generatedConfig map[string][]corev1.EnvVar,
) (map[string]serviceConfig, error) {
	services := []struct {
		name        string
		operatorEnv []corev1.EnvVar
		extraEnv    []corev1.EnvVar
		instance    []corev1.EnvVar
	}{
		{name: componentServer, operatorEnv: operatorConfig.Server, extraEnv: z.Spec.ZabbixServer.ExtraEnv, instance: z.Spec.ZabbixServer.Config},
		{name: componentWeb, operatorEnv: operatorConfig.WebServer, extraEnv: z.Spec.ZabbixWebServer.ExtraEnv, instance: z.Spec.ZabbixWebServer.Config},
		{name: componentAgent, operatorEnv: operatorConfig.Agent, extraEnv: z.Spec.ZabbixAgent.ExtraEnv, instance: z.Spec.ZabbixAgent.Config},
	}
	configs := make(map[string]serviceConfig, len(services))
	for _, service := range services {
		if err := validateSecretConfig(service.name, service.operatorEnv); err != nil {
			return nil, err
		}
		if err := validateSecretConfig(service.name, service.instance); err != nil {
			return nil, err
		}
		values := mergeEnv(service.operatorEnv, service.extraEnv)
		values = mergeEnv(values, service.instance)
		values = mergeEnv(values, generatedConfig[service.name])
		effective := serviceConfig{}
		if len(values) > 0 {
			data := make(map[string]string, len(values))
			for _, value := range values {
				if value.ValueFrom != nil {
					if value.Value != "" {
						return nil, fmt.Errorf("%s configuration %q sets both value and valueFrom", service.name, value.Name)
					}
					effective.SecretEnv = append(effective.SecretEnv, value)
					continue
				}
				data[value.Name] = value.Value
			}
			secretVersions := make(map[string]string)
			for _, value := range values {
				if value.ValueFrom == nil || value.ValueFrom.SecretKeyRef == nil {
					continue
				}
				name := value.ValueFrom.SecretKeyRef.Name
				if _, exists := secretVersions[name]; exists {
					continue
				}
				secret := &corev1.Secret{}
				err := r.Get(ctx, client.ObjectKey{Name: name, Namespace: z.Namespace}, secret)
				if apierrors.IsNotFound(err) {
					secretVersions[name] = ""
					continue
				}
				if err != nil {
					return nil, fmt.Errorf("get Secret %s for %s configuration: %w", name, service.name, err)
				}
				secretVersions[name] = secret.ResourceVersion
			}
			hashInput, err := json.Marshal(struct {
				Values         []corev1.EnvVar
				SecretVersions map[string]string
			}{Values: values, SecretVersions: secretVersions})
			if err != nil {
				return nil, fmt.Errorf("serialize %s configuration rollout hash: %w", service.name, err)
			}
			effective.ConfigHash = fmt.Sprintf("%x", sha256.Sum256(hashInput))
			effective.ConfigMapName = z.Name + "-" + service.name + "-config"
			configMap := &corev1.ConfigMap{
				ObjectMeta: metav1.ObjectMeta{Name: effective.ConfigMapName, Namespace: z.Namespace},
			}
			_, err = controllerutil.CreateOrUpdate(ctx, r.Client, configMap, func() error {
				configMap.Data = data
				configMap.BinaryData = nil
				configMap.Labels = r.resourceLabels(z, service.name+"-config")
				return controllerutil.SetControllerReference(z, configMap, r.Scheme)
			})
			if err != nil {
				return nil, fmt.Errorf("reconcile %s configuration ConfigMap: %w", service.name, err)
			}
		} else if err := r.deleteServiceConfigMap(ctx, z, service.name); err != nil {
			return nil, err
		}
		configs[service.name] = effective
	}
	return configs, nil
}

func validateSecretConfig(service string, values []corev1.EnvVar) error {
	for _, value := range values {
		if value.ValueFrom == nil {
			continue
		}
		if value.Value != "" {
			return fmt.Errorf("%s configuration %q sets both value and valueFrom", service, value.Name)
		}
		if value.ValueFrom.SecretKeyRef == nil {
			return fmt.Errorf("%s configuration %q must use valueFrom.secretKeyRef", service, value.Name)
		}
	}
	return nil
}

func (r *ZabbixInstanceReconciler) mapSecretToInstances(ctx context.Context, object client.Object) []reconcile.Request {
	secret, ok := object.(*corev1.Secret)
	if !ok {
		return nil
	}
	requests := make([]reconcile.Request, 0)
	if owner := metav1.GetControllerOf(secret); owner != nil &&
		owner.APIVersion == zabbixv1.GroupVersion.String() && owner.Kind == "ZabbixInstance" {
		requests = append(requests, reconcile.Request{
			NamespacedName: client.ObjectKey{Namespace: secret.Namespace, Name: owner.Name},
		})
	}

	var instances zabbixv1.ZabbixInstanceList
	if err := r.List(ctx, &instances, client.InNamespace(secret.Namespace)); err != nil {
		logf.FromContext(ctx).Error(err, "Failed to list ZabbixInstances after Secret changed", "secret", client.ObjectKeyFromObject(secret))
		return requests
	}
	// This runs for every Secret event in the cluster; avoid parsing the operator configuration
	// when no instance lives in the Secret's namespace.
	if len(instances.Items) == 0 {
		return requests
	}
	operatorConfig, err := r.loadOperatorConfig(ctx)
	if err != nil {
		logf.FromContext(ctx).Error(err, "Failed to load operator configuration while handling Secret change", "secret", client.ObjectKeyFromObject(secret))
		return requests
	}
	operatorReferences := configReferencesSecret(operatorConfig.Server, secret.Name) ||
		configReferencesSecret(operatorConfig.WebServer, secret.Name) ||
		configReferencesSecret(operatorConfig.Agent, secret.Name)
	for i := range instances.Items {
		instance := &instances.Items[i]
		if operatorReferences || instanceReferencesSecret(instance, secret.Name) {
			requests = append(requests, reconcile.Request{NamespacedName: client.ObjectKeyFromObject(instance)})
		}
	}
	return requests
}

func instanceReferencesSecret(instance *zabbixv1.ZabbixInstance, name string) bool {
	if slices.Contains(userDirectorySecretNames(instance), name) {
		return true
	}
	var bases []*zabbixv1.ZabbixBase
	if instance.Spec.ZabbixServer != nil {
		bases = append(bases, &instance.Spec.ZabbixServer.ZabbixBase)
	}
	if instance.Spec.ZabbixWebServer != nil {
		bases = append(bases, &instance.Spec.ZabbixWebServer.ZabbixBase)
	}
	if instance.Spec.ZabbixAgent != nil {
		bases = append(bases, &instance.Spec.ZabbixAgent.ZabbixBase)
	}
	for _, base := range bases {
		if configReferencesSecret(base.Config, name) || configReferencesSecret(base.ExtraEnv, name) {
			return true
		}
	}
	return false
}

func configReferencesSecret(values []corev1.EnvVar, name string) bool {
	for _, value := range values {
		if value.ValueFrom != nil && value.ValueFrom.SecretKeyRef != nil && value.ValueFrom.SecretKeyRef.Name == name {
			return true
		}
	}
	return false
}

func (r *ZabbixInstanceReconciler) deleteServiceConfigMap(ctx context.Context, z *zabbixv1.ZabbixInstance, service string) error {
	configMap := &corev1.ConfigMap{}
	key := client.ObjectKey{Name: z.Name + "-" + service + "-config", Namespace: z.Namespace}
	if err := r.Get(ctx, key, configMap); err != nil {
		if apierrors.IsNotFound(err) {
			return nil
		}
		return fmt.Errorf("get %s configuration ConfigMap: %w", service, err)
	}
	owner := metav1.GetControllerOf(configMap)
	if owner == nil || owner.UID != z.UID || owner.Name != z.Name {
		return nil
	}
	if err := r.Delete(ctx, configMap); err != nil && !apierrors.IsNotFound(err) {
		return fmt.Errorf("delete %s configuration ConfigMap: %w", service, err)
	}
	return nil
}
