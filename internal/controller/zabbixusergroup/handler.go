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

package zabbixusergroup

import (
	"context"
	"fmt"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixobject"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixsync"
)

const (
	userDirectoryIDField     = "userdirectoryid"
	userDirectoryIDPTypeLDAP = 1
)

var kind = zabbixobject.Kind{
	Method:      "usergroup",
	Description: "user group",
	IDField:     "usrgrpid",
	NameField:   zabbixobject.NameProperty,
	GetParams: map[string]any{
		"selectHostGroupRights":     zabbixobject.Extend,
		"selectTemplateGroupRights": zabbixobject.Extend,
		"selectTagFilters":          zabbixobject.Extend,
	},
}

var guiAccess = map[zabbixv1.ZabbixGUIAccess]int{
	"SystemDefault": 0,
	"Internal":      1,
	"LDAP":          2,
	"Disabled":      3,
}

// Permissions maps ZabbixPermission to Zabbix permission values.
var Permissions = map[zabbixv1.ZabbixPermission]int{
	zabbixv1.ZabbixPermissionDeny:      0,
	zabbixv1.ZabbixPermissionRead:      2,
	zabbixv1.ZabbixPermissionReadWrite: 3,
}

// desired returns the desired user group. Its users are managed by the ZabbixUser resources.
func desired(ctx context.Context, c *zabbixobject.Context, group *zabbixv1.ZabbixUserGroup) (*zabbixobject.Desired, error) {
	spec := &group.Spec
	hostGroupRights := make([]any, 0, len(spec.HostGroupRights))
	for _, right := range spec.HostGroupRights {
		id, err := c.Resolver.HostGroupID(ctx, right.HostGroupRef.Name)
		if err != nil {
			return nil, err
		}
		hostGroupRights = append(hostGroupRights, zabbixobject.Object{"id": id, "permission": Permissions[right.Permission]})
	}
	templateGroupRights := make([]any, 0, len(spec.TemplateGroupRights))
	for _, right := range spec.TemplateGroupRights {
		id, err := c.Resolver.TemplateGroupID(ctx, right.TemplateGroupRef.Name)
		if err != nil {
			return nil, err
		}
		templateGroupRights = append(templateGroupRights, zabbixobject.Object{"id": id, "permission": Permissions[right.Permission]})
	}
	tagFilters := make([]any, 0, len(spec.TagFilters))
	for _, filter := range spec.TagFilters {
		id, err := c.Resolver.HostGroupID(ctx, filter.HostGroupRef.Name)
		if err != nil {
			return nil, err
		}
		tagFilters = append(tagFilters, zabbixobject.Object{"groupid": id, "tag": filter.Tag, zabbixobject.ValueProperty: filter.Value})
	}
	params := zabbixobject.Object{
		zabbixobject.NameProperty: spec.Name,
		"debug_mode":              zabbixobject.Flag(spec.DebugMode),
		"gui_access":              guiAccess[zabbixobject.Or(spec.GUIAccess, "SystemDefault")],
		"users_status":            zabbixobject.Status(spec.Status, zabbixv1.ZabbixAccessEnabled),
		"mfa_status":              zabbixobject.Access(spec.MFA, zabbixv1.ZabbixAccessDisabled),
		"hostgroup_rights":        hostGroupRights,
		"templategroup_rights":    templateGroupRights,
		"tag_filters":             tagFilters,
	}
	// Zabbix only accepts a user directory for groups that may authenticate with LDAP.
	if access := zabbixobject.Or(spec.GUIAccess, "SystemDefault"); access == "LDAP" {
		id, err := userDirectoryID(ctx, c, spec.UserDirectoryName)
		if err != nil {
			return nil, err
		}
		params["userdirectoryid"] = id
	}
	return &zabbixobject.Desired{Name: spec.Name, Params: params}, nil
}

// userDirectoryID returns the ID of the LDAP user directory with the given name, or "0" for the
// default user directory when the name is empty. A missing user directory is reported as a
// DependencyError; a change of the user directories managed by the instance triggers a new
// reconcile.
func userDirectoryID(ctx context.Context, c *zabbixobject.Context, name string) (string, error) {
	if name == "" {
		return "0", nil
	}
	var directories []zabbixobject.Object
	if err := c.Caller.Call(ctx, "userdirectory.get", map[string]any{
		zabbixobject.OutputProperty: []string{userDirectoryIDField, zabbixobject.NameProperty},
		"filter":                    map[string]any{zabbixobject.NameProperty: []string{name}, "idp_type": userDirectoryIDPTypeLDAP},
	}, &directories); err != nil {
		return "", fmt.Errorf("get Zabbix user directory %q: %w", name, err)
	}
	switch len(directories) {
	case 0:
		return "", zabbixsync.NewDependencyError("LDAP user directory %q does not exist in ZabbixInstance %s/%s",
			name, c.Resolver.Instance.Namespace, c.Resolver.Instance.Name)
	case 1:
		return zabbixobject.String(directories[0][userDirectoryIDField]), nil
	default:
		return "", fmt.Errorf("found %d LDAP user directories named %q, expected one", len(directories), name)
	}
}
