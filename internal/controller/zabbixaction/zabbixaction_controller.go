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

package zabbixaction

import (
	"context"

	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixobject"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixsync"
)

const (
	actionFinalizer = "zabbix.swisscom.com/action-cleanup"

	// The indexes map the names of referenced resources to the actions that reference them.
	hostGroupRefIndex = "spec.refs.hostGroups"
	hostRefIndex      = "spec.refs.hosts"
	templateRefIndex  = "spec.refs.templates"
	proxyRefIndex     = "spec.refs.proxies"
	mediaTypeRefIndex = "spec.refs.mediaTypes"
	userGroupRefIndex = "spec.refs.userGroups"
	userRefIndex      = "spec.refs.users"
	scriptRefIndex    = "spec.refs.scripts"
)

// ZabbixActionReconciler reconciles a ZabbixAction object.
// The reconciliation is shared with the other Zabbix objects, see package zabbixobject.
type ZabbixActionReconciler zabbixsync.Options

// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixactions,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixactions/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixactions/finalizers,verbs=update
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixhostgroups;zabbixhosts;zabbixtemplates;zabbixproxies,verbs=get;list;watch
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixmediatypes;zabbixusergroups;zabbixusers;zabbixscripts,verbs=get;list;watch
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixinstances,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch

func (r *ZabbixActionReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	return controller.Reconciler(zabbixsync.Options(*r)).Reconcile(ctx, req)
}

// SetupWithManager sets up the controller with the Manager.
func (r *ZabbixActionReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return controller.SetupWithManager(mgr, zabbixsync.Options(*r))
}

var controller = &zabbixobject.Controller[*zabbixv1.ZabbixAction, zabbixv1.ZabbixActionTargetStatus]{
	Name:      "zabbixaction",
	Finalizer: actionFinalizer,
	Kind:      kind,
	NewObject: func() *zabbixv1.ZabbixAction { return &zabbixv1.ZabbixAction{} },
	NewList:   func() client.ObjectList { return &zabbixv1.ZabbixActionList{} },
	Watches: []zabbixobject.Watch{
		watch(&zabbixv1.ZabbixHostGroup{}, hostGroupRefIndex, func(r *references) []string { return r.hostGroups }),
		watch(&zabbixv1.ZabbixHost{}, hostRefIndex, func(r *references) []string { return r.hosts }),
		watch(&zabbixv1.ZabbixTemplate{}, templateRefIndex, func(r *references) []string { return r.templates }),
		watch(&zabbixv1.ZabbixProxy{}, proxyRefIndex, func(r *references) []string { return r.proxies }),
		watch(&zabbixv1.ZabbixMediaType{}, mediaTypeRefIndex, func(r *references) []string { return r.mediaTypes }),
		watch(&zabbixv1.ZabbixUserGroup{}, userGroupRefIndex, func(r *references) []string { return r.userGroups }),
		watch(&zabbixv1.ZabbixUser{}, userRefIndex, func(r *references) []string { return r.users }),
		watch(&zabbixv1.ZabbixScript{}, scriptRefIndex, func(r *references) []string { return r.scripts }),
	},
	Desired:            desired,
	ObjectName:         func(action *zabbixv1.ZabbixAction) string { return action.Spec.Name },
	ID:                 func(target zabbixv1.ZabbixActionTargetStatus) string { return target.ActionID },
	LastSecretChecksum: func(zabbixv1.ZabbixActionTargetStatus) string { return "" },
	Observed: func(target zabbixv1.ZabbixActionTargetStatus, id, _ string) zabbixv1.ZabbixActionTargetStatus {
		target.ActionID = id
		return target
	},
}

func watch(object client.Object, index string, names func(*references) []string) zabbixobject.Watch {
	return zabbixobject.Watch{Object: object, Index: zabbixobject.Index{
		Name: index,
		Extract: func(obj client.Object) []string {
			return zabbixobject.Unique(names(collectReferences(&obj.(*zabbixv1.ZabbixAction).Spec))...)
		},
	}}
}

// references are the names of the resources an action references, by kind.
type references struct {
	hostGroups, hosts, templates, proxies, mediaTypes, userGroups, users, scripts []string
}

func collectReferences(spec *zabbixv1.ZabbixActionSpec) *references {
	r := &references{}
	if spec.Filter != nil {
		for _, condition := range spec.Filter.Conditions {
			if condition.HostGroupRef != nil {
				r.hostGroups = append(r.hostGroups, condition.HostGroupRef.Name)
			}
			if condition.HostRef != nil {
				r.hosts = append(r.hosts, condition.HostRef.Name)
			}
			if condition.TemplateRef != nil {
				r.templates = append(r.templates, condition.TemplateRef.Name)
			}
			if condition.ProxyRef != nil {
				r.proxies = append(r.proxies, condition.ProxyRef.Name)
			}
			if trigger := condition.Trigger; trigger != nil {
				if trigger.HostRef != nil {
					r.hosts = append(r.hosts, trigger.HostRef.Name)
				}
				if trigger.TemplateRef != nil {
					r.templates = append(r.templates, trigger.TemplateRef.Name)
				}
			}
		}
	}
	for _, operations := range [][]zabbixv1.ZabbixActionOperation{spec.Operations, spec.RecoveryOperations, spec.UpdateOperations} {
		for i := range operations {
			r.addOperation(&operations[i])
		}
	}
	return r
}

func (r *references) addOperation(operation *zabbixv1.ZabbixActionOperation) {
	if operation.Message != nil && operation.Message.MediaTypeRef != nil {
		r.mediaTypes = append(r.mediaTypes, operation.Message.MediaTypeRef.Name)
	}
	for _, ref := range operation.UserGroupRefs {
		r.userGroups = append(r.userGroups, ref.Name)
	}
	for _, ref := range operation.UserRefs {
		r.users = append(r.users, ref.Name)
	}
	if operation.ScriptRef != nil {
		r.scripts = append(r.scripts, operation.ScriptRef.Name)
	}
	for _, ref := range operation.CommandHostGroupRefs {
		r.hostGroups = append(r.hostGroups, ref.Name)
	}
	for _, ref := range operation.HostGroupRefs {
		r.hostGroups = append(r.hostGroups, ref.Name)
	}
	for _, ref := range operation.CommandHostRefs {
		r.hosts = append(r.hosts, ref.Name)
	}
	for _, ref := range operation.TemplateRefs {
		r.templates = append(r.templates, ref.Name)
	}
}
