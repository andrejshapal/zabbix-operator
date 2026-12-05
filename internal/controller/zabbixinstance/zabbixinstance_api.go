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
	apiURL := fmt.Sprintf("http://%s-web.%s.svc.cluster.local/api_jsonrpc.php", instance.Name, instance.Namespace)
	api, err := gozabbix.New(apiURL)
	if err != nil {
		return fmt.Errorf("create Zabbix API client: %w", err)
	}
	if _, err := checkZabbixAPIReady(ctx, api); err != nil {
		return err
	}
	username := string(secret.Data[zabbixapi.OperatorUsernameKey])
	if username == "" || username != zabbixOperatorUsername {
		return fmt.Errorf("Zabbix API credentials Secret %s has an unexpected operator username", client.ObjectKeyFromObject(secret))
	}

	if string(secret.Data[zabbixapi.OperatorConfiguredKey]) == "true" {
		token := string(secret.Data[zabbixapi.OperatorAPITokenKey])
		if token == "" {
			return fmt.Errorf("Zabbix API credentials Secret %s is marked configured but has no API token", client.ObjectKeyFromObject(secret))
		}
		return verifyOperatorAPIToken(ctx, apiURL, token, string(secret.Data[zabbixapi.OperatorUserIDKey]))
	}

	if err := r.authenticateAdminForBootstrap(ctx, api, instance); err != nil {
		return err
	}
	defer func() {
		if err := api.User().Logout(ctx); err != nil {
			resultErr = errors.Join(resultErr, fmt.Errorf("close initial Zabbix Admin API session: %w", err))
		}
	}()

	adminUsers, err := api.User().Get(ctx, gozabbix.UserGetParams{
		GetParams:     gozabbix.GetParams{Output: []string{"userid", "roleid"}, Filter: map[string]any{"username": []string{zabbixAdminDefaultUser}}},
		SelectUsrGrps: []string{"usrgrpid"},
	})
	if err != nil {
		return fmt.Errorf("get Zabbix Admin role and groups: %w", err)
	}
	if len(adminUsers) != 1 || adminUsers[0].UserID == "" || adminUsers[0].RoleID == "" || len(adminUsers[0].UserGroups) == 0 {
		return fmt.Errorf("expected Zabbix Admin user with a role and at least one group, found %d valid users", len(adminUsers))
	}

	operatorUsers, err := api.User().Get(ctx, gozabbix.UserGetParams{
		GetParams:     gozabbix.GetParams{Output: []string{"userid", "roleid"}, Filter: map[string]any{"username": []string{username}}},
		SelectUsrGrps: []string{"usrgrpid"},
	})
	if err != nil {
		return fmt.Errorf("find Zabbix operator user: %w", err)
	}
	if len(operatorUsers) > 1 {
		return fmt.Errorf("expected at most one Zabbix operator user, found %d", len(operatorUsers))
	}
	if len(operatorUsers) == 0 {
		passwordBytes := make([]byte, 32)
		if _, err := rand.Read(passwordBytes); err != nil {
			return fmt.Errorf("generate Zabbix operator user password: %w", err)
		}
		userIDs, err := api.User().Create(ctx, gozabbix.User{
			Username:   username,
			Passwd:     base64.RawURLEncoding.EncodeToString(passwordBytes),
			RoleID:     adminUsers[0].RoleID,
			UserGroups: adminUsers[0].UserGroups,
		})
		if err != nil {
			return fmt.Errorf("create Zabbix operator user: %w", err)
		}
		if len(userIDs) != 1 || userIDs[0] == "" {
			return fmt.Errorf("create Zabbix operator user returned %d IDs, expected one", len(userIDs))
		}
		operatorUsers = []gozabbix.User{{UserID: userIDs[0]}}
	} else if operatorUsers[0].RoleID != adminUsers[0].RoleID || !sameUserGroups(operatorUsers[0].UserGroups, adminUsers[0].UserGroups) {
		if _, err := api.User().Update(ctx, gozabbix.User{
			UserID: operatorUsers[0].UserID, RoleID: adminUsers[0].RoleID, UserGroups: adminUsers[0].UserGroups,
		}); err != nil {
			return fmt.Errorf("align Zabbix operator user permissions with Admin: %w", err)
		}
	}
	if len(operatorUsers) != 1 || operatorUsers[0].UserID == "" {
		return fmt.Errorf("Zabbix operator user has no user ID")
	}
	if string(secret.Data[zabbixapi.OperatorUserIDKey]) != operatorUsers[0].UserID {
		secret.Data[zabbixapi.OperatorUserIDKey] = []byte(operatorUsers[0].UserID)
		if err := r.Update(ctx, secret); err != nil {
			return fmt.Errorf("store Zabbix operator user ID in Secret: %w", err)
		}
	}

	tokenID := string(secret.Data[zabbixapi.OperatorTokenIDKey])
	if tokenID == "" {
		var tokens []struct {
			TokenID string `json:"tokenid"`
			Name    string `json:"name"`
		}
		err := api.Call(ctx, "token.get", map[string]any{
			"output":  []string{"tokenid", "name"},
			"userids": []string{operatorUsers[0].UserID},
		}, &tokens)
		if err != nil {
			return fmt.Errorf("find existing Zabbix operator API token: %w", err)
		}
		for _, token := range tokens {
			if token.Name == zabbixOperatorTokenName {
				if tokenID != "" {
					return fmt.Errorf("multiple Zabbix operator API tokens named %q exist", zabbixOperatorTokenName)
				}
				tokenID = token.TokenID
			}
		}
		if tokenID == "" {
			var result struct {
				TokenIDs []string `json:"tokenids"`
			}
			if err := api.Call(ctx, "token.create", map[string]string{
				"name": zabbixOperatorTokenName, "userid": operatorUsers[0].UserID,
			}, &result); err != nil {
				return fmt.Errorf("create Zabbix operator API token: %w", err)
			}
			if len(result.TokenIDs) != 1 || result.TokenIDs[0] == "" {
				return fmt.Errorf("create Zabbix operator API token returned %d IDs, expected one", len(result.TokenIDs))
			}
			tokenID = result.TokenIDs[0]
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
		return fmt.Errorf("generate Zabbix operator API token returned an unexpected result")
	}
	secret.Data[zabbixapi.OperatorAPITokenKey] = []byte(generated[0].Token)
	if err := r.Update(ctx, secret); err != nil {
		return fmt.Errorf("store Zabbix operator API token in Secret: %w", err)
	}
	if err := verifyOperatorAPIToken(ctx, apiURL, generated[0].Token, operatorUsers[0].UserID); err != nil {
		return err
	}
	secret.Data[zabbixapi.OperatorConfiguredKey] = []byte("true")
	if err := r.Update(ctx, secret); err != nil {
		return fmt.Errorf("mark Zabbix operator API credentials as initialized: %w", err)
	}
	return nil
}

func (r *ZabbixInstanceReconciler) authenticateAdminForBootstrap(
	ctx context.Context,
	api *gozabbix.Client,
	instance *zabbixv1.ZabbixInstance,
) error {
	if _, err := api.User().Login(ctx, zabbixAdminDefaultUser, zabbixAdminDefaultPass); err != nil {
		return fmt.Errorf("authenticate to Zabbix API with the initial Admin credentials to bootstrap the operator user: %w", err)
	}
	return nil
}

func verifyOperatorAPIToken(ctx context.Context, apiURL, token, userID string) error {
	operatorAPI, err := gozabbix.New(apiURL, gozabbix.WithToken(token))
	if err != nil {
		return fmt.Errorf("create authenticated Zabbix operator API client: %w", err)
	}
	if userID == "" {
		return errors.New("Zabbix operator API credentials Secret is missing user ID")
	}
	users, err := operatorAPI.User().Get(ctx, gozabbix.UserGetParams{
		GetParams: gozabbix.GetParams{Output: []string{"userid"}},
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
