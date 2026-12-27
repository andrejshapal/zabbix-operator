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

package zabbixuser

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixobject"
	fz "github.com/andrejshapal/zabbix-operator/internal/controller/zabbixobject/fakezabbix"
)

const (
	tokenCI         = "ci"
	tokenMonitoring = "monitoring"
	tokenCreate     = "token.create"
	tokenUpdate     = "token.update"
	tokenGenerate   = "token.generate"
)

var expiresAt = metav1.NewTime(time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC))

func tokenUser(tokens ...zabbixv1.ZabbixUserAPIToken) *zabbixv1.ZabbixUser {
	return testUser(func(u *zabbixv1.ZabbixUser) {
		u.UID = types.UID("alice-uid")
		u.Spec.APITokens = tokens
	})
}

func defaultTokens() []zabbixv1.ZabbixUserAPIToken {
	return []zabbixv1.ZabbixUserAPIToken{
		{Name: tokenCI, Description: "CI pipelines", ExpiresAt: &expiresAt},
		{Name: tokenMonitoring, Status: zabbixv1.ZabbixAccessDisabled},
	}
}

// setupTokens returns a fake Zabbix that generates a new value on every token.generate call.
func setupTokens(t *testing.T, objects ...client.Object) (*fz.Server, *ZabbixUserReconciler) {
	t.Helper()
	server, reconciler := setup(t, objects...)
	generation := 0
	server.Methods = map[string]func(params any) (any, error){
		tokenGenerate: func(params any) (any, error) {
			generation++
			ids := params.([]any)
			result := make([]map[string]any, 0, len(ids))
			for _, id := range ids {
				result = append(result, map[string]any{"tokenid": id, "token": fmt.Sprintf("token-%v-%d", id, generation)})
			}
			return result, nil
		},
	}
	return server, reconciler
}

func tokenSecret(t *testing.T, kubeClient client.Client) *corev1.Secret {
	t.Helper()
	secret := &corev1.Secret{}
	key := client.ObjectKey{Namespace: fz.InstanceNamespace, Name: fz.InstanceName + "-" + fz.ResourceName + apiTokenSecretSuffix}
	if err := kubeClient.Get(context.Background(), key, secret); err != nil {
		if apierrors.IsNotFound(err) {
			return nil
		}
		t.Fatal(err)
	}
	return secret
}

func tokensByName(server *fz.Server) map[string]zabbixobject.Object {
	tokens := map[string]zabbixobject.Object{}
	for _, token := range server.Objects("token") {
		tokens[zabbixobject.String(token["name"])] = token
	}
	return tokens
}

func updateUser(t *testing.T, kubeClient client.Client, mutate func(*zabbixv1.ZabbixUser)) {
	t.Helper()
	user := fz.Get(t, kubeClient, &zabbixv1.ZabbixUser{})
	mutate(user)
	if err := kubeClient.Update(context.Background(), user); err != nil {
		t.Fatal(err)
	}
}

func mustReconcile(t *testing.T, reconciler *ZabbixUserReconciler) {
	t.Helper()
	if err := fz.Reconcile(t, reconciler); err != nil {
		t.Fatal(err)
	}
	if user := fz.Get(t, reconciler.Client, &zabbixv1.ZabbixUser{}); !fz.Target(t, user).Ready {
		t.Fatalf("user is not ready: %+v", fz.Target(t, user))
	}
}

func TestReconcileUserAPITokens(t *testing.T) {
	server, reconciler := setupTokens(t, append(dependencies(), tokenUser(defaultTokens()...))...)
	mustReconcile(t, reconciler)

	tokens := tokensByName(server)
	userID := zabbixobject.String(server.Objects("user")[0]["userid"])
	ci, monitoring := tokens[tokenCI], tokens[tokenMonitoring]
	if len(tokens) != 2 || ci["userid"] != userID || ci["description"] != "CI pipelines" || ci["status"] != "0" ||
		ci["expires_at"] != "1893456000" || monitoring["status"] != "1" || monitoring["expires_at"] != "0" {
		t.Fatalf("unexpected tokens %v", tokens)
	}
	secret := tokenSecret(t, reconciler.Client)
	if secret == nil || len(secret.Data) != 2 || metav1.GetControllerOf(secret).UID != "alice-uid" {
		t.Fatalf("unexpected Secret %+v", secret)
	}
	ciValue := fmt.Sprintf("token-%s-1", ci["tokenid"])
	monitoringValue := fmt.Sprintf("token-%s-1", monitoring["tokenid"])
	if string(secret.Data[tokenCI]) != ciValue || string(secret.Data[tokenMonitoring]) != monitoringValue {
		t.Fatalf("unexpected Secret data %v", secret.Data)
	}

	writes := server.Writes()
	mustReconcile(t, reconciler)
	if server.Writes() != writes || len(server.Calls(tokenGenerate)) != 1 {
		t.Fatal("unchanged tokens were written or regenerated")
	}

	// Tokens of the user that are not in the spec are deleted.
	server.Add("token", zabbixobject.Object{"name": "manual", "userid": userID})
	// Deleting a key from the Secret regenerates that token only.
	delete(secret.Data, tokenCI)
	if err := reconciler.Update(context.Background(), secret); err != nil {
		t.Fatal(err)
	}
	mustReconcile(t, reconciler)
	secret = tokenSecret(t, reconciler.Client)
	if _, ok := tokensByName(server)["manual"]; ok {
		t.Fatal("unmanaged token was not deleted")
	}
	if string(secret.Data[tokenCI]) != fmt.Sprintf("token-%s-2", ci["tokenid"]) ||
		string(secret.Data[tokenMonitoring]) != monitoringValue {
		t.Fatalf("unexpected Secret data after regeneration %v", secret.Data)
	}
	if secret.Annotations[apiTokenPendingAnnotation] != "" {
		t.Fatal("pending annotation was not removed")
	}

	// A token recreated in Zabbix gets a new value.
	if err := server.Call(context.Background(), "token.delete", []string{zabbixobject.String(monitoring["tokenid"])}, new(any)); err != nil {
		t.Fatal(err)
	}
	mustReconcile(t, reconciler)
	monitoring = tokensByName(server)[tokenMonitoring]
	secret = tokenSecret(t, reconciler.Client)
	if string(secret.Data[tokenMonitoring]) != fmt.Sprintf("token-%s-3", monitoring["tokenid"]) {
		t.Fatalf("recreated token was not regenerated: %v", secret.Data)
	}

	// Removed tokens are deleted from Zabbix and the Secret; changed tokens are updated.
	updateUser(t, reconciler.Client, func(u *zabbixv1.ZabbixUser) {
		u.Spec.APITokens = []zabbixv1.ZabbixUserAPIToken{{Name: tokenCI, Status: zabbixv1.ZabbixAccessDisabled}}
	})
	mustReconcile(t, reconciler)
	tokens = tokensByName(server)
	secret = tokenSecret(t, reconciler.Client)
	if len(tokens) != 1 || tokens[tokenCI]["status"] != "1" || tokens[tokenCI]["expires_at"] != "0" {
		t.Fatalf("unexpected tokens %v", tokens)
	}
	if keys := secretKeys(secret); !slices.Equal(keys, []string{tokenCI}) {
		t.Fatalf("Secret keys = %v, want [%s]", keys, tokenCI)
	}

	updateUser(t, reconciler.Client, func(u *zabbixv1.ZabbixUser) { u.Spec.APITokens = nil })
	mustReconcile(t, reconciler)
	if len(server.Objects("token")) != 0 || tokenSecret(t, reconciler.Client) != nil {
		t.Fatal("tokens or Secret were not deleted")
	}
}

func TestAPITokenMixedBatches(t *testing.T) {
	const unchanged = "unchanged"
	initial := append(defaultTokens(), zabbixv1.ZabbixUserAPIToken{Name: unchanged})
	server, r := setupTokens(t, append(dependencies(), tokenUser(initial...))...)
	mustReconcile(t, r)
	before := tokenSecret(t, r.Client)
	updateUser(t, r.Client, func(u *zabbixv1.ZabbixUser) {
		u.Spec.APITokens = []zabbixv1.ZabbixUserAPIToken{
			{Name: "zulu"}, {Name: tokenMonitoring}, {Name: unchanged}, {Name: tokenCI}, {Name: "alpha"},
		}
	})
	mustReconcile(t, r)
	for method, sizes := range map[string][]int{
		tokenCreate: {3, 2}, tokenUpdate: {2}, tokenGenerate: {3, 2},
	} {
		got := make([]int, 0, len(sizes))
		for _, call := range server.Calls(method) {
			got = append(got, len(call.Params.([]any)))
		}
		if !slices.Equal(got, sizes) {
			t.Fatalf("%s batch sizes = %v, want %v", method, got, sizes)
		}
	}
	after := tokenSecret(t, r.Client)
	tokens := tokensByName(server)
	for _, name := range []string{"zulu", "alpha", tokenCI, tokenMonitoring, unchanged} {
		want := string(before.Data[name])
		if want == "" {
			want = fmt.Sprintf("token-%s-2", tokens[name][tokenIDField])
		}
		if string(after.Data[name]) != want {
			t.Fatalf("wrong Secret value for %q", name)
		}
	}
	writes := server.Writes()
	updateUser(t, r.Client, func(u *zabbixv1.ZabbixUser) { slices.Reverse(u.Spec.APITokens) })
	mustReconcile(t, r)
	if server.Writes() != writes || len(server.Calls(tokenGenerate)) != 2 ||
		tokenSecret(t, r.Client).ResourceVersion != after.ResourceVersion {
		t.Fatal("reordering the spec caused a write or regeneration")
	}
}

func TestAPITokenMalformedBatches(t *testing.T) {
	for _, method := range []string{tokenCreate, tokenUpdate} {
		for name, ids := range map[string][]string{
			"missing": nil, "short": {"41"}, "long": {"41", "42", "43"},
			"empty": {"41", ""}, "duplicate": {"41", "41"}, "invalid": {"41", "bad"},
			"unexpected": {"41", "42"},
		} {
			t.Run(method+"/"+name, func(t *testing.T) {
				server, r := setupTokens(t, append(dependencies(), tokenUser(defaultTokens()...))...)
				if method == tokenUpdate {
					mustReconcile(t, r)
					first := zabbixobject.String(tokensByName(server)[tokenCI][tokenIDField])
					for i, id := range ids {
						if id == "41" {
							ids[i] = first
						}
					}
					updateUser(t, r.Client, func(u *zabbixv1.ZabbixUser) {
						for i := range u.Spec.APITokens {
							u.Spec.APITokens[i].Description = "changed"
						}
					})
				} else if name == "unexpected" {
					mustReconcile(t, r)
					ids = []string{"41", zabbixobject.String(tokensByName(server)[tokenCI][tokenIDField])}
					updateUser(t, r.Client, func(u *zabbixv1.ZabbixUser) {
						u.Spec.APITokens = append(u.Spec.APITokens, zabbixv1.ZabbixUserAPIToken{Name: "one"},
							zabbixv1.ZabbixUserAPIToken{Name: "two"})
					})
				}
				before := tokenSecret(t, r.Client)
				generated := len(server.Calls(tokenGenerate))
				server.Methods[method] = func(any) (any, error) {
					return map[string]any{"tokenids": ids}, nil
				}
				if err := fz.Reconcile(t, r); err == nil || !strings.Contains(err.Error(), method) {
					t.Fatalf("expected %s error, got %v", method, err)
				}
				after := tokenSecret(t, r.Client)
				if len(server.Calls(tokenGenerate)) != generated || (before == nil) != (after == nil) ||
					before != nil && before.ResourceVersion != after.ResourceVersion {
					t.Fatal("malformed response caused generation or a Secret write")
				}
			})
		}
	}
}

func secretKeys(secret *corev1.Secret) []string {
	keys := make([]string, 0, len(secret.Data))
	for key := range secret.Data {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

func TestInstanceTokenSecretNames(t *testing.T) {
	user := tokenUser()
	for _, name := range []string{"alice", strings.Repeat("a", 242)} {
		user.Name = name
		a, b := apiTokenSecretName("production", user), apiTokenSecretName("development", user)
		if a == b || len(a) > 253 || len(b) > 253 {
			t.Fatalf("invalid instance Secret names: %q, %q", a, b)
		}
	}
}

func TestReconcileTokensAfterInstanceRemoval(t *testing.T) {
	_, r := setupTokens(t, append(dependencies(), tokenUser(defaultTokens()...))...)
	mustReconcile(t, r)
	if tokenSecret(t, r.Client) == nil {
		t.Fatal("missing initial Secret")
	}
	instance := &zabbixv1.ZabbixInstance{ObjectMeta: metav1.ObjectMeta{Name: fz.InstanceName, Namespace: fz.InstanceNamespace}}
	if err := r.Delete(t.Context(), instance); err != nil {
		t.Fatal(err)
	}
	if err := fz.Reconcile(t, r); err != nil {
		t.Fatal(err)
	}
	if tokenSecret(t, r.Client) != nil {
		t.Fatal("token Secret outlived its instance")
	}
}

func TestReconcileUserAPITokensDeletesSecret(t *testing.T) {
	server, reconciler := setupTokens(t, append(dependencies(), tokenUser(defaultTokens()...))...)
	mustReconcile(t, reconciler)
	if tokenSecret(t, reconciler.Client) == nil {
		t.Fatal("Secret was not created")
	}
	fz.Delete(t, reconciler.Client, reconciler, &zabbixv1.ZabbixUser{})
	if len(server.Objects("user")) != 0 || tokenSecret(t, reconciler.Client) != nil {
		t.Fatal("user or Secret was not deleted")
	}
}

func TestReconcileUserAPITokensForeignSecret(t *testing.T) {
	foreign := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{
		Name: fz.InstanceName + "-" + fz.ResourceName + apiTokenSecretSuffix, Namespace: fz.InstanceNamespace,
	}, Data: map[string][]byte{tokenCI: []byte("keep")}}
	server, reconciler := setupTokens(t, append(dependencies(), tokenUser(defaultTokens()...), foreign)...)
	if err := fz.Reconcile(t, reconciler); err == nil {
		t.Fatal("expected an error for a Secret of another owner")
	}
	if len(server.Calls(tokenGenerate)) != 0 || len(server.Objects("token")) != 0 {
		t.Fatal("tokens were created for a Secret of another owner")
	}
	if secret := tokenSecret(t, reconciler.Client); string(secret.Data[tokenCI]) != "keep" {
		t.Fatal("Secret of another owner was modified")
	}
}
