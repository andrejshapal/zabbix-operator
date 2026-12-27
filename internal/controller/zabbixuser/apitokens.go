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
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixobject"
)

const (
	// apiTokenSecretSuffix is appended to the ZabbixUser name to name its API token Secret.
	apiTokenSecretSuffix = "-api-tokens"
	// apiTokenIDsAnnotation records the Zabbix token ID of every value in the Secret, so that
	// tokens recreated in Zabbix are regenerated.
	apiTokenIDsAnnotation = "zabbix.swisscom.com/api-token-ids"
	apiTokenInstanceUID   = "zabbix.swisscom.com/api-token-instance-uid"
	// apiTokenPendingAnnotation lists the tokens that are being regenerated. Setting it before
	// token.generate guarantees a conditional write, so a stale cached Secret aborts the
	// regeneration instead of invalidating tokens that were just stored.
	apiTokenPendingAnnotation = "zabbix.swisscom.com/api-tokens-pending"

	tokenIDField = "tokenid"
)

// tokenKind describes the Zabbix token API.
var tokenKind = zabbixobject.Kind{
	Method: "token", Description: "API token", IDField: tokenIDField, NameField: zabbixobject.NameProperty,
}

// errForeignSecret reports that the API token Secret name is taken by a Secret that is not
// controlled by the ZabbixUser.
var errForeignSecret = errors.New("not controlled by the ZabbixUser")

// apiTokenSecretName returns the name of the Secret with the API tokens of user.
func apiTokenSecretName(instanceName string, user *zabbixv1.ZabbixUser) string {
	name := instanceName + "-" + user.Name + apiTokenSecretSuffix
	if len(name) <= 253 {
		return name
	}
	return fmt.Sprintf("zabbix-%x%s", sha256.Sum256([]byte(instanceName+"\x00"+user.Name)), apiTokenSecretSuffix)
}

// reconcileAPITokens makes the API tokens of the Zabbix user match spec.apiTokens and stores
// the generated tokens in the Secret in the namespace of the instance.
func reconcileAPITokens(ctx context.Context, c *zabbixobject.Context, user *zabbixv1.ZabbixUser, userID string) error {
	secret, err := getAPITokenSecret(ctx, c, user)
	if err != nil {
		return err
	}
	ids, err := ensureAPITokens(ctx, c, user, userID)
	if err != nil {
		return err
	}
	return writeAPITokenSecret(ctx, c, user, secret, ids)
}

func getAPITokens(ctx context.Context, c *zabbixobject.Context, userID string) (map[string]zabbixobject.Object, map[string]bool, error) {
	var current []zabbixobject.Object
	if err := c.Caller.Call(ctx, "token.get", map[string]any{
		zabbixobject.OutputProperty: zabbixobject.Extend, "userids": []string{userID},
	}, &current); err != nil {
		return nil, nil, fmt.Errorf("get API tokens of user %q: %w", userID, err)
	}
	if current == nil {
		return nil, nil, errors.New("token.get returned null instead of an array")
	}
	byName := make(map[string]zabbixobject.Object, len(current))
	known := make(map[string]bool, len(current))
	for _, token := range current {
		owner, _ := token[zabbixobject.UserIDProperty].(string)
		if owner == "" {
			return nil, nil, errors.New("token.get returned a token without a user ID")
		}
		if owner != userID {
			continue
		}
		name, _ := token[zabbixobject.NameProperty].(string)
		id, _ := token[tokenIDField].(string)
		if name == "" || byName[name] != nil || !validTokenID(id) || known[id] {
			return nil, nil, errors.New("token.get returned an invalid or duplicate token name or ID")
		}
		byName[name] = token
		known[id] = true
	}
	return byName, known, nil
}

func pruneAPITokens(ctx context.Context, c *zabbixobject.Context, user *zabbixv1.ZabbixUser, userID string,
	byName map[string]zabbixobject.Object,
) error {
	wanted := make(map[string]bool, len(user.Spec.APITokens))
	for _, token := range user.Spec.APITokens {
		if token.Name == "" || wanted[token.Name] {
			return fmt.Errorf("empty or duplicate API token name %q", token.Name)
		}
		wanted[token.Name] = true
	}
	var stale []string
	for _, name := range slices.Sorted(maps.Keys(byName)) {
		if !wanted[name] {
			stale = append(stale, zabbixobject.String(byName[name][tokenIDField]))
		}
	}
	if len(stale) > 0 {
		var result any
		if err := c.Caller.Call(ctx, "token.delete", stale, &result); err != nil {
			return fmt.Errorf("delete API tokens %v: %w", stale, err)
		}
		logf.FromContext(ctx).Info("Deleted Zabbix API tokens", zabbixobject.UserIDProperty, userID, "tokenids", stale)
	}
	return nil
}

// ensureAPITokens creates, updates and deletes the tokens of the user in Zabbix and returns the
// token IDs by name.
func ensureAPITokens(ctx context.Context, c *zabbixobject.Context, user *zabbixv1.ZabbixUser, userID string) (map[string]string, error) {
	log := logf.FromContext(ctx)
	byName, known, err := getAPITokens(ctx, c, userID)
	if err != nil {
		return nil, err
	}
	if err := pruneAPITokens(ctx, c, user, userID, byName); err != nil {
		return nil, err
	}
	ids := make(map[string]string, len(user.Spec.APITokens))
	var creates, updates []zabbixobject.Object
	var createNames []string
	updateIDs := make(map[string]bool)
	for _, token := range user.Spec.APITokens {
		params := desiredAPIToken(token)
		existing, ok := byName[token.Name]
		if !ok {
			params[zabbixobject.UserIDProperty] = userID
			creates = append(creates, params)
			createNames = append(createNames, token.Name)
			continue
		}
		id := zabbixobject.String(existing[tokenIDField])
		ids[token.Name] = id
		changed := zabbixobject.Diff(params, existing)
		if len(changed) == 0 {
			continue
		}
		params[tokenIDField] = id
		updates = append(updates, params)
		updateIDs[id] = true
	}
	if len(creates) > 0 {
		created, err := writeTokenBatch(ctx, c, "token.create", creates)
		if err != nil {
			return nil, err
		}
		// Zabbix returns created IDs in request order, not in Secret key order.
		for i, id := range created {
			if known[id] {
				return nil, errors.New("token.create returned an existing token ID")
			}
			ids[createNames[i]] = id
		}
		log.Info("Created Zabbix API tokens", zabbixobject.UserIDProperty, userID, "tokenids", created)
	}
	if len(updates) > 0 {
		updated, err := writeTokenBatch(ctx, c, "token.update", updates)
		if err != nil {
			return nil, err
		}
		for _, id := range updated {
			if !updateIDs[id] {
				return nil, errors.New("token.update returned an unexpected token ID")
			}
		}
		log.Info("Updated Zabbix API tokens", zabbixobject.UserIDProperty, userID, "tokenids", updated)
	}
	return ids, nil
}

func validTokenID(id string) bool {
	n, err := strconv.ParseUint(id, 10, 64)
	return err == nil && n != 0 && id[0] != '0'
}

func writeTokenBatch(ctx context.Context, c *zabbixobject.Context, method string, params []zabbixobject.Object) ([]string, error) {
	var result struct {
		TokenIDs []string `json:"tokenids"`
	}
	if err := c.Caller.Call(ctx, method, params, &result); err != nil {
		return nil, fmt.Errorf("%s for %d API tokens: %w", method, len(params), err)
	}
	if len(result.TokenIDs) != len(params) {
		return nil, fmt.Errorf("%s returned %d IDs, expected %d", method, len(result.TokenIDs), len(params))
	}
	seen := make(map[string]bool, len(params))
	for _, id := range result.TokenIDs {
		if !validTokenID(id) || seen[id] {
			return nil, fmt.Errorf("%s returned an invalid or duplicate token ID", method)
		}
		seen[id] = true
	}
	return result.TokenIDs, nil
}

func desiredAPIToken(token zabbixv1.ZabbixUserAPIToken) zabbixobject.Object {
	expiresAt := int64(0)
	if token.ExpiresAt != nil {
		expiresAt = token.ExpiresAt.Unix()
	}
	return zabbixobject.Object{
		zabbixobject.NameProperty:        token.Name,
		zabbixobject.DescriptionProperty: token.Description,
		zabbixobject.StatusProperty:      zabbixobject.Status(token.Status, zabbixv1.ZabbixAccessEnabled),
		"expires_at":                     expiresAt,
	}
}

// getAPITokenSecret returns the API token Secret of user in the instance namespace, or nil when
// it does not exist. A Secret with that name that is not controlled by user is an error.
func getAPITokenSecret(ctx context.Context, c *zabbixobject.Context, user *zabbixv1.ZabbixUser) (*corev1.Secret, error) {
	secret := &corev1.Secret{}
	key := client.ObjectKey{Namespace: c.Resolver.Instance.Namespace, Name: apiTokenSecretName(c.Resolver.Instance.Name, user)}
	if err := c.Reader.Get(ctx, key, secret); err != nil {
		if apierrors.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("get Secret %s: %w", key, err)
	}
	if owner := metav1.GetControllerOf(secret); owner == nil || owner.UID != user.UID {
		return nil, fmt.Errorf("secret %s already exists and is %w %q", key, errForeignSecret, user.Name)
	}
	return secret, nil
}

// writeAPITokenSecret stores a token for every entry of ids and removes the values of other
// tokens. Tokens are regenerated when their value is missing or was generated for another ID.
func writeAPITokenSecret(
	ctx context.Context, c *zabbixobject.Context, user *zabbixv1.ZabbixUser, secret *corev1.Secret, ids map[string]string,
) error {
	if len(ids) == 0 {
		return deleteAPITokenSecret(ctx, c, secret)
	}
	if secret == nil {
		secret = &corev1.Secret{ObjectMeta: metav1.ObjectMeta{
			Name: apiTokenSecretName(c.Resolver.Instance.Name, user), Namespace: c.Resolver.Instance.Namespace,
		}}
	}
	data := map[string][]byte{}
	recorded := map[string]string{}
	uid := string(c.Resolver.Instance.UID)
	oldUID := secret.Annotations[apiTokenInstanceUID]
	if value := secret.Annotations[apiTokenIDsAnnotation]; value != "" && (oldUID == "" || oldUID == uid) {
		_ = json.Unmarshal([]byte(value), &recorded)
	}
	var regenerate []string
	for _, name := range slices.Sorted(maps.Keys(ids)) {
		if value := secret.Data[name]; len(value) > 0 && recorded[name] == ids[name] {
			data[name] = value
			continue
		}
		regenerate = append(regenerate, name)
	}
	kept := map[string]string{}
	for name := range data {
		kept[name] = ids[name]
	}

	if len(regenerate) > 0 {
		if err := saveAPITokenSecret(ctx, c, user, secret, data, kept, regenerate); err != nil {
			return err
		}
		tokenIDs := make([]string, 0, len(regenerate))
		for _, name := range regenerate {
			tokenIDs = append(tokenIDs, ids[name])
		}
		var generated []struct {
			TokenID string `json:"tokenid"`
			Token   string `json:"token"`
		}
		if err := c.Caller.Call(ctx, "token.generate", tokenIDs, &generated); err != nil {
			return fmt.Errorf("generate API tokens %v: %w", tokenIDs, err)
		}
		values := make(map[string]string, len(generated))
		for _, token := range generated {
			values[token.TokenID] = token.Token
		}
		for _, name := range regenerate {
			value := values[ids[name]]
			if value == "" {
				return fmt.Errorf("generate API token %q returned no token", name)
			}
			data[name] = []byte(value)
			kept[name] = ids[name]
		}
		logf.FromContext(ctx).Info("Generated Zabbix API tokens", "names", regenerate)
	} else if maps.EqualFunc(data, secret.Data, slices.Equal) &&
		oldUID == uid &&
		secret.Annotations[apiTokenIDsAnnotation] == encodeIDs(kept) &&
		secret.Annotations[apiTokenPendingAnnotation] == "" {
		return nil
	}
	return saveAPITokenSecret(ctx, c, user, secret, data, kept, nil)
}

// saveAPITokenSecret creates or updates the Secret with data, the recorded token IDs and the
// pending tokens.
func saveAPITokenSecret(
	ctx context.Context, c *zabbixobject.Context, user *zabbixv1.ZabbixUser, secret *corev1.Secret,
	data map[string][]byte, ids map[string]string, pending []string,
) error {
	if secret.Annotations == nil {
		secret.Annotations = map[string]string{}
	}
	secret.Annotations[apiTokenIDsAnnotation] = encodeIDs(ids)
	secret.Annotations[apiTokenInstanceUID] = string(c.Resolver.Instance.UID)
	if len(pending) > 0 {
		secret.Annotations[apiTokenPendingAnnotation] = strings.Join(pending, ",")
	} else {
		delete(secret.Annotations, apiTokenPendingAnnotation)
	}
	if secret.Labels == nil {
		secret.Labels = map[string]string{}
	}
	secret.Labels["app.kubernetes.io/managed-by"] = "zabbix-operator"
	secret.Type = corev1.SecretTypeOpaque
	secret.Data = maps.Clone(data)
	if err := controllerutil.SetControllerReference(user, secret, c.Client.Scheme()); err != nil {
		return err
	}
	if secret.ResourceVersion == "" {
		if err := c.Client.Create(ctx, secret); err != nil {
			return fmt.Errorf("create Secret %s/%s: %w", secret.Namespace, secret.Name, err)
		}
		return nil
	}
	if err := c.Client.Update(ctx, secret); err != nil {
		return fmt.Errorf("update Secret %s/%s: %w", secret.Namespace, secret.Name, err)
	}
	return nil
}

func deleteAPITokenSecret(ctx context.Context, c *zabbixobject.Context, secret *corev1.Secret) error {
	if secret == nil {
		return nil
	}
	if err := c.Client.Delete(ctx, secret); client.IgnoreNotFound(err) != nil {
		return fmt.Errorf("delete Secret %s/%s: %w", secret.Namespace, secret.Name, err)
	}
	logf.FromContext(ctx).Info("Deleted Secret", "namespace", secret.Namespace, "name", secret.Name)
	return nil
}

// cleanupAPITokens deletes the API token Secret after the user was deleted from the instance.
// Zabbix deletes the tokens with the user.
func cleanupAPITokens(ctx context.Context, c *zabbixobject.Context, user *zabbixv1.ZabbixUser) error {
	secret, err := getAPITokenSecret(ctx, c, user)
	if errors.Is(err, errForeignSecret) {
		// Leave Secrets of other owners untouched.
		return nil
	}
	if err != nil {
		return err
	}
	return deleteAPITokenSecret(ctx, c, secret)
}

func encodeIDs(ids map[string]string) string {
	encoded, _ := json.Marshal(ids)
	return string(encoded)
}
