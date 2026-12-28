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
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixobject"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixsync"
	"github.com/andrejshapal/zabbix-operator/internal/zabbixapi"
)

const (
	// AuthenticationConfiguredCondition reports whether the authentication settings in Zabbix
	// match spec.authentication.
	AuthenticationConfiguredCondition = "AuthenticationConfigured"

	authenticationReasonConfigured         = "Configured"
	authenticationReasonDependencyNotReady = "DependencyNotReady"
	authenticationReasonInvalidSpec        = "InvalidSpec"
	authenticationReasonFailed             = "Failed"

	// authenticationReferenceIndex indexes ZabbixInstances by the resources their authentication
	// settings refer to, as "<kind>/<name>".
	authenticationReferenceIndex = "spec.authentication.references"

	// missingAuthenticationObjectRetry is the retry interval when a user directory or MFA method
	// referenced by name does not exist in Zabbix. They are not watched.
	missingAuthenticationObjectRetry = time.Minute

	// passwordCheckRules bits of the Zabbix authentication object.
	passwordRuleMixedCase   = 1
	passwordRuleDigits      = 2
	passwordRuleSpecial     = 4
	passwordRuleEasyToGuess = 8

	userDirectoryIDPTypeLDAP = 1

	outputParam = "output"

	// Fields of the Zabbix authentication object.
	authenticationTypeField   = "authentication_type"
	ldapAuthEnabledField      = "ldap_auth_enabled"
	jitProvisionIntervalField = "jit_provision_interval"
	disabledUserGroupIDField  = "disabled_usrgrpid"
	ldapUserDirectoryIDField  = "ldap_userdirectoryid"
	ldapJITStatusField        = "ldap_jit_status"
	mfaStatusField            = "mfa_status"
	mfaIDField                = "mfaid"
)

// httpAuthenticationFields are only returned and accepted by Zabbix when $ALLOW_HTTP_AUTH is
// enabled in the frontend configuration.
var httpAuthenticationFields = []string{
	"http_auth_enabled", "http_login_form", "http_strip_domains", "http_case_sensitive",
}

// authenticationError is an error that is resolved by a change of the spec or of objects that
// are not watched. It is reported in the status and retried after a delay instead of with
// backoff.
type authenticationError struct {
	reason string
	err    error
}

func (e *authenticationError) Error() string { return e.err.Error() }

// authenticationReference is a key of authenticationReferenceIndex.
func authenticationReference(kind, name string) string { return kind + "/" + name }

// authenticationReferences returns the resources the authentication settings refer to: the
// deprovisioned user group and the roles, user groups and media types of provisioning mappings.
func authenticationReferences(spec *zabbixv1.ZabbixAuthentication) []string {
	if spec == nil {
		return nil
	}
	var references []string
	add := func(kind, name string) {
		if reference := authenticationReference(kind, name); !slices.Contains(references, reference) {
			references = append(references, reference)
		}
	}
	if spec.DeprovisionedUserGroupRef != nil {
		add("ZabbixUserGroup", spec.DeprovisionedUserGroupRef.Name)
	}
	if spec.LDAP != nil {
		for _, directory := range spec.LDAP.UserDirectories {
			add("LDAPUserDirectory", directory.Name)
		}
	}
	for _, mapping := range provisioningMappings(spec) {
		for _, group := range mapping.Groups {
			add("ZabbixRole", group.RoleRef.Name)
			for _, ref := range group.UserGroupRefs {
				add("ZabbixUserGroup", ref.Name)
			}
		}
		for _, media := range mapping.Media {
			add("ZabbixMediaType", media.MediaTypeRef.Name)
		}
	}
	return references
}

// reconcileAuthentication applies spec.authentication with authentication.update and reports the
// outcome in the AuthenticationConfigured condition. It returns the delay after which the
// settings must be checked again.
func (r *ZabbixInstanceReconciler) reconcileAuthentication(
	ctx context.Context, instance *zabbixv1.ZabbixInstance,
) (time.Duration, error) {
	if instance.Spec.Authentication == nil {
		directories := userDirectoryStateOf(&instance.Status)
		if meta.FindStatusCondition(instance.Status.Conditions, AuthenticationConfiguredCondition) == nil &&
			len(directories.ldap) == 0 && directories.saml == nil {
			return 0, nil
		}
		if len(directories.ldap) > 0 || directories.saml != nil {
			if err := r.deleteManagedUserDirectories(ctx, instance, directories); err != nil {
				return 0, err
			}
		}
		return 0, r.patchInstanceStatus(ctx, instance, func(status *zabbixv1.ZabbixInstanceStatus) {
			meta.RemoveStatusCondition(&status.Conditions, AuthenticationConfiguredCondition)
			directories.applyTo(status)
		})
	}

	directories := userDirectoryStateOf(&instance.Status)
	changed, err := r.applyAuthentication(ctx, instance, directories)
	condition := metav1.Condition{
		Type:    AuthenticationConfiguredCondition,
		Status:  metav1.ConditionTrue,
		Reason:  authenticationReasonConfigured,
		Message: "Authentication settings match the spec",
	}
	var retry time.Duration
	var returnErr error
	var authErr *authenticationError
	var dependencyErr *zabbixsync.DependencyError
	switch {
	case err == nil:
		retry = r.resyncPeriod()
	case errors.As(err, &authErr):
		condition.Status, condition.Reason, condition.Message = metav1.ConditionFalse, authErr.reason, authErr.Error()
		retry = missingAuthenticationObjectRetry
	case errors.As(err, &dependencyErr):
		// The watches of Secrets, ZabbixUserGroups, ZabbixRoles and ZabbixMediaTypes trigger a
		// new reconcile.
		condition.Status = metav1.ConditionFalse
		condition.Reason = authenticationReasonDependencyNotReady
		condition.Message = err.Error()
	default:
		condition.Status, condition.Reason, condition.Message = metav1.ConditionFalse, authenticationReasonFailed, err.Error()
		returnErr = err
	}
	condition.ObservedGeneration = instance.Generation
	if changed {
		logf.FromContext(ctx).Info("Updated Zabbix authentication settings")
	}
	// The managed user directories are recorded even when a later step failed, so that they
	// are found by ID and deleted when they are removed from the spec.
	if err := r.patchInstanceStatus(ctx, instance, func(status *zabbixv1.ZabbixInstanceStatus) {
		meta.SetStatusCondition(&status.Conditions, condition)
		directories.applyTo(status)
	}); err != nil {
		return 0, err
	}
	if returnErr != nil {
		return 0, returnErr
	}
	return retry, nil
}

// deleteManagedUserDirectories removes only directories previously recorded as managed, after
// authentication management is disabled. Directories still in use are preserved.
func (r *ZabbixInstanceReconciler) deleteManagedUserDirectories(
	ctx context.Context, instance *zabbixv1.ZabbixInstance, directories *userDirectoryState,
) error {
	token, err := zabbixapi.Token(ctx, r.Client, instance)
	if err != nil {
		return err
	}
	newCaller := r.NewCaller
	if newCaller == nil {
		newCaller = zabbixsync.NewCaller
	}
	caller, err := newCaller(zabbixapi.URL(instance), token)
	if err != nil {
		return fmt.Errorf("create Zabbix API client: %w", err)
	}
	syncer := &userDirectorySyncer{
		reader: r.Client, instance: instance, caller: caller, checksumKey: token, state: directories,
		api: zabbixobject.NewAPI(caller, userDirectoryKind),
	}
	return syncer.deleteRemoved(ctx)
}

func (r *ZabbixInstanceReconciler) resyncPeriod() time.Duration {
	if r.DefaultResyncPeriod == nil {
		return 0
	}
	return *r.DefaultResyncPeriod
}

// applyAuthentication creates or updates the managed user directories, updates the
// authentication settings when they differ from the spec and finally deletes the user directories
// removed from the spec, once the settings no longer refer to them. It records the managed user
// directories in directories and reports whether the settings were updated.
func (r *ZabbixInstanceReconciler) applyAuthentication(
	ctx context.Context, instance *zabbixv1.ZabbixInstance, directories *userDirectoryState,
) (bool, error) {
	spec := instance.Spec.Authentication
	if spec.DeprovisionedUserGroupRef != nil {
		if err := r.checkDeprovisionedUserGroup(ctx, spec.DeprovisionedUserGroupRef.Name); err != nil {
			return false, err
		}
	}

	token, err := zabbixapi.Token(ctx, r.Client, instance)
	if err != nil {
		return false, err
	}
	newCaller := r.NewCaller
	if newCaller == nil {
		newCaller = zabbixsync.NewCaller
	}
	caller, err := newCaller(zabbixapi.URL(instance), token)
	if err != nil {
		return false, fmt.Errorf("create Zabbix API client: %w", err)
	}

	syncer := &userDirectorySyncer{
		reader: r.Client, instance: instance, caller: caller, checksumKey: token, state: directories,
		api: zabbixobject.NewAPI(caller, userDirectoryKind),
	}
	pendingProvisioning, err := syncer.ensure(ctx)
	if err != nil {
		return false, err
	}
	changed, err := r.updateAuthentication(ctx, caller, instance)
	if err != nil {
		return changed, err
	}
	if err := syncer.deleteRemoved(ctx); err != nil {
		return changed, err
	}
	return changed, pendingProvisioning
}

// updateAuthentication updates the authentication settings when they differ from the spec and
// reports whether they were updated.
func (r *ZabbixInstanceReconciler) updateAuthentication(
	ctx context.Context, caller zabbixsync.Caller, instance *zabbixv1.ZabbixInstance,
) (bool, error) {
	spec := instance.Spec.Authentication
	desired, err := r.desiredAuthentication(ctx, caller, instance)
	if err != nil {
		return false, err
	}
	current := zabbixobject.Object{}
	if err := caller.Call(ctx, "authentication.get", map[string]any{outputParam: zabbixobject.Extend}, &current); err != nil {
		return false, fmt.Errorf("get Zabbix authentication settings: %w", err)
	}
	if _, supported := current["http_auth_enabled"]; !supported {
		if spec.HTTP != nil {
			return false, &authenticationError{
				reason: authenticationReasonInvalidSpec,
				err: errors.New("HTTP authentication is not supported by the Zabbix frontend; " +
					"set $ALLOW_HTTP_AUTH in its configuration or remove spec.authentication.http"),
			}
		}
		for _, field := range httpAuthenticationFields {
			delete(desired, field)
		}
	}
	if len(zabbixobject.Diff(desired, current)) == 0 {
		return false, nil
	}
	// Zabbix returns the names of the updated parameters.
	var result any
	if err := caller.Call(ctx, "authentication.update", desired, &result); err != nil {
		return false, fmt.Errorf("update Zabbix authentication settings: %w", err)
	}
	return true, nil
}

// checkDeprovisionedUserGroup verifies that the ZabbixUserGroup that receives deprovisioned users
// is disabled, as required by Zabbix.
func (r *ZabbixInstanceReconciler) checkDeprovisionedUserGroup(ctx context.Context, name string) error {
	group := &zabbixv1.ZabbixUserGroup{}
	if err := r.Get(ctx, client.ObjectKey{Name: name}, group); err != nil {
		if apierrors.IsNotFound(err) {
			return zabbixsync.NewDependencyError("ZabbixUserGroup %q does not exist", name)
		}
		return fmt.Errorf("get ZabbixUserGroup %q: %w", name, err)
	}
	if group.Spec.Status != zabbixv1.ZabbixAccessDisabled {
		return &authenticationError{
			reason: authenticationReasonInvalidSpec,
			err:    fmt.Errorf("deprovisioned ZabbixUserGroup %q must have status Disabled", name),
		}
	}
	return nil
}

// desiredAuthentication builds the authentication object for spec.authentication. Disabled
// features are reset to their defaults; the IDs and intervals they use are left untouched.
func (r *ZabbixInstanceReconciler) desiredAuthentication(
	ctx context.Context, caller zabbixsync.Caller, instance *zabbixv1.ZabbixInstance,
) (zabbixobject.Object, error) {
	spec := instance.Spec.Authentication
	authenticationType := 0
	if spec.DefaultAuthentication == zabbixv1.ZabbixAuthenticationLDAP {
		authenticationType = 1
	}
	policy := spec.PasswordPolicy
	if policy == nil {
		policy = &zabbixv1.ZabbixPasswordPolicy{}
	}
	rules := 0
	for rule, enabled := range map[int]bool{
		passwordRuleMixedCase:   policy.RequireMixedCase,
		passwordRuleDigits:      policy.RequireDigits,
		passwordRuleSpecial:     policy.RequireSpecialCharacters,
		passwordRuleEasyToGuess: policy.AvoidEasyToGuess == nil || *policy.AvoidEasyToGuess,
	} {
		if enabled {
			rules |= rule
		}
	}
	desired := zabbixobject.Object{
		authenticationTypeField: authenticationType,
		"passwd_min_length":     zabbixobject.Or(policy.MinLength, 8),
		"passwd_check_rules":    rules,
		"http_auth_enabled":     0,
		"http_login_form":       0,
		"http_strip_domains":    "",
		"http_case_sensitive":   1,
		ldapAuthEnabledField:    0,
		"ldap_case_sensitive":   1,
		ldapJITStatusField:      0,
		"saml_auth_enabled":     0,
		"saml_case_sensitive":   1,
		"saml_jit_status":       0,
		mfaStatusField:          0,
	}
	if http := spec.HTTP; http != nil {
		desired["http_auth_enabled"] = 1
		if http.LoginForm == zabbixv1.ZabbixLoginFormHTTP {
			desired["http_login_form"] = 1
		}
		desired["http_strip_domains"] = strings.Join(http.StripDomains, ",")
		desired["http_case_sensitive"] = zabbixobject.FlagOr(http.CaseSensitive, true)
	}
	if ldap := spec.LDAP; ldap != nil {
		id, err := lookupID(ctx, caller, "userdirectory", "userdirectoryid", "LDAP user directory", ldap.UserDirectory,
			map[string]any{"idp_type": userDirectoryIDPTypeLDAP})
		if err != nil {
			return nil, err
		}
		desired[ldapAuthEnabledField] = 1
		desired[ldapUserDirectoryIDField] = id
		desired["ldap_case_sensitive"] = zabbixobject.FlagOr(ldap.CaseSensitive, true)
		desired[ldapJITStatusField] = zabbixobject.Flag(ldap.Provisioning)
		desired[jitProvisionIntervalField] = zabbixobject.Or(ldap.ProvisionInterval, "1h")
	}
	if saml := spec.SAML; saml != nil {
		desired["saml_auth_enabled"] = 1
		desired["saml_case_sensitive"] = zabbixobject.FlagOr(saml.CaseSensitive, true)
		desired["saml_jit_status"] = zabbixobject.Flag(saml.Provisioning)
	}
	if ref := spec.DeprovisionedUserGroupRef; ref != nil {
		resolver := &zabbixobject.Resolver{Reader: r.Client, Instance: instance}
		id, err := resolver.UserGroupID(ctx, ref.Name)
		if err != nil {
			return nil, err
		}
		desired[disabledUserGroupIDField] = id
	}
	if mfa := spec.MFA; mfa != nil {
		id, err := lookupID(ctx, caller, "mfa", mfaIDField, "MFA method", mfa.DefaultMethod, nil)
		if err != nil {
			return nil, err
		}
		desired[mfaStatusField] = 1
		desired[mfaIDField] = id
	}
	return desired, nil
}

// lookupID returns the ID of the Zabbix object with the given name. Objects that do not exist are
// reported as an authenticationError, since they are not managed by the operator.
//
// The get methods used here (userdirectory.get, mfa.get) do not support filtering by name, so
// search narrows the result and the exact name is matched client-side.
func lookupID(
	ctx context.Context, caller zabbixsync.Caller, method, idField, description, name string, filter map[string]any,
) (string, error) {
	params := map[string]any{
		outputParam: []string{idField, zabbixobject.NameProperty},
		"search":    map[string]any{zabbixobject.NameProperty: name},
	}
	if len(filter) > 0 {
		params["filter"] = filter
	}
	var candidates []zabbixobject.Object
	if err := caller.Call(ctx, method+".get", params, &candidates); err != nil {
		return "", fmt.Errorf("get Zabbix %s %q: %w", description, name, err)
	}
	objects := slices.DeleteFunc(candidates, func(o zabbixobject.Object) bool {
		return zabbixobject.String(o[zabbixobject.NameProperty]) != name
	})
	if len(objects) != 1 {
		return "", &authenticationError{
			reason: authenticationReasonDependencyNotReady,
			err:    fmt.Errorf("found %d Zabbix %ss named %q, expected one", len(objects), description, name),
		}
	}
	return zabbixobject.String(objects[0][idField]), nil
}
