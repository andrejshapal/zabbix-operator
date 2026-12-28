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
	"encoding/base64"
	"errors"
	"fmt"

	"github.com/Deepreo/gozabbix"
	"github.com/andrejshapal/zabbix-operator/internal/zabbixapi"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
)

const (
	zabbixAdminDefaultUser  = "Admin"
	zabbixAdminDefaultPass  = "zabbix"
	zabbixOperatorUsername  = "zabbix-operator"
	zabbixOperatorTokenName = "zabbix-operator"
	roleIDField             = "roleid"
	userGroupIDField        = "usrgrpid"
)

type zabbixAPICaller interface {
	Call(ctx context.Context, method string, params, out any) error
}

func checkZabbixAPIReady(ctx context.Context, api zabbixAPICaller) (string, error) {
	var version string
	if err := api.Call(ctx, "apiinfo.version", []any{}, &version); err != nil {
		return "", fmt.Errorf("check Zabbix API readiness with apiinfo.version: %w", err)
	}
	if version == "" {
		return "", errors.New("check Zabbix API readiness: apiinfo.version returned an empty version")
	}
	return version, nil
}

func (r *ZabbixInstanceReconciler) ensureOperatorSecret(
	ctx context.Context,
	instance *zabbixv1.ZabbixInstance,
) (*corev1.Secret, error) {
	key := client.ObjectKey{Namespace: instance.Namespace, Name: zabbixapi.OperatorSecretName(instance.Name)}
	secret := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: key.Name, Namespace: key.Namespace}}
	_, err := controllerutil.CreateOrUpdate(ctx, r.Client, secret, func() error {
		if secret.Data == nil {
			secret.Data = make(map[string][]byte)
		}
		if len(secret.Data[zabbixapi.OperatorUsernameKey]) == 0 {
			secret.Data[zabbixapi.OperatorUsernameKey] = []byte(zabbixOperatorUsername)
		}
		if len(secret.Data[zabbixapi.OperatorConfiguredKey]) == 0 {
			secret.Data[zabbixapi.OperatorConfiguredKey] = []byte("false")
		}
		secret.Type = corev1.SecretTypeOpaque
		return controllerutil.SetControllerReference(instance, secret, r.Scheme)
	})
	if err != nil {
		return nil, fmt.Errorf("reconcile Zabbix API credentials Secret %s: %w", key, err)
	}
	if err := r.Get(ctx, key, secret); err != nil {
		return nil, fmt.Errorf("get Zabbix API credentials Secret %s: %w", key, err)
	}
	return secret, nil
}

func (r *ZabbixInstanceReconciler) initializeOperatorUser(
	ctx context.Context,
	instance *zabbixv1.ZabbixInstance,
	secret *corev1.Secret,
) (resultErr error) {
	apiURL := zabbixapi.URL(instance)
	api, err := zabbixapi.NewClient(apiURL)
	if err != nil {
		return fmt.Errorf("create Zabbix API client: %w", err)
	}
	if _, err := checkZabbixAPIReady(ctx, api); err != nil {
		return err
	}
	username := string(secret.Data[zabbixapi.OperatorUsernameKey])
	if username != zabbixOperatorUsername {
		return fmt.Errorf("zabbix API credentials Secret %s has an unexpected operator username", client.ObjectKeyFromObject(secret))
	}

	if string(secret.Data[zabbixapi.OperatorConfiguredKey]) == "true" {
		token := string(secret.Data[zabbixapi.OperatorAPITokenKey])
		if token == "" {
			return fmt.Errorf("zabbix API credentials Secret %s is marked configured but has no API token", client.ObjectKeyFromObject(secret))
		}
		return verifyOperatorAPIToken(ctx, apiURL, token, string(secret.Data[zabbixapi.OperatorUserIDKey]))
	}

	// TODO: the bootstrap relies on the image default Admin password, which stays unchanged afterwards.
	if _, err := api.User().Login(ctx, zabbixAdminDefaultUser, zabbixAdminDefaultPass); err != nil {
		return fmt.Errorf("authenticate to Zabbix API with the initial Admin credentials to bootstrap the operator user: %w", err)
	}
	defer func() {
		if err := api.User().Logout(ctx); err != nil {
			resultErr = errors.Join(resultErr, fmt.Errorf("close initial Zabbix Admin API session: %w", err))
		}
	}()

	userID, err := ensureOperatorUser(ctx, api, username)
	if err != nil {
		return err
	}
	if string(secret.Data[zabbixapi.OperatorUserIDKey]) != userID {
		secret.Data[zabbixapi.OperatorUserIDKey] = []byte(userID)
		if err := r.Update(ctx, secret); err != nil {
			return fmt.Errorf("store Zabbix operator user ID in Secret: %w", err)
		}
	}

	tokenID := string(secret.Data[zabbixapi.OperatorTokenIDKey])
	if tokenID == "" {
		if tokenID, err = ensureOperatorTokenID(ctx, api, userID); err != nil {
			return err
		}
		secret.Data[zabbixapi.OperatorTokenIDKey] = []byte(tokenID)
		if err := r.Update(ctx, secret); err != nil {
			return fmt.Errorf("store Zabbix operator API token ID in Secret: %w", err)
		}
	}

	var generated []struct {
		TokenID string `json:"tokenid"`
		Token   string `json:"token"`
	}
	if err := api.Call(ctx, "token.generate", []string{tokenID}, &generated); err != nil {
		return fmt.Errorf("generate Zabbix operator API token: %w", err)
	}
	if len(generated) != 1 || generated[0].TokenID != tokenID || generated[0].Token == "" {
		return errors.New("generate Zabbix operator API token returned an unexpected result")
	}
	secret.Data[zabbixapi.OperatorAPITokenKey] = []byte(generated[0].Token)
	if err := r.Update(ctx, secret); err != nil {
		return fmt.Errorf("store Zabbix operator API token in Secret: %w", err)
	}
	if err := verifyOperatorAPIToken(ctx, apiURL, generated[0].Token, userID); err != nil {
		return err
	}
	secret.Data[zabbixapi.OperatorConfiguredKey] = []byte("true")
	if err := r.Update(ctx, secret); err != nil {
		return fmt.Errorf("mark Zabbix operator API credentials as initialized: %w", err)
	}
	return nil
}

// ensureOperatorUser makes sure the operator user exists with the same role and groups as Admin
// and returns its user ID.
// passwordPolicySuffix makes the generated operator password satisfy every Zabbix password
// policy rule (mixed case, digits and special characters).
const passwordPolicySuffix = "Aa1!"

func ensureOperatorUser(ctx context.Context, api *gozabbix.Client, username string) (string, error) {
	adminUsers, err := api.User().Get(ctx, gozabbix.UserGetParams{
		GetParams: gozabbix.GetParams{
			Output: []string{operatorUserIDField, roleIDField},
			Filter: map[string]any{"username": []string{zabbixAdminDefaultUser}},
		},
		SelectUsrGrps: []string{userGroupIDField},
	})
	if err != nil {
		return "", fmt.Errorf("get Zabbix Admin role and groups: %w", err)
	}
	if len(adminUsers) != 1 || adminUsers[0].UserID == "" || adminUsers[0].RoleID == "" || len(adminUsers[0].UserGroups) == 0 {
		return "", fmt.Errorf("expected Zabbix Admin user with a role and at least one group, found %d valid users", len(adminUsers))
	}
	admin := adminUsers[0]

	operatorUsers, err := api.User().Get(ctx, gozabbix.UserGetParams{
		GetParams: gozabbix.GetParams{
			Output: []string{operatorUserIDField, roleIDField},
			Filter: map[string]any{"username": []string{username}},
		},
		SelectUsrGrps: []string{userGroupIDField},
	})
	if err != nil {
		return "", fmt.Errorf("find Zabbix operator user: %w", err)
	}
	switch len(operatorUsers) {
	case 0:
		passwordBytes := make([]byte, 32)
		if _, err := rand.Read(passwordBytes); err != nil {
			return "", fmt.Errorf("generate Zabbix operator user password: %w", err)
		}
		userIDs, err := api.User().Create(ctx, gozabbix.User{
			Username:   username,
			Passwd:     base64.RawURLEncoding.EncodeToString(passwordBytes) + passwordPolicySuffix,
			RoleID:     admin.RoleID,
			UserGroups: admin.UserGroups,
		})
		if err != nil {
			return "", fmt.Errorf("create Zabbix operator user: %w", err)
		}
		if len(userIDs) != 1 || userIDs[0] == "" {
			return "", fmt.Errorf("create Zabbix operator user returned %d IDs, expected one", len(userIDs))
		}
		return userIDs[0], nil
	case 1:
		operator := operatorUsers[0]
		if operator.UserID == "" {
			return "", errors.New("zabbix operator user has no user ID")
		}
		if operator.RoleID != admin.RoleID || !sameUserGroups(operator.UserGroups, admin.UserGroups) {
			if _, err := api.User().Update(ctx, gozabbix.User{
				UserID: operator.UserID, RoleID: admin.RoleID, UserGroups: admin.UserGroups,
			}); err != nil {
				return "", fmt.Errorf("align Zabbix operator user permissions with Admin: %w", err)
			}
		}
		return operator.UserID, nil
	default:
		return "", fmt.Errorf("expected at most one Zabbix operator user, found %d", len(operatorUsers))
	}
}

// ensureOperatorTokenID returns the ID of the operator API token, creating the token if needed.
func ensureOperatorTokenID(ctx context.Context, api *gozabbix.Client, userID string) (string, error) {
	var tokens []struct {
		TokenID string `json:"tokenid"`
		Name    string `json:"name"`
	}
	if err := api.Call(ctx, "token.get", map[string]any{
		"output":  []string{"tokenid", "name"},
		"userids": []string{userID},
	}, &tokens); err != nil {
		return "", fmt.Errorf("find existing Zabbix operator API token: %w", err)
	}
	tokenID := ""
	for _, token := range tokens {
		if token.Name != zabbixOperatorTokenName {
			continue
		}
		if tokenID != "" {
			return "", fmt.Errorf("multiple Zabbix operator API tokens named %q exist", zabbixOperatorTokenName)
		}
		tokenID = token.TokenID
	}
	if tokenID != "" {
		return tokenID, nil
	}

	var result struct {
		TokenIDs []string `json:"tokenids"`
	}
	if err := api.Call(ctx, "token.create", map[string]string{
		"name": zabbixOperatorTokenName, operatorUserIDField: userID,
	}, &result); err != nil {
		return "", fmt.Errorf("create Zabbix operator API token: %w", err)
	}
	if len(result.TokenIDs) != 1 || result.TokenIDs[0] == "" {
		return "", fmt.Errorf("create Zabbix operator API token returned %d IDs, expected one", len(result.TokenIDs))
	}
	return result.TokenIDs[0], nil
}

func verifyOperatorAPIToken(ctx context.Context, apiURL, token, userID string) error {
	operatorAPI, err := zabbixapi.NewClient(apiURL, gozabbix.WithToken(token))
	if err != nil {
		return fmt.Errorf("create authenticated Zabbix operator API client: %w", err)
	}
	if userID == "" {
		return errors.New("zabbix operator API credentials Secret is missing user ID")
	}
	users, err := operatorAPI.User().Get(ctx, gozabbix.UserGetParams{
		GetParams: gozabbix.GetParams{Output: []string{operatorUserIDField}},
		UserIDs:   []string{userID},
	})
	if err != nil {
		return fmt.Errorf("verify Zabbix operator API token: %w", err)
	}
	if len(users) != 1 || users[0].UserID != userID {
		return errors.New("verify Zabbix operator API token: Zabbix user could not be confirmed")
	}
	return nil
}

func sameUserGroups(left, right []gozabbix.UsrGrp) bool {
	if len(left) != len(right) {
		return false
	}
	groupIDs := make(map[string]int, len(left))
	for _, group := range left {
		groupIDs[group.UsrGrpID]++
	}
	for _, group := range right {
		if groupIDs[group.UsrGrpID] == 0 {
			return false
		}
		groupIDs[group.UsrGrpID]--
	}
	return true
}
