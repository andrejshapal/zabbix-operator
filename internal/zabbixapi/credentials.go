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

// Package zabbixapi contains helpers shared by controllers that talk to the
// Zabbix JSON-RPC API of a ZabbixInstance.
package zabbixapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/Deepreo/gozabbix"
	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
)

const (
	operatorSecretSuffix  = "-operator-credentials"
	OperatorUsernameKey   = "username"
	OperatorUserIDKey     = "userid"
	OperatorTokenIDKey    = "tokenid"
	OperatorAPITokenKey   = "apiToken"
	OperatorConfiguredKey = "operatorConfigured"

	// DefaultWebServicePort is the web Service port used when spec.webServer.service.port is not set.
	DefaultWebServicePort int32 = 80
)

var transport = newTransport(10)

// ConfigureTransport sets the process-wide connection pool before controllers start.
func ConfigureTransport(limit int) {
	transport = newTransport(limit)
}

func newTransport(limit int) *http.Transport {
	// Each instance has a distinct Service endpoint. HTTP/1 permits one active
	// request per connection, including while the response body is being read.
	protocols := &http.Protocols{}
	protocols.SetHTTP1(true)
	return &http.Transport{
		Protocols: protocols, MaxConnsPerHost: limit, MaxIdleConnsPerHost: limit,
		IdleConnTimeout: 90 * time.Second,
	}
}

// NewClient shares connections across controllers, but not authentication state.
func NewClient(url string, opts ...gozabbix.Option) (*gozabbix.Client, error) {
	hc := &http.Client{Timeout: 30 * time.Second, Transport: apiTransport{transport}}
	return gozabbix.New(url, append(opts, gozabbix.WithHTTPClient(hc))...)
}

// OperatorSecretName returns the name of the Secret holding the operator API credentials of an instance.
func OperatorSecretName(instanceName string) string {
	return instanceName + operatorSecretSuffix
}

// URL returns the in-cluster Zabbix JSON-RPC endpoint of an instance.
// It honours a custom web Service port.
func URL(instance *zabbixv1.ZabbixInstance) string {
	port := DefaultWebServicePort
	if web := instance.Spec.ZabbixWebServer; web != nil && web.Service != nil && web.Service.Port != 0 {
		port = web.Service.Port
	}
	return fmt.Sprintf("http://%s-web.%s.svc:%d/api_jsonrpc.php", instance.Name, instance.Namespace, port)
}

// Token returns the operator API token of an instance once it has been initialized.
func Token(ctx context.Context, reader client.Reader, instance *zabbixv1.ZabbixInstance) (string, error) {
	secret := &corev1.Secret{}
	key := client.ObjectKey{Namespace: instance.Namespace, Name: OperatorSecretName(instance.Name)}
	if err := reader.Get(ctx, key, secret); err != nil {
		return "", fmt.Errorf("get Zabbix API credentials Secret %s: %w", key, err)
	}
	if string(secret.Data[OperatorConfiguredKey]) != "true" {
		return "", errors.New("zabbix operator API token has not been initialized")
	}
	token := string(secret.Data[OperatorAPITokenKey])
	if token == "" {
		return "", fmt.Errorf("zabbix API credentials Secret %s has no API token", key)
	}
	return token, nil
}
