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

package zabbixsync

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
)

// ReadSecretValue returns the value of a key of a Secret in the operator namespace. A missing
// namespace, Secret or key is reported as a DependencyError. Errors never include the value.
func ReadSecretValue(
	ctx context.Context, reader client.Reader, namespace string, selector zabbixv1.ZabbixSecretKeySelector,
) (string, error) {
	if namespace == "" {
		return "", NewDependencyError(
			"operator namespace is not configured; set POD_NAMESPACE or --operator-namespace to read Secrets")
	}
	secret := &corev1.Secret{}
	key := client.ObjectKey{Namespace: namespace, Name: selector.Name}
	if err := reader.Get(ctx, key, secret); err != nil {
		if apierrors.IsNotFound(err) {
			return "", NewDependencyError("Secret %s does not exist", key)
		}
		return "", fmt.Errorf("get Secret %s: %w", key, err)
	}
	value, ok := secret.Data[selector.Key]
	if !ok {
		return "", NewDependencyError("Secret %s has no key %q", key, selector.Key)
	}
	return string(value), nil
}
