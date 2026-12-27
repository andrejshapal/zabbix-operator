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
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Deepreo/gozabbix"
	zabbixV1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"golang.org/x/sync/errgroup"
	coreV1 "k8s.io/api/core/v1"
	networkV1 "k8s.io/api/networking/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	apimeta "k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/portforward"
	"k8s.io/client-go/transport/spdy"
	"sigs.k8s.io/e2e-framework/klient"
	"sigs.k8s.io/e2e-framework/klient/k8s"
	"sigs.k8s.io/e2e-framework/klient/k8s/resources"
	"sigs.k8s.io/e2e-framework/klient/wait"
	"sigs.k8s.io/e2e-framework/klient/wait/conditions"
	"sigs.k8s.io/e2e-framework/pkg/env"
	"sigs.k8s.io/e2e-framework/pkg/envconf"
	"sigs.k8s.io/e2e-framework/pkg/envfuncs"
	"sigs.k8s.io/e2e-framework/pkg/features"
)

const (
	namespace         = "zabbix"
	operatorNamespace = "zabbix-operator-system"
	userPassword      = "l3n9`PNVv(,9aW2"

	zabbixAName     = "zabbix-a"
	zabbixBName     = "zabbix-b"
	adminRoleName   = "admin"
	testGroupName   = "test"
	userSecretName  = "simple-user-password"
	simpleUserName  = "simple-user"
	userPasswordKey = "password"
)

func testSelector() metav1.LabelSelector {
	return metav1.LabelSelector{MatchLabels: map[string]string{"test": "true"}}
}

// Builders return fresh objects on every call, so state written back by Create
// (resourceVersion, uid, ...) never leaks between tests or -count runs.

func newZabbixInstance(name string, labels map[string]string) *zabbixV1.ZabbixInstance {
	return &zabbixV1.ZabbixInstance{
		TypeMeta: metav1.TypeMeta{
			APIVersion: "zabbix.swisscom.com/v1",
			Kind:       "ZabbixInstance",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: namespace,
			Labels:    labels,
		},
		Spec: zabbixV1.ZabbixInstanceSpec{
			MySQL: &zabbixV1.ZabbixMySQL{
				Enabled: true,
			},
			ZabbixWebServer: &zabbixV1.ZabbixWebServer{
				ZabbixIngress: &zabbixV1.ZabbixIngress{
					Enabled: true,
					Hosts: []zabbixV1.ZabbixIngressHost{
						{
							Host: "zabbix.local",
							Paths: []networkV1.HTTPIngressPath{
								{
									Path:     "/" + name,
									PathType: func() *networkV1.PathType { pt := networkV1.PathTypePrefix; return &pt }(),
									Backend: networkV1.IngressBackend{
										Service: &networkV1.IngressServiceBackend{
											Name: fmt.Sprintf("%s-web", name),
											Port: networkV1.ServiceBackendPort{
												Number: 80,
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func newAdminRole() *zabbixV1.ZabbixRole {
	return &zabbixV1.ZabbixRole{
		TypeMeta: metav1.TypeMeta{
			APIVersion: "zabbix.swisscom.com/v1",
			Kind:       "ZabbixRole",
		},
		ObjectMeta: metav1.ObjectMeta{Name: adminRoleName},
		Spec: zabbixV1.ZabbixRoleSpec{
			Name: "Admin role",
			Type: zabbixV1.ZabbixUserTypeAdmin,
			ZabbixSyncSpec: zabbixV1.ZabbixSyncSpec{
				ZabbixInstanceSelector: testSelector(),
			},
		},
	}
}

func newTestGroup() *zabbixV1.ZabbixUserGroup {
	return &zabbixV1.ZabbixUserGroup{
		TypeMeta: metav1.TypeMeta{
			APIVersion: "zabbix.swisscom.com/v1",
			Kind:       "ZabbixUserGroup",
		},
		ObjectMeta: metav1.ObjectMeta{Name: testGroupName},
		Spec: zabbixV1.ZabbixUserGroupSpec{
			Name: testGroupName,
			ZabbixSyncSpec: zabbixV1.ZabbixSyncSpec{
				ZabbixInstanceSelector: testSelector(),
			},
		},
	}
}

func newUserSecret() *coreV1.Secret {
	return &coreV1.Secret{
		TypeMeta: metav1.TypeMeta{
			APIVersion: "v1",
			Kind:       "Secret",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:      userSecretName,
			Namespace: operatorNamespace,
		},
		StringData: map[string]string{
			userPasswordKey: userPassword,
		},
	}
}

func newSimpleUser() *zabbixV1.ZabbixUser {
	return &zabbixV1.ZabbixUser{
		TypeMeta: metav1.TypeMeta{
			APIVersion: "zabbix.swisscom.com/v1",
			Kind:       "ZabbixUser",
		},
		ObjectMeta: metav1.ObjectMeta{Name: simpleUserName},
		Spec: zabbixV1.ZabbixUserSpec{
			ZabbixSyncSpec: zabbixV1.ZabbixSyncSpec{
				ZabbixInstanceSelector: testSelector(),
			},
			Username: simpleUserName,
			PasswordFrom: &zabbixV1.ZabbixSecretValueSource{
				SecretKeyRef: zabbixV1.ZabbixSecretKeySelector{
					Name: userSecretName,
					Key:  userPasswordKey,
				},
			},
			RoleRef: zabbixV1.ZabbixRoleReference{Name: adminRoleName},
			UserGroupRefs: []zabbixV1.ZabbixUserGroupReference{
				{Name: testGroupName},
			},
		},
	}
}

func waitForConditionReady[T k8s.Object](
	r *resources.Resources,
	obj T,
	getConditions func(T) []metav1.Condition,
	opts ...wait.Option,
) error {
	var lastMsg string
	name := obj.GetName()
	ns := obj.GetNamespace()

	err := wait.For(func(ctx context.Context) (bool, error) {
		target := obj.DeepCopyObject().(T)
		if err := r.Get(ctx, name, ns, target); err != nil {
			return false, err
		}

		if cond := apimeta.FindStatusCondition(getConditions(target), "Ready"); cond != nil {
			lastMsg = fmt.Sprintf("status=%s reason=%s message=%q", cond.Status, cond.Reason, cond.Message)

			if cond.Status == metav1.ConditionTrue && cond.ObservedGeneration == target.GetGeneration() {
				return true, nil
			}
			if cond.Reason == "Failed" || cond.Reason == "InvalidSpec" {
				return false, fmt.Errorf("%s/%s failed: %s", ns, name, cond.Message)
			}
		}

		return false, nil
	}, append([]wait.Option{wait.WithImmediate(), wait.WithInterval(2 * time.Second)}, opts...)...)

	if err != nil && lastMsg != "" {
		return fmt.Errorf("%w (last condition: %s)", err, lastMsg)
	}
	return err
}

// zabbixWebContainerPort is the port the Zabbix web container listens on.
const zabbixWebContainerPort = 8080

// newZabbixAPIClient returns a Zabbix API client that reaches the web frontend of the instance
// through a port-forward to one of its web pods, like `kubectl port-forward`. The tunnel is closed
// when the test finishes.
//
// The API server service proxy cannot be used: kube-apiserver strips the Authorization header
// after authenticating the request, so Zabbix session and API tokens would never arrive.
func newZabbixAPIClient(ctx context.Context, t *testing.T, cfg *envconf.Config, z *zabbixV1.ZabbixInstance) (*gozabbix.Client, error) {
	t.Helper()
	localPort, stop, err := portForwardZabbixWeb(ctx, cfg, z)
	if err != nil {
		return nil, err
	}
	t.Cleanup(stop)
	return gozabbix.New(fmt.Sprintf("http://127.0.0.1:%d/api_jsonrpc.php", localPort),
		gozabbix.WithHTTPClient(&http.Client{Timeout: 30 * time.Second}))
}

// portForwardZabbixWeb forwards a random local port to the web container of a ready web pod of
// the instance. It returns the local port and a function that closes the tunnel.
func portForwardZabbixWeb(ctx context.Context, cfg *envconf.Config, z *zabbixV1.ZabbixInstance) (uint16, func(), error) {
	var pods coreV1.PodList
	if err := cfg.Client().Resources(z.Namespace).List(ctx, &pods,
		resources.WithLabelSelector("app.kubernetes.io/name="+z.Name+"-web")); err != nil {
		return 0, nil, fmt.Errorf("list web pods of %s: %w", z.Name, err)
	}
	podIndex := slices.IndexFunc(pods.Items, func(pod coreV1.Pod) bool {
		return pod.DeletionTimestamp == nil && pod.Status.Phase == coreV1.PodRunning &&
			slices.ContainsFunc(pod.Status.Conditions, func(c coreV1.PodCondition) bool {
				return c.Type == coreV1.PodReady && c.Status == coreV1.ConditionTrue
			})
	})
	if podIndex < 0 {
		return 0, nil, fmt.Errorf("no ready web pod found for ZabbixInstance %s/%s", z.Namespace, z.Name)
	}
	pod := pods.Items[podIndex]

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
	if err != nil || len(ports) == 0 {
		stop()
		return 0, nil, fmt.Errorf("get forwarded port of %s/%s: %v", pod.Namespace, pod.Name, err)
	}
	return ports[0].Local, stop, nil
}

// createZabbix creates the instance and waits until it is Ready.
// It returns an error instead of calling t.Fatal, so it is safe to call from goroutines.
func createZabbix(ctx context.Context, zabbixInstance *zabbixV1.ZabbixInstance, client klient.Client) error {
	if err := client.Resources().Create(ctx, zabbixInstance); err != nil {
		return fmt.Errorf("create zabbix instance %s: %w", zabbixInstance.Name, err)
	}
	if err := waitForConditionReady(
		client.Resources(),
		&zabbixV1.ZabbixInstance{ObjectMeta: metav1.ObjectMeta{
			Name: zabbixInstance.Name, Namespace: zabbixInstance.Namespace,
		}},
		func(cr *zabbixV1.ZabbixInstance) []metav1.Condition { return cr.Status.Conditions },
		wait.WithContext(ctx),
		wait.WithInterval(5*time.Second),
		wait.WithTimeout(5*time.Minute),
	); err != nil {
		return fmt.Errorf("zabbix instance %s not ready: %w", zabbixInstance.Name, err)
	}
	return nil
}

// deleteAndWait deletes objects in the given order and waits for each one to be gone,
// so finalizers / controller deletion logic are actually exercised.
func deleteAndWait(ctx context.Context, t *testing.T, r *resources.Resources, objs ...k8s.Object) {
	t.Helper()
	for _, obj := range objs {
		if err := r.Delete(ctx, obj); err != nil {
			if !apierrors.IsNotFound(err) {
				t.Errorf("failed to delete %T %s: %v", obj, obj.GetName(), err)
			}
			continue
		}
		if err := wait.For(
			conditions.New(r).ResourceDeleted(obj),
			wait.WithContext(ctx),
			wait.WithInterval(5*time.Second),
			wait.WithTimeout(3*time.Minute),
		); err != nil {
			t.Errorf("%T %s was not deleted: %v", obj, obj.GetName(), err)
		}
	}
}

var testEnv env.Environment

func TestMain(m *testing.M) {
	cfg, err := envconf.NewFromFlags()
	if err != nil {
		log.Fatalf("failed to parse e2e flags: %v", err)
	}
	if err := zabbixV1.AddToScheme(clientgoscheme.Scheme); err != nil {
		log.Fatalf("failed to add zabbix scheme: %v", err)
	}

	testEnv = env.NewWithConfig(cfg)
	testEnv.Setup(
		envfuncs.CreateNamespace(namespace),
	)
	testEnv.Finish(
		envfuncs.DeleteNamespace(namespace),
	)
	os.Exit(testEnv.Run(m))
}

func TestUser(t *testing.T) {
	var (
		zabbixA     = newZabbixInstance(zabbixAName, map[string]string{"test": "true"})
		zabbixB     = newZabbixInstance(zabbixBName, map[string]string{"test": "false"})
		adminRole   = newAdminRole()
		testGroup   = newTestGroup()
		userSecret  = newUserSecret()
		simpleUser  = newSimpleUser()
		tokenSecret coreV1.Secret
	)

	feature := features.New("User Controller")

	feature.Setup(func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
		client := cfg.Client()

		g, gctx := errgroup.WithContext(ctx)
		for _, z := range []*zabbixV1.ZabbixInstance{zabbixA, zabbixB} {
			g.Go(func() error { return createZabbix(gctx, z, client) })
		}
		if err := g.Wait(); err != nil {
			t.Fatal(err)
		}
		return ctx
	})

	feature.Assess("User Group creation", func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
		client := cfg.Client()
		if err := client.Resources().Create(ctx, testGroup); err != nil {
			t.Fatalf("Failed to create user group: %s", err)
		}
		if err := waitForConditionReady(
			client.Resources(),
			&zabbixV1.ZabbixUserGroup{ObjectMeta: metav1.ObjectMeta{Name: testGroup.Name}},
			func(cr *zabbixV1.ZabbixUserGroup) []metav1.Condition { return cr.Status.Conditions },
			wait.WithTimeout(2*time.Minute),
		); err != nil {
			t.Fatal(err)
		}
		return ctx
	})

	feature.Assess("User Role creation", func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
		client := cfg.Client()
		if err := client.Resources().Create(ctx, adminRole); err != nil {
			t.Fatalf("Failed to create user role: %s", err)
		}
		if err := waitForConditionReady(
			client.Resources(),
			&zabbixV1.ZabbixRole{ObjectMeta: metav1.ObjectMeta{Name: adminRole.Name}},
			func(cr *zabbixV1.ZabbixRole) []metav1.Condition { return cr.Status.Conditions },
			wait.WithTimeout(2*time.Minute),
		); err != nil {
			t.Fatal(err)
		}
		return ctx
	})

	feature.Assess("User Secret creation", func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
		client := cfg.Client()
		if err := client.Resources().Create(ctx, userSecret); err != nil {
			t.Fatalf("Failed to create user secret: %s", err)
		}
		if err := wait.For(
			conditions.New(client.Resources()).ResourceMatch(userSecret, func(object k8s.Object) bool {
				return true
			}),
			wait.WithTimeout(3*time.Minute),
			wait.WithInterval(10*time.Second),
		); err != nil {
			t.Fatal(err)
		}
		return ctx
	})

	feature.Assess("User creation", func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
		client := cfg.Client()
		if err := client.Resources().Create(ctx, simpleUser); err != nil {
			t.Fatalf("Failed to create user: %s", err)
		}
		if err := waitForConditionReady(
			client.Resources(),
			&zabbixV1.ZabbixUser{ObjectMeta: metav1.ObjectMeta{Name: simpleUser.Name}},
			func(cr *zabbixV1.ZabbixUser) []metav1.Condition { return cr.Status.Conditions },
			wait.WithTimeout(2*time.Minute),
		); err != nil {
			t.Fatal(err)
		}
		return ctx
	})

	feature.Assess("Login to ZabbixA should succeed",
		func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
			zabbix, err := newZabbixAPIClient(ctx, t, cfg, zabbixA)
			if err != nil {
				t.Fatalf("Failed to create Zabbix client: %s", err)
			}
			_, err = zabbix.User().Login(ctx, simpleUserName, userPassword)
			if err != nil {
				t.Fatalf("Failed to login to Zabbix: %s", err)
			}
			return ctx
		})

	feature.Assess("Login to ZabbixB should fail",
		func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
			zabbix, err := newZabbixAPIClient(ctx, t, cfg, zabbixB)
			if err != nil {
				t.Fatalf("Failed to create Zabbix client: %s", err)
			}
			_, err = zabbix.User().Login(ctx, simpleUserName, userPassword)
			if err != nil && strings.Contains(err.Error(), "Incorrect user name or password or account is temporarily blocked") {
				return ctx
			} else if err != nil {
				t.Fatalf("Failed to login to Zabbix: %s", err)
			}
			t.Fatalf("Successfully able to login to Zabbix: %s", err)
			return ctx
		})

	feature.Assess("Link User to ZabbixB and login should succeed",
		func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
			client := cfg.Client()
			patchData := map[string]interface{}{
				"spec": map[string]interface{}{
					"zabbixInstanceSelector": map[string]interface{}{
						"matchLabels": nil,
						"matchExpressions": []metav1.LabelSelectorRequirement{{
							"test", metav1.LabelSelectorOpIn, []string{"true", "false"}}}}}}
			patchDataBytes, err := json.Marshal(patchData)
			if err != nil {
				t.Fatalf("Failed to marshal patch data: %s", err)
			}
			for _, obj := range []k8s.Object{simpleUser, adminRole, testGroup} {
				if err := client.Resources().Patch(
					ctx,
					obj,
					// JSON merge patch.
					k8s.Patch{PatchType: types.MergePatchType, Data: patchDataBytes},
				); err != nil {
					t.Fatalf("Failed to update object: %s: %s", obj.GetName(), err)
				}
			}
			if err := waitForConditionReady(
				client.Resources(),
				&zabbixV1.ZabbixUser{ObjectMeta: metav1.ObjectMeta{
					Name: simpleUser.Name, Namespace: simpleUser.Namespace,
				}},
				func(cr *zabbixV1.ZabbixUser) []metav1.Condition { return cr.Status.Conditions },
				wait.WithContext(ctx),
				wait.WithTimeout(5*time.Minute),
			); err != nil {
				t.Fatalf("User %s not ready: %s", simpleUser.Name, err)
			}
			zabbix, err := newZabbixAPIClient(ctx, t, cfg, zabbixB)
			if err != nil {
				t.Fatalf("Failed to create Zabbix client: %s", err)
			}
			_, err = zabbix.User().Login(ctx, simpleUserName, userPassword)
			if err != nil {
				t.Fatalf("Failed to login to Zabbix: %s", err)
			}
			return ctx
		})

	feature.Assess("Create ZabbixB ApiToken and login via ApiToken should succeed",
		func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
			client := cfg.Client()
			patchData := map[string]interface{}{
				"spec": map[string]interface{}{"apiTokens": []map[string]interface{}{{
					"name": "test", "description": "test token"}}}}
			patchDataBytes, err := json.Marshal(patchData)
			if err != nil {
				t.Fatalf("Failed to marshal patch data: %s", err)
			}
			if err := client.Resources().Patch(
				ctx,
				simpleUser,
				// JSON merge patch.
				k8s.Patch{PatchType: types.MergePatchType, Data: patchDataBytes},
			); err != nil {
				t.Fatalf("Failed to update %s: %s", simpleUser.Name, err)
			}
			if err := waitForConditionReady(
				client.Resources(),
				&zabbixV1.ZabbixUser{ObjectMeta: metav1.ObjectMeta{
					Name: simpleUser.Name, Namespace: simpleUser.Namespace,
				}},
				func(cr *zabbixV1.ZabbixUser) []metav1.Condition { return cr.Status.Conditions },
				wait.WithContext(ctx),
				wait.WithTimeout(5*time.Minute),
			); err != nil {
				t.Fatalf("User %s not ready: %s", simpleUser.Name, err)
			}
			err = client.Resources().Get(ctx,
				fmt.Sprintf("%s-%s-api-tokens", zabbixB.Name, simpleUser.Name), zabbixB.Namespace, &tokenSecret)
			if err != nil {
				t.Fatalf("Failed to get %s secret: %s", fmt.Sprintf("%s-%s-api-tokens", zabbixB.Name, simpleUser.Name), err)
			}
			apiToken := string(tokenSecret.Data["test"])
			if apiToken == "" {
				t.Fatalf("API token Secret %s has no value for token %q", tokenSecret.Name, "test")
			}
			zabbix, err := newZabbixAPIClient(ctx, t, cfg, zabbixB)
			if err != nil {
				t.Fatalf("Failed to create Zabbix client: %s", err)
			}
			zabbix.SetToken(apiToken)
			_, err = zabbix.User().Get(ctx, gozabbix.UserGetParams{})
			if err != nil {
				t.Fatalf("Failed to call the Zabbix API with the API token: %s", err)
			}
			return ctx
		})

	feature.Assess("Remove ZabbixB ApiToken and login via ApiToken should fail",
		func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
			client := cfg.Client()
			patchData := map[string]interface{}{
				"spec": map[string]interface{}{"apiTokens": []map[string]interface{}{}}}
			patchDataBytes, err := json.Marshal(patchData)
			if err != nil {
				t.Fatalf("Failed to marshal patch data: %s", err)
			}
			if err := client.Resources().Patch(
				ctx,
				simpleUser,
				// JSON merge patch.
				k8s.Patch{PatchType: types.MergePatchType, Data: patchDataBytes},
			); err != nil {
				t.Fatalf("Failed to update %s: %s", simpleUser.Name, err)
			}
			if err := waitForConditionReady(
				client.Resources(),
				&zabbixV1.ZabbixUser{ObjectMeta: metav1.ObjectMeta{
					Name: simpleUser.Name, Namespace: simpleUser.Namespace,
				}},
				func(cr *zabbixV1.ZabbixUser) []metav1.Condition { return cr.Status.Conditions },
				wait.WithContext(ctx),
				wait.WithTimeout(5*time.Minute),
			); err != nil {
				t.Fatalf("User %s not ready: %s", simpleUser.Name, err)
			}
			zabbix, err := newZabbixAPIClient(ctx, t, cfg, zabbixB)
			if err != nil {
				t.Fatalf("Failed to create Zabbix client: %s", err)
			}
			zabbix.SetToken(string(tokenSecret.Data["test"]))
			_, err = zabbix.User().Get(ctx, gozabbix.UserGetParams{})
			if err != nil && strings.Contains(err.Error(), "Not authorized") {
				return ctx
			} else if err != nil {
				t.Fatalf("Failed to login to Zabbix: %s", err)
			}
			t.Fatalf("Successfully able to login to Zabbix: %s", err)
			return ctx
		})

	feature.Assess("Unlink User from ZabbixB and login should fail",
		func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
			client := cfg.Client()
			patchData := map[string]interface{}{
				"spec": map[string]interface{}{
					"zabbixInstanceSelector": map[string]interface{}{
						"matchLabels":      map[string]interface{}{"test": "true"},
						"matchExpressions": nil}}}
			patchDataBytes, err := json.Marshal(patchData)
			if err != nil {
				t.Fatalf("Failed to marshal patch data: %s", err)
			}
			if err := client.Resources().Patch(
				ctx,
				simpleUser,
				// JSON merge patch.
				k8s.Patch{PatchType: types.MergePatchType, Data: patchDataBytes},
			); err != nil {
				t.Fatalf("Failed to update user instance %s: %s", simpleUser.Name, err)
			}
			if err := waitForConditionReady(
				client.Resources(),
				&zabbixV1.ZabbixUser{ObjectMeta: metav1.ObjectMeta{
					Name: simpleUser.Name, Namespace: simpleUser.Namespace,
				}},
				func(cr *zabbixV1.ZabbixUser) []metav1.Condition { return cr.Status.Conditions },
				wait.WithContext(ctx),
				wait.WithTimeout(5*time.Minute),
			); err != nil {
				t.Fatalf("User %s not ready: %s", simpleUser.Name, err)
			}
			zabbix, err := newZabbixAPIClient(ctx, t, cfg, zabbixB)
			if err != nil {
				t.Fatalf("Failed to create Zabbix client: %s", err)
			}
			_, err = zabbix.User().Login(ctx, simpleUserName, userPassword)
			if err != nil && strings.Contains(err.Error(), "Incorrect user name or password or account is temporarily blocked") {
				return ctx
			} else if err != nil {
				t.Fatalf("Failed to login to Zabbix: %s", err)
			}
			t.Fatalf("Successfully able to login to Zabbix: %s", err)
			return ctx
		})

	feature.Assess("Delete User and login to ZabbixA should fail",
		func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
			deleteAndWait(ctx, t, cfg.Client().Resources(),
				simpleUser,
			)
			zabbix, err := newZabbixAPIClient(ctx, t, cfg, zabbixA)
			if err != nil {
				t.Fatalf("Failed to create Zabbix client: %s", err)
			}
			_, err = zabbix.User().Login(ctx, simpleUserName, userPassword)
			if err != nil && strings.Contains(err.Error(), "Incorrect user name or password or account is temporarily blocked") {
				return ctx
			} else if err != nil {
				t.Fatalf("Failed to login to Zabbix: %s", err)
			}
			t.Fatalf("Successfully able to login to Zabbix: %s", err)
			return ctx
		})

	feature.Teardown(func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
		// Reverse dependency order: dependents first, then what they reference,
		// Zabbix instances last.
		deleteAndWait(ctx, t, cfg.Client().Resources(),
			simpleUser,
			testGroup,
			adminRole,
			userSecret,
			zabbixA,
			zabbixB,
		)
		return ctx
	})

	testEnv.Test(t, feature.Feature())
}
