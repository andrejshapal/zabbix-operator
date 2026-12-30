//go:build e2e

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

package e2e

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Deepreo/gozabbix"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixobject"
	"github.com/andrejshapal/zabbix-operator/internal/zabbixapi"
	coreV1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	apimeta "k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/portforward"
	"k8s.io/client-go/transport/spdy"
	"sigs.k8s.io/e2e-framework/klient/k8s"
	"sigs.k8s.io/e2e-framework/klient/k8s/resources"
	"sigs.k8s.io/e2e-framework/klient/wait"
	"sigs.k8s.io/e2e-framework/klient/wait/conditions"
	"sigs.k8s.io/e2e-framework/pkg/envconf"

	zabbixV1 "github.com/andrejshapal/zabbix-operator/api/v1"
)

const (
	// zabbixWebContainerPort is the port the Zabbix web container listens on.
	zabbixWebContainerPort = 8080

	// Zabbix API error messages asserted by the tests.
	errLoginRejected = "Incorrect user name or password or account is temporarily blocked"
	errNotAuthorized = "Not authorized"
)

// --- Kubernetes helpers -------------------------------------------------------------------------

// readyCondition returns the Ready condition of any object with status.conditions.
func readyCondition(obj k8s.Object) (*metav1.Condition, error) {
	raw, err := json.Marshal(obj)
	if err != nil {
		return nil, err
	}
	var status struct {
		Status struct {
			Conditions []metav1.Condition `json:"conditions"`
		} `json:"status"`
	}
	if err := json.Unmarshal(raw, &status); err != nil {
		return nil, err
	}
	return apimeta.FindStatusCondition(status.Status.Conditions, "Ready"), nil
}

// waitForReady waits until the Ready condition of obj is True for its current generation.
// It returns an error instead of failing the test, so it is safe to call from goroutines.
func waitForReady(ctx context.Context, r *resources.Resources, obj k8s.Object, timeout time.Duration) error {
	target := obj.DeepCopyObject().(k8s.Object)
	var lastMsg string
	err := wait.For(func(ctx context.Context) (bool, error) {
		if err := r.Get(ctx, obj.GetName(), obj.GetNamespace(), target); err != nil {
			return false, err
		}
		cond, err := readyCondition(target)
		if err != nil || cond == nil {
			return false, err
		}
		lastMsg = fmt.Sprintf("status=%s reason=%s message=%q", cond.Status, cond.Reason, cond.Message)
		if cond.Status == metav1.ConditionTrue && cond.ObservedGeneration == target.GetGeneration() {
			return true, nil
		}
		if cond.Reason == "Failed" || cond.Reason == "InvalidSpec" {
			return false, fmt.Errorf("%T %s failed: %s", obj, obj.GetName(), cond.Message)
		}
		return false, nil
	}, wait.WithContext(ctx), wait.WithImmediate(), wait.WithInterval(2*time.Second), wait.WithTimeout(timeout))
	if err != nil {
		return fmt.Errorf("%T %s not ready: %w (last condition: %s)", obj, obj.GetName(), err, lastMsg)
	}
	return nil
}

// waitForLatestValue waits until the Latest Value of the specified item is equal to the expected value.
func waitForLatestValue(ctx context.Context, client *gozabbix.Client,
	params *gozabbix.HistoryGetParams, itemId string, expected string, expectedLength int, timeout time.Duration) error {
	var lastMsg string
	err := wait.For(func(ctx context.Context) (bool, error) {
		history, err := client.History().Get(ctx, *params)
		if err != nil {
			return false, fmt.Errorf("failed to get Latest Item Value %s: %s", itemId, err)
		}
		if len(history) != expectedLength {
			lastMsg = fmt.Sprintf("expected %d Latest Item Value %s, got %d", expectedLength, itemId, len(history))
			return false, nil
		}

		if len(history) > 0 && history[0].Value != expected {
			lastMsg = fmt.Sprintf("expected Latest Item Value %s, got %s", expected, history[0].Value)
			return false, nil
		}
		return true, nil
	}, wait.WithContext(ctx), wait.WithImmediate(), wait.WithInterval(2*time.Second), wait.WithTimeout(timeout))
	if err != nil {
		return fmt.Errorf("macro value is not expected: %s, %s", err, lastMsg)
	}
	return nil
}

// createAndWaitReady creates obj and waits until it is Ready.
func createAndWaitReady(ctx context.Context, r *resources.Resources, obj k8s.Object, timeout time.Duration) error {
	if err := r.Create(ctx, obj); err != nil {
		return fmt.Errorf("create %T %s: %w", obj, obj.GetName(), err)
	}
	return waitForReady(ctx, r, obj, timeout)
}

// mergePatch applies patch as a JSON merge patch to obj. Custom resources do not support
// strategic merge patches.
func mergePatch(ctx context.Context, t *testing.T, r *resources.Resources, obj k8s.Object, patch any) {
	t.Helper()
	data, err := json.Marshal(patch)
	if err != nil {
		t.Fatalf("marshal patch for %T %s: %v", obj, obj.GetName(), err)
	}
	if err := r.Patch(ctx, obj, k8s.Patch{PatchType: types.MergePatchType, Data: data}); err != nil {
		t.Fatalf("patch %T %s: %v", obj, obj.GetName(), err)
	}
}

// mergePatchAndWaitReady patches obj and waits until the change is reconciled.
func mergePatchAndWaitReady(ctx context.Context, t *testing.T, r *resources.Resources, obj k8s.Object, patch any) {
	t.Helper()
	mergePatch(ctx, t, r, obj, patch)
	if err := waitForReady(ctx, r, obj, 5*time.Minute); err != nil {
		t.Fatal(err)
	}
}

// deleteAndWait deletes objects in the given order and waits for each one to be gone,
// so finalizers and the deletion logic of the controllers are exercised.
func deleteAndWait(ctx context.Context, t *testing.T, r *resources.Resources, objs ...k8s.Object) {
	t.Helper()
	for _, obj := range objs {
		if err := r.Delete(ctx, obj); err != nil {
			if !apierrors.IsNotFound(err) {
				t.Errorf("delete %T %s: %v", obj, obj.GetName(), err)
			}
			continue
		}
		if err := wait.For(
			conditions.New(r).ResourceDeleted(obj),
			wait.WithContext(ctx),
			wait.WithImmediate(),
			wait.WithInterval(2*time.Second),
			wait.WithTimeout(3*time.Minute),
		); err != nil {
			t.Errorf("%T %s was not deleted: %v", obj, obj.GetName(), err)
		}
	}
}

// --- Zabbix API helpers -------------------------------------------------------------------------

// zabbixClient returns a Zabbix API client for the web frontend of the instance. It reaches the
// frontend through a port-forward to one of its web pods, like `kubectl port-forward`; the tunnel
// is closed when the test finishes.
//
// The API server service proxy cannot be used: kube-apiserver strips the Authorization header
// after authenticating the request, so Zabbix session and API tokens would never arrive.
func zabbixClient(
	ctx context.Context, t *testing.T, cfg *envconf.Config, z *zabbixV1.ZabbixInstance,
) *gozabbix.Client {
	t.Helper()
	localPort, stop, err := portForwardZabbixWeb(ctx, cfg, z)
	if err != nil {
		t.Fatalf("connect to Zabbix %s: %v", z.Name, err)
	}
	t.Cleanup(stop)
	client, err := gozabbix.New(fmt.Sprintf("http://127.0.0.1:%d/api_jsonrpc.php", localPort),
		gozabbix.WithHTTPClient(&http.Client{Timeout: 30 * time.Second}))
	if err != nil {
		t.Fatalf("create Zabbix client for %s: %v", z.Name, err)
	}
	return client
}

// expectLogin asserts that the user can log in to the instance.
func expectLogin(
	ctx context.Context, t *testing.T, cfg *envconf.Config, z *zabbixV1.ZabbixInstance, user, password string,
) {
	t.Helper()
	if _, err := zabbixClient(ctx, t, cfg, z).User().Login(ctx, user, password); err != nil {
		t.Fatalf("login of %s to Zabbix %s failed: %v", user, z.Name, err)
	}
}

// expectLoginRejected asserts that Zabbix rejects the credentials of the user.
func expectLoginRejected(
	ctx context.Context, t *testing.T, cfg *envconf.Config, z *zabbixV1.ZabbixInstance, user, password string,
) {
	t.Helper()
	_, err := zabbixClient(ctx, t, cfg, z).User().Login(ctx, user, password)
	expectZabbixError(t, err, errLoginRejected, fmt.Sprintf("login of %s to Zabbix %s", user, z.Name))
}

// expectTokenAccepted asserts that the API token can call the API of the instance.
func expectTokenAccepted(
	ctx context.Context, t *testing.T, cfg *envconf.Config, z *zabbixV1.ZabbixInstance, token string,
) {
	t.Helper()
	client := zabbixClient(ctx, t, cfg, z)
	client.SetToken(token)
	if _, err := client.User().Get(ctx, gozabbix.UserGetParams{}); err != nil {
		t.Fatalf("API call with the API token to Zabbix %s failed: %v", z.Name, err)
	}
}

// expectTokenRejected asserts that Zabbix rejects the API token.
func expectTokenRejected(
	ctx context.Context, t *testing.T, cfg *envconf.Config, z *zabbixV1.ZabbixInstance, token string,
) {
	t.Helper()
	client := zabbixClient(ctx, t, cfg, z)
	client.SetToken(token)
	_, err := client.User().Get(ctx, gozabbix.UserGetParams{})
	expectZabbixError(t, err, errNotAuthorized, fmt.Sprintf("API call with the API token to Zabbix %s", z.Name))
}

// expectZabbixError asserts that err is a Zabbix API error containing want.
func expectZabbixError(t *testing.T, err error, want, action string) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s succeeded, expected Zabbix error %q", action, want)
	}
	if _, ok := gozabbix.AsAPIError(err); !ok || !strings.Contains(err.Error(), want) {
		t.Fatalf("%s: got error %v, expected Zabbix error %q", action, err, want)
	}
}

// portForwardZabbixWeb forwards a random local port to the web container of a ready web pod of
// the instance. It returns the local port and a function that closes the tunnel.
func portForwardZabbixWeb(
	ctx context.Context, cfg *envconf.Config, z *zabbixV1.ZabbixInstance,
) (uint16, func(), error) {
	pod, err := readyWebPod(ctx, cfg, z)
	if err != nil {
		return 0, nil, err
	}

	restConfig := cfg.Client().RESTConfig()
	forwardURL, err := url.Parse(restConfig.Host)
	if err != nil {
		return 0, nil, fmt.Errorf("parse API server URL: %w", err)
	}
	forwardURL = forwardURL.JoinPath("api", "v1", "namespaces", pod.Namespace, "pods", pod.Name, "portforward")
	transport, upgrader, err := spdy.RoundTripperFor(restConfig)
	if err != nil {
		return 0, nil, fmt.Errorf("create port-forward transport: %w", err)
	}
	dialer := spdy.NewDialer(upgrader, &http.Client{Transport: transport}, http.MethodPost, forwardURL)

	stopCh, readyCh := make(chan struct{}), make(chan struct{})
	forwarder, err := portforward.NewOnAddresses(dialer, []string{"127.0.0.1"},
		[]string{fmt.Sprintf("0:%d", zabbixWebContainerPort)}, stopCh, readyCh, io.Discard, os.Stderr)
	if err != nil {
		return 0, nil, fmt.Errorf("create port-forward to %s/%s: %w", pod.Namespace, pod.Name, err)
	}
	var once sync.Once
	stop := func() { once.Do(func() { close(stopCh) }) }

	errCh := make(chan error, 1)
	go func() { errCh <- forwarder.ForwardPorts() }()
	select {
	case <-readyCh:
	case err := <-errCh:
		stop()
		return 0, nil, fmt.Errorf("port-forward to %s/%s: %w", pod.Namespace, pod.Name, err)
	case <-ctx.Done():
		stop()
		return 0, nil, ctx.Err()
	case <-time.After(30 * time.Second):
		stop()
		return 0, nil, fmt.Errorf("port-forward to %s/%s was not ready within 30s", pod.Namespace, pod.Name)
	}
	ports, err := forwarder.GetPorts()
	if err == nil && len(ports) == 0 {
		err = errors.New("no ports forwarded")
	}
	if err != nil {
		stop()
		return 0, nil, fmt.Errorf("get forwarded port of %s/%s: %w", pod.Namespace, pod.Name, err)
	}
	return ports[0].Local, stop, nil
}

// readyWebPod returns a running and ready web pod of the instance.
func readyWebPod(ctx context.Context, cfg *envconf.Config, z *zabbixV1.ZabbixInstance) (*coreV1.Pod, error) {
	var pods coreV1.PodList
	if err := cfg.Client().Resources(z.Namespace).List(ctx, &pods,
		resources.WithLabelSelector("app.kubernetes.io/name="+z.Name+"-web")); err != nil {
		return nil, fmt.Errorf("list web pods of %s: %w", z.Name, err)
	}
	i := slices.IndexFunc(pods.Items, func(pod coreV1.Pod) bool {
		return pod.DeletionTimestamp == nil && pod.Status.Phase == coreV1.PodRunning &&
			slices.ContainsFunc(pod.Status.Conditions, func(c coreV1.PodCondition) bool {
				return c.Type == coreV1.PodReady && c.Status == coreV1.ConditionTrue
			})
	})
	if i < 0 {
		return nil, fmt.Errorf("no ready web pod found for ZabbixInstance %s/%s", z.Namespace, z.Name)
	}
	return &pods.Items[i], nil
}

func decodeNoID(t *testing.T, idKeyName []string, b []byte) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("Failed to unmarshal: %v", err)
	}
	for _, key := range idKeyName {
		delete(m, key)
	}
	return m
}

func ZabbixClientWithOperatorTokenFromSecret(ctx context.Context, t *testing.T,
	cfg *envconf.Config, z *zabbixV1.ZabbixInstance) *gozabbix.Client {
	t.Helper()

	r := cfg.Client().Resources()
	var secret coreV1.Secret
	err := r.Get(ctx, zabbixapi.OperatorSecretName(z.Name), z.Namespace, &secret)
	if err != nil {
		t.Fatalf("Failed to get secret %s: %s", zabbixapi.OperatorSecretName(z.Name), err)
	}

	client := zabbixClient(ctx, t, cfg, z)
	client.SetToken(string(secret.Data["apiToken"]))
	return client
}

func historyParams(itemIds []string) gozabbix.HistoryGetParams {
	return gozabbix.HistoryGetParams{
		GetParams: gozabbix.GetParams{
			Output:    zabbixobject.Extend,
			Limit:     1,
			SortField: []string{"clock"},
			SortOrder: []string{"DESC"},
		},
		ItemIDs: itemIds,
		History: &[]int{4}[0],
	}
}

func mediaTypeTest(client *gozabbix.Client, ctx context.Context,
	mediaTypeNames []string, expectedCount int) error {
	params := gozabbix.MediaTypeGetParams{
		GetParams: gozabbix.GetParams{
			Output: zabbixobject.Extend,
			Filter: map[string]any{
				zabbixobject.NameProperty: mediaTypeNames,
			},
		},
	}
	medias, err := client.MediaType().Get(ctx, params)
	if err != nil {
		return fmt.Errorf("failed to get MediaTypes: %w", err)
	}
	if len(medias) != expectedCount {
		return fmt.Errorf("expected %d MediaTypes, got %d", expectedCount, len(medias))
	}
	return nil
}
