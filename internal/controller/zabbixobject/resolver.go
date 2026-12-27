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

package zabbixobject

import (
	"context"
	"fmt"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixsync"
)

// Resolver resolves references to resources to the Zabbix IDs of their objects in an instance.
// A reference resolves when the resource is reconciled in its current generation and ready in
// the instance; otherwise a zabbixsync.DependencyError is returned.
type Resolver struct {
	Reader   client.Reader
	Instance *zabbixv1.ZabbixInstance
}

// HostGroupID resolves a ZabbixHostGroup.
func (r *Resolver) HostGroupID(ctx context.Context, name string) (string, error) {
	_, id, err := resolve(ctx, r, &zabbixv1.ZabbixHostGroup{}, "ZabbixHostGroup", name,
		func(t zabbixv1.ZabbixGroupTargetStatus) string { return t.GroupID })
	return id, err
}

// TemplateGroupID resolves a ZabbixTemplateGroup.
func (r *Resolver) TemplateGroupID(ctx context.Context, name string) (string, error) {
	_, id, err := resolve(ctx, r, &zabbixv1.ZabbixTemplateGroup{}, "ZabbixTemplateGroup", name,
		func(t zabbixv1.ZabbixGroupTargetStatus) string { return t.GroupID })
	return id, err
}

// TemplateID resolves a ZabbixTemplate.
func (r *Resolver) TemplateID(ctx context.Context, name string) (string, error) {
	_, id, err := resolve(ctx, r, &zabbixv1.ZabbixTemplate{}, "ZabbixTemplate", name,
		func(t zabbixv1.ZabbixTemplateTargetStatus) string { return t.TemplateID })
	return id, err
}

// HostID resolves a ZabbixHost.
func (r *Resolver) HostID(ctx context.Context, name string) (string, error) {
	_, id, err := resolve(ctx, r, &zabbixv1.ZabbixHost{}, "ZabbixHost", name,
		func(t zabbixv1.ZabbixHostTargetStatus) string { return t.HostID })
	return id, err
}

// ProxyID resolves a ZabbixProxy.
func (r *Resolver) ProxyID(ctx context.Context, name string) (string, error) {
	_, id, err := resolve(ctx, r, &zabbixv1.ZabbixProxy{}, "ZabbixProxy", name,
		func(t zabbixv1.ZabbixProxyTargetStatus) string { return t.ProxyID })
	return id, err
}

// RoleID resolves a ZabbixRole.
func (r *Resolver) RoleID(ctx context.Context, name string) (string, error) {
	_, id, err := resolve(ctx, r, &zabbixv1.ZabbixRole{}, "ZabbixRole", name,
		func(t zabbixv1.ZabbixRoleTargetStatus) string { return t.RoleID })
	return id, err
}

// UserGroupID resolves a ZabbixUserGroup.
func (r *Resolver) UserGroupID(ctx context.Context, name string) (string, error) {
	_, id, err := resolve(ctx, r, &zabbixv1.ZabbixUserGroup{}, "ZabbixUserGroup", name,
		func(t zabbixv1.ZabbixUserGroupTargetStatus) string { return t.UserGroupID })
	return id, err
}

// UserID resolves a ZabbixUser.
func (r *Resolver) UserID(ctx context.Context, name string) (string, error) {
	_, id, err := resolve(ctx, r, &zabbixv1.ZabbixUser{}, "ZabbixUser", name,
		func(t zabbixv1.ZabbixUserTargetStatus) string { return t.UserID })
	return id, err
}

// MediaType resolves a ZabbixMediaType and returns it with its ID.
func (r *Resolver) MediaType(ctx context.Context, name string) (*zabbixv1.ZabbixMediaType, string, error) {
	return resolve(ctx, r, &zabbixv1.ZabbixMediaType{}, "ZabbixMediaType", name,
		func(t zabbixv1.ZabbixMediaTypeTargetStatus) string { return t.MediaTypeID })
}

// Script resolves a ZabbixScript and returns it with its ID.
func (r *Resolver) Script(ctx context.Context, name string) (*zabbixv1.ZabbixScript, string, error) {
	return resolve(ctx, r, &zabbixv1.ZabbixScript{}, "ZabbixScript", name,
		func(t zabbixv1.ZabbixScriptTargetStatus) string { return t.ScriptID })
}

func resolve[T zabbixsync.Object[S], S zabbixsync.Target[S]](
	ctx context.Context, r *Resolver, obj T, kind, name string, id func(S) string,
) (T, string, error) {
	if err := r.Reader.Get(ctx, client.ObjectKey{Name: name}, obj); err != nil {
		if apierrors.IsNotFound(err) {
			return obj, "", zabbixsync.NewDependencyError("%s %q does not exist", kind, name)
		}
		return obj, "", fmt.Errorf("get %s %q: %w", kind, name, err)
	}
	if !obj.GetDeletionTimestamp().IsZero() {
		return obj, "", zabbixsync.NewDependencyError("%s %q is being deleted", kind, name)
	}
	for _, target := range *obj.GetTargets() {
		status := target.GetTargetStatus()
		if status.ReadyFor(r.Instance, obj.GetGeneration()) && id(target) != "" {
			return obj, id(target), nil
		}
	}
	return obj, "", zabbixsync.NewDependencyError("%s %q is not ready in ZabbixInstance %s/%s",
		kind, name, r.Instance.Namespace, r.Instance.Name)
}
