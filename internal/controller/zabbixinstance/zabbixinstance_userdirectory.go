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
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixmacro"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixobject"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixsync"
)

const (
	userDirectoryIDField     = "userdirectoryid"
	userDirectoryIDPType     = "idp_type"
	userDirectoryIDPTypeSAML = 2
	provisionStatusField     = "provision_status"
)

// userDirectoryKind is the Zabbix user directory API. Provisioning mappings are only returned
// when they are selected.
var userDirectoryKind = zabbixobject.Kind{
	Method:      "userdirectory",
	Description: "user directory",
	IDField:     userDirectoryIDField,
	NameField:   zabbixobject.NameProperty,
	GetParams: map[string]any{
		"selectProvisionGroups": zabbixobject.Extend,
		"selectProvisionMedia":  zabbixobject.Extend,
	},
}

// userDirectoryState is the state of the user directories managed by the operator, as recorded
// in the instance status.
type userDirectoryState struct {
	ldap []zabbixv1.ZabbixUserDirectoryStatus
	saml *zabbixv1.ZabbixUserDirectoryStatus
}

func userDirectoryStateOf(status *zabbixv1.ZabbixInstanceStatus) *userDirectoryState {
	state := &userDirectoryState{ldap: slices.Clone(status.LDAPUserDirectories)}
	if status.SAMLUserDirectory != nil {
		saml := *status.SAMLUserDirectory
		state.saml = &saml
	}
	return state
}

func (s *userDirectoryState) applyTo(status *zabbixv1.ZabbixInstanceStatus) {
	status.LDAPUserDirectories = s.ldap
	status.SAMLUserDirectory = s.saml
}

func (s *userDirectoryState) ldapEntry(name string) zabbixv1.ZabbixUserDirectoryStatus {
	if i := slices.IndexFunc(s.ldap, func(e zabbixv1.ZabbixUserDirectoryStatus) bool { return e.Name == name }); i >= 0 {
		return s.ldap[i]
	}
	return zabbixv1.ZabbixUserDirectoryStatus{Name: name}
}

func (s *userDirectoryState) setLDAP(entry zabbixv1.ZabbixUserDirectoryStatus) {
	if i := slices.IndexFunc(s.ldap, func(e zabbixv1.ZabbixUserDirectoryStatus) bool { return e.Name == entry.Name }); i >= 0 {
		s.ldap[i] = entry
		return
	}
	s.ldap = append(s.ldap, entry)
	slices.SortFunc(s.ldap, func(a, b zabbixv1.ZabbixUserDirectoryStatus) int {
		return cmp.Compare(a.Name, b.Name)
	})
}

// desiredUserDirectory is the desired state of a user directory.
type desiredUserDirectory struct {
	// name is the LDAP name or a diagnostic label for the unnamed SAML directory.
	name string
	// saml identifies the single SAML directory, which has no name in Zabbix.
	saml bool
	// lookup finds the user directory when its ID is unknown.
	lookup userDirectoryLookup
	// params are the managed writable properties.
	params zabbixobject.Object
	// createParams are only sent on create, as defaults overridden by params.
	createParams zabbixobject.Object
	// secrets are write-only properties.
	secrets zabbixobject.Object
	// pending reports provisioning that waits for dependencies. The provisioning properties of
	// an existing user directory are left untouched meanwhile.
	pending error
}

// userDirectorySyncer synchronizes the user directories of spec.authentication with an instance.
type userDirectorySyncer struct {
	reader      client.Reader
	instance    *zabbixv1.ZabbixInstance
	api         zabbixobject.API
	caller      zabbixsync.Caller
	checksumKey string
	state       *userDirectoryState
}

// ensure creates or updates the user directories of the spec. Provisioning that waits for
// roles, user groups or media types to become ready is returned as a DependencyError after all
// user directories were written without it, so that authentication can still be applied.
func (s *userDirectorySyncer) ensure(ctx context.Context) (pending error, err error) {
	spec := s.instance.Spec.Authentication
	var desired []*desiredUserDirectory
	if spec.LDAP != nil {
		for i := range spec.LDAP.UserDirectories {
			directory, err := s.desiredLDAP(ctx, &spec.LDAP.UserDirectories[i])
			if err != nil {
				return nil, err
			}
			desired = append(desired, directory)
		}
	}
	if spec.SAML != nil && spec.SAML.UserDirectory != nil {
		directory, err := s.desiredSAML(ctx, spec.SAML.UserDirectory)
		if err != nil {
			return nil, err
		}
		desired = append(desired, directory)
	}
	var pendingErrors []error
	for _, directory := range desired {
		if err := s.ensureOne(ctx, directory); err != nil {
			return nil, err
		}
		if directory.pending != nil {
			pendingErrors = append(pendingErrors, directory.pending)
		}
	}
	return errors.Join(pendingErrors...), nil
}

func (s *userDirectorySyncer) ensureOne(ctx context.Context, desired *desiredUserDirectory) error {
	entry := s.entry(desired.name, desired.saml)
	checksum := ""
	if len(desired.secrets) > 0 {
		checksum = zabbixmacro.Checksum(s.checksumKey, zabbixobject.String(zabbixobject.Object{"secrets": desired.secrets}))
	}
	current, err := s.find(ctx, entry.UserDirectoryID, desired.lookup)
	if err != nil {
		return err
	}
	logger := logf.FromContext(ctx)
	if current != nil && entry.UserDirectoryID == "" {
		return fmt.Errorf("zabbix user directory %q already exists but is not managed by this ZabbixInstance", desired.name)
	}
	if current == nil {
		// createParams are defaults, e.g. provisioning that waits for dependencies is disabled.
		params := maps.Clone(desired.createParams)
		maps.Copy(params, desired.params)
		maps.Copy(params, desired.secrets)
		id, err := s.api.Create(ctx, params)
		if err != nil {
			return fmt.Errorf("create Zabbix user directory %q: %w", desired.name, err)
		}
		logger.Info("Created Zabbix user directory", "name", desired.name, userDirectoryIDField, id)
		s.record(zabbixv1.ZabbixUserDirectoryStatus{Name: desired.name, UserDirectoryID: id, SecretChecksum: checksum}, desired.saml)
		return nil
	}

	id := zabbixobject.String(current[userDirectoryIDField])
	changed := zabbixobject.Diff(desired.params, current)
	writeSecrets := len(desired.secrets) > 0 && checksum != entry.SecretChecksum
	if len(changed) > 0 || writeSecrets {
		// All managed properties are sent, because Zabbix validates them against each other.
		params := maps.Clone(desired.params)
		params[userDirectoryIDField] = id
		if writeSecrets {
			maps.Copy(params, desired.secrets)
			changed = append(changed, slices.Sorted(maps.Keys(desired.secrets))...)
		}
		if err := s.api.Update(ctx, params); err != nil {
			return fmt.Errorf("update Zabbix user directory %q: %w", desired.name, err)
		}
		logger.Info("Updated Zabbix user directory", "name", desired.name, userDirectoryIDField, id, "fields", changed)
	}
	s.record(zabbixv1.ZabbixUserDirectoryStatus{Name: desired.name, UserDirectoryID: id, SecretChecksum: checksum}, desired.saml)
	return nil
}

// deleteRemoved deletes the managed user directories that were removed from the spec. It runs
// after the authentication settings no longer refer to them.
func (s *userDirectorySyncer) deleteRemoved(ctx context.Context) error {
	spec := s.instance.Spec.Authentication
	currentAuthentication := zabbixobject.Object{}
	if err := s.caller.Call(ctx, "authentication.get", map[string]any{"output": zabbixobject.Extend}, &currentAuthentication); err != nil {
		return fmt.Errorf("get Zabbix authentication before deleting user directories: %w", err)
	}
	activeLDAPID := zabbixobject.String(currentAuthentication[ldapUserDirectoryIDField])
	ldapEnabled := zabbixobject.String(currentAuthentication[ldapAuthEnabledField]) == "1"
	samlEnabled := zabbixobject.String(currentAuthentication["saml_auth_enabled"]) == "1"
	var keep []zabbixv1.ZabbixUserDirectoryStatus
	var errs []error
	for _, entry := range s.state.ldap {
		if spec != nil && spec.LDAP != nil && slices.ContainsFunc(spec.LDAP.UserDirectories, func(d zabbixv1.ZabbixLDAPUserDirectory) bool {
			return d.Name == entry.Name
		}) {
			keep = append(keep, entry)
			continue
		}
		if spec != nil && spec.LDAP != nil && spec.LDAP.UserDirectory == entry.Name {
			keep = append(keep, entry)
			continue
		}
		used, err := s.usedByUserGroup(ctx, entry.Name)
		if err != nil {
			errs = append(errs, err)
			keep = append(keep, entry)
			continue
		}
		if used {
			keep = append(keep, entry)
			continue
		}
		if ldapEnabled && entry.UserDirectoryID != "" && entry.UserDirectoryID == activeLDAPID {
			keep = append(keep, entry)
			continue
		}
		if err := s.delete(ctx, entry, ldapUserDirectoryLookup(entry.Name)); err != nil {
			errs = append(errs, err)
			keep = append(keep, entry)
		}
	}
	s.state.ldap = keep
	if s.state.saml != nil && (spec == nil || spec.SAML == nil || spec.SAML.UserDirectory == nil) {
		if samlEnabled {
			// There can only be one SAML directory, and it remains in use until SAML is disabled.
		} else if err := s.delete(ctx, *s.state.saml, samlUserDirectoryLookup()); err != nil {
			errs = append(errs, err)
		} else {
			s.state.saml = nil
		}
	}
	return errors.Join(errs...)
}

// usedByUserGroup conservatively protects an LDAP directory referenced by any Kubernetes group.
// A change or deletion of the group enqueues the instance so deletion can be retried.
func (s *userDirectorySyncer) usedByUserGroup(ctx context.Context, name string) (bool, error) {
	var groups zabbixv1.ZabbixUserGroupList
	if err := s.reader.List(ctx, &groups); err != nil {
		return false, fmt.Errorf("list ZabbixUserGroups before deleting LDAP user directory %q: %w", name, err)
	}
	for i := range groups.Items {
		group := &groups.Items[i]
		if group.Spec.GUIAccess == zabbixv1.ZabbixGUIAccessLDAP && group.Spec.UserDirectoryName == name {
			return true, nil
		}
	}
	return false, nil
}

func (s *userDirectorySyncer) delete(ctx context.Context, entry zabbixv1.ZabbixUserDirectoryStatus, lookup userDirectoryLookup) error {
	current, err := s.find(ctx, entry.UserDirectoryID, lookup)
	if err != nil || current == nil {
		return err
	}
	id := zabbixobject.String(current[userDirectoryIDField])
	if err := s.api.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete Zabbix user directory %q: %w", entry.Name, err)
	}
	logf.FromContext(ctx).Info("Deleted Zabbix user directory", "name", entry.Name, userDirectoryIDField, id)
	return nil
}

// find returns the user directory with the recorded ID, falling back to the lookup, e.g. for
// user directories created before they were recorded or by other means.
func (s *userDirectorySyncer) find(ctx context.Context, id string, lookup userDirectoryLookup) (zabbixobject.Object, error) {
	if id != "" {
		current, err := s.api.Get(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("get Zabbix user directory %s: %w", id, err)
		}
		// Never fall back to the name when the recorded object is gone: a different, unmanaged
		// object may have been created with that name since the managed object was deleted.
		return current, nil
	}
	// userdirectory.get cannot filter by name; search narrows the result and the exact name is
	// matched below.
	params := map[string]any{
		zabbixobject.OutputProperty: zabbixobject.Extend,
		"filter":                    map[string]any{userDirectoryIDPType: lookup.idpType},
	}
	if lookup.name != "" {
		params["search"] = map[string]any{zabbixobject.NameProperty: lookup.name}
	}
	maps.Copy(params, userDirectoryKind.GetParams)
	var candidates []zabbixobject.Object
	if err := s.caller.Call(ctx, userDirectoryKind.Method+".get", params, &candidates); err != nil {
		return nil, fmt.Errorf("get Zabbix user directory: %w", err)
	}
	found := candidates
	if lookup.name != "" {
		found = slices.DeleteFunc(candidates, func(o zabbixobject.Object) bool {
			return zabbixobject.String(o[zabbixobject.NameProperty]) != lookup.name
		})
	}
	switch len(found) {
	case 0:
		return nil, nil
	case 1:
		return found[0], nil
	default:
		return nil, fmt.Errorf("found %d Zabbix user directories matching %s, expected at most one", len(found), lookup)
	}
}

func (s *userDirectorySyncer) entry(name string, saml bool) zabbixv1.ZabbixUserDirectoryStatus {
	if saml {
		if s.state.saml != nil {
			return *s.state.saml
		}
		return zabbixv1.ZabbixUserDirectoryStatus{Name: name}
	}
	return s.state.ldapEntry(name)
}

func (s *userDirectorySyncer) record(entry zabbixv1.ZabbixUserDirectoryStatus, saml bool) {
	if saml {
		s.state.saml = &entry
		return
	}
	s.state.setLDAP(entry)
}

// userDirectoryLookup identifies a user directory whose ID is unknown.
type userDirectoryLookup struct {
	idpType int
	// name is the exact name of an LDAP directory; the single SAML directory has none.
	name string
}

func (l userDirectoryLookup) String() string {
	if l.name == "" {
		return fmt.Sprintf("idp_type %d", l.idpType)
	}
	return fmt.Sprintf("idp_type %d and name %q", l.idpType, l.name)
}

func ldapUserDirectoryLookup(name string) userDirectoryLookup {
	return userDirectoryLookup{idpType: userDirectoryIDPTypeLDAP, name: name}
}

func samlUserDirectoryLookup() userDirectoryLookup {
	return userDirectoryLookup{idpType: userDirectoryIDPTypeSAML}
}

func (s *userDirectorySyncer) desiredLDAP(
	ctx context.Context, directory *zabbixv1.ZabbixLDAPUserDirectory,
) (*desiredUserDirectory, error) {
	desired := &desiredUserDirectory{
		name:         directory.Name,
		lookup:       ldapUserDirectoryLookup(directory.Name),
		createParams: zabbixobject.Object{userDirectoryIDPType: userDirectoryIDPTypeLDAP, provisionStatusField: 0},
		params: zabbixobject.Object{
			zabbixobject.NameProperty:        directory.Name,
			zabbixobject.DescriptionProperty: directory.Description,
			"host":                           directory.Host,
			"port":                           zabbixobject.Or(directory.Port, 389),
			"base_dn":                        directory.BaseDN,
			"search_attribute":               directory.SearchAttribute,
			"bind_dn":                        directory.BindDN,
			"search_filter":                  directory.SearchFilter,
			"start_tls":                      zabbixobject.Flag(directory.StartTLS),
		},
		secrets: zabbixobject.Object{"bind_password": ""},
	}
	if ref := directory.BindPasswordSecretKeyRef; ref != nil {
		value, err := s.secretValue(ctx, ref)
		if err != nil {
			return nil, err
		}
		desired.secrets["bind_password"] = value
	}
	provisioning := directory.Provisioning
	if provisioning == nil {
		desired.params[provisionStatusField] = 0
		return desired, nil
	}
	mapping, err := s.provisioningMapping(ctx, &provisioning.ZabbixProvisioningMapping)
	if err != nil {
		if zabbixsync.IsDependencyError(err) {
			desired.pending = fmt.Errorf("provisioning of LDAP user directory %q: %w", directory.Name, err)
			return desired, nil
		}
		return nil, err
	}
	maps.Copy(desired.params, mapping)
	maps.Copy(desired.params, zabbixobject.Object{
		provisionStatusField: 1,
		"group_basedn":       provisioning.GroupBaseDN,
		"group_name":         provisioning.GroupName,
		"group_member":       provisioning.GroupMember,
		"group_filter":       provisioning.GroupFilter,
		"group_membership":   provisioning.GroupMembership,
		"user_ref_attr":      provisioning.UserRefAttribute,
		"user_username":      provisioning.UserName,
		"user_lastname":      provisioning.UserLastName,
	})
	return desired, nil
}

func (s *userDirectorySyncer) desiredSAML(
	ctx context.Context, directory *zabbixv1.ZabbixSAMLUserDirectory,
) (*desiredUserDirectory, error) {
	desired := &desiredUserDirectory{
		name:         "SAML",
		saml:         true,
		lookup:       samlUserDirectoryLookup(),
		createParams: zabbixobject.Object{userDirectoryIDPType: userDirectoryIDPTypeSAML, provisionStatusField: 0},
		params: zabbixobject.Object{
			"idp_entityid":          directory.IDPEntityID,
			"sso_url":               directory.SSOURL,
			"slo_url":               directory.SLOURL,
			"username_attribute":    directory.UsernameAttribute,
			"sp_entityid":           directory.SPEntityID,
			"nameid_format":         directory.NameIDFormat,
			"sign_messages":         zabbixobject.Flag(directory.SignMessages),
			"sign_assertions":       zabbixobject.Flag(directory.SignAssertions),
			"sign_authn_requests":   zabbixobject.Flag(directory.SignAuthnRequests),
			"sign_logout_requests":  zabbixobject.Flag(directory.SignLogoutRequests),
			"sign_logout_responses": zabbixobject.Flag(directory.SignLogoutResponses),
			"encrypt_nameid":        zabbixobject.Flag(directory.EncryptNameID),
			"encrypt_assertions":    zabbixobject.Flag(directory.EncryptAssertions),
		},
		secrets: zabbixobject.Object{
			"idp_certificate": "",
			"sp_certificate":  "",
			"sp_private_key":  "",
		},
	}
	for field, ref := range map[string]*corev1.SecretKeySelector{
		"idp_certificate": directory.IDPCertificateSecretKeyRef,
		"sp_certificate":  directory.SPCertificateSecretKeyRef,
		"sp_private_key":  directory.SPPrivateKeySecretKeyRef,
	} {
		if ref == nil {
			continue
		}
		value, err := s.secretValue(ctx, ref)
		if err != nil {
			return nil, err
		}
		desired.secrets[field] = value
	}
	provisioning := directory.Provisioning
	if provisioning == nil {
		desired.params[provisionStatusField] = 0
		return desired, nil
	}
	mapping, err := s.provisioningMapping(ctx, &provisioning.ZabbixProvisioningMapping)
	if err != nil {
		if zabbixsync.IsDependencyError(err) {
			desired.pending = fmt.Errorf("provisioning of the SAML user directory: %w", err)
			return desired, nil
		}
		return nil, err
	}
	maps.Copy(desired.params, mapping)
	maps.Copy(desired.params, zabbixobject.Object{
		provisionStatusField: 1,
		"group_name":         provisioning.GroupName,
		"user_username":      provisioning.UserName,
		"user_lastname":      provisioning.UserLastName,
		"scim_status":        zabbixobject.Flag(provisioning.SCIM),
	})
	return desired, nil
}

// provisioningMapping resolves the roles, user groups and media types of a provisioning mapping.
func (s *userDirectorySyncer) provisioningMapping(
	ctx context.Context, mapping *zabbixv1.ZabbixProvisioningMapping,
) (zabbixobject.Object, error) {
	resolver := &zabbixobject.Resolver{Reader: s.reader, Instance: s.instance}
	groups := make([]any, 0, len(mapping.Groups))
	for _, group := range mapping.Groups {
		roleID, err := resolver.RoleID(ctx, group.RoleRef.Name)
		if err != nil {
			return nil, err
		}
		userGroups := make([]any, 0, len(group.UserGroupRefs))
		for _, ref := range group.UserGroupRefs {
			id, err := resolver.UserGroupID(ctx, ref.Name)
			if err != nil {
				return nil, err
			}
			userGroups = append(userGroups, zabbixobject.Object{userGroupIDField: id})
		}
		groups = append(groups, zabbixobject.Object{
			zabbixobject.NameProperty: group.Name, roleIDField: roleID, "user_groups": userGroups,
		})
	}
	media := make([]any, 0, len(mapping.Media))
	for _, m := range mapping.Media {
		_, id, err := resolver.MediaType(ctx, m.MediaTypeRef.Name)
		if err != nil {
			return nil, err
		}
		media = append(media, zabbixobject.Object{
			zabbixobject.NameProperty: m.Name, "mediatypeid": id, "attribute": m.Attribute,
		})
	}
	return zabbixobject.Object{"provision_groups": groups, "provision_media": media}, nil
}

// secretValue reads a value from a Secret in the namespace of the instance. A missing Secret or
// key is reported as a DependencyError; the Secret watch triggers a new reconcile.
func (s *userDirectorySyncer) secretValue(ctx context.Context, ref *corev1.SecretKeySelector) (string, error) {
	secret := &corev1.Secret{}
	key := client.ObjectKey{Namespace: s.instance.Namespace, Name: ref.Name}
	if err := s.reader.Get(ctx, key, secret); err != nil {
		if apierrors.IsNotFound(err) {
			return "", zabbixsync.NewDependencyError("Secret %s does not exist", key)
		}
		return "", fmt.Errorf("get Secret %s: %w", key, err)
	}
	value, ok := secret.Data[ref.Key]
	if !ok {
		return "", zabbixsync.NewDependencyError("Secret %s has no key %q", key, ref.Key)
	}
	return string(value), nil
}

// userDirectorySecretNames returns the names of the Secrets referenced by the user directories.
func userDirectorySecretNames(instance *zabbixv1.ZabbixInstance) []string {
	spec := instance.Spec.Authentication
	if spec == nil {
		return nil
	}
	var refs []*corev1.SecretKeySelector
	if spec.LDAP != nil {
		for _, directory := range spec.LDAP.UserDirectories {
			refs = append(refs, directory.BindPasswordSecretKeyRef)
		}
	}
	if spec.SAML != nil && spec.SAML.UserDirectory != nil {
		directory := spec.SAML.UserDirectory
		refs = append(refs, directory.IDPCertificateSecretKeyRef, directory.SPCertificateSecretKeyRef,
			directory.SPPrivateKeySecretKeyRef)
	}
	var names []string
	for _, ref := range refs {
		if ref != nil && !slices.Contains(names, ref.Name) {
			names = append(names, ref.Name)
		}
	}
	return names
}

// provisioningMappings returns the provisioning mappings of the user directories.
func provisioningMappings(spec *zabbixv1.ZabbixAuthentication) []*zabbixv1.ZabbixProvisioningMapping {
	if spec == nil {
		return nil
	}
	var mappings []*zabbixv1.ZabbixProvisioningMapping
	if spec.LDAP != nil {
		for _, directory := range spec.LDAP.UserDirectories {
			if directory.Provisioning != nil {
				mappings = append(mappings, &directory.Provisioning.ZabbixProvisioningMapping)
			}
		}
	}
	if spec.SAML != nil && spec.SAML.UserDirectory != nil && spec.SAML.UserDirectory.Provisioning != nil {
		mappings = append(mappings, &spec.SAML.UserDirectory.Provisioning.ZabbixProvisioningMapping)
	}
	return mappings
}
