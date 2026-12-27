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
	"slices"
	"testing"

	"sigs.k8s.io/controller-runtime/pkg/client"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixobject"
	fz "github.com/andrejshapal/zabbix-operator/internal/controller/zabbixobject/fakezabbix"
)

const (
	testHostGroup = "linux-servers"
	testTemplate  = "linux-by-agent"
	testOS        = "linux"
	testMediaType = "email"
	testUserGroup = "ops"
	testUser      = "alice"
	testScript    = "restart"
	testTrigger   = "High CPU utilization"
	testTriggerID = "900"

	operationTypeField = "operationtype"
	escPeriodField     = "esc_period"
	conditionTypeField = "conditiontype"
	formulaIDField     = "formulaid"
	operatorField      = "operator"
)

func dependencies(scriptScope zabbixv1.ZabbixScriptScope) []client.Object {
	return []client.Object{
		fz.Ready(&zabbixv1.ZabbixHostGroup{}, testHostGroup, zabbixv1.ZabbixGroupTargetStatus{GroupID: "11"}),
		fz.Ready(&zabbixv1.ZabbixTemplate{}, testTemplate, zabbixv1.ZabbixTemplateTargetStatus{TemplateID: "20"}),
		fz.Ready(&zabbixv1.ZabbixMediaType{}, testMediaType, zabbixv1.ZabbixMediaTypeTargetStatus{MediaTypeID: "1"}),
		fz.Ready(&zabbixv1.ZabbixUserGroup{}, testUserGroup, zabbixv1.ZabbixUserGroupTargetStatus{UserGroupID: "6"}),
		fz.Ready(&zabbixv1.ZabbixUser{}, testUser, zabbixv1.ZabbixUserTargetStatus{UserID: "3"}),
		fz.Ready(&zabbixv1.ZabbixScript{Spec: zabbixv1.ZabbixScriptSpec{Scope: scriptScope}}, testScript,
			zabbixv1.ZabbixScriptTargetStatus{ScriptID: "4"}),
	}
}

func triggerAction() *zabbixv1.ZabbixAction {
	notify := zabbixv1.ZabbixActionOperation{
		Type: zabbixv1.ZabbixActionOperationNotifyAllInvolved, Message: &zabbixv1.ZabbixActionMessage{},
	}
	disabled := false
	stepTo := int32(0)
	return &zabbixv1.ZabbixAction{
		ObjectMeta: fz.ObjectMeta(actionFinalizer),
		Spec: zabbixv1.ZabbixActionSpec{
			ZabbixSyncSpec: fz.SyncSpec(),
			Name:           "Notify ops",
			EventSource:    zabbixv1.ZabbixActionEventSourceTrigger,
			PauseSymptoms:  &disabled,
			Filter: &zabbixv1.ZabbixActionFilter{
				EvalType: zabbixv1.ZabbixActionEvalCustom,
				Formula:  "A and (B or C)",
				Conditions: []zabbixv1.ZabbixActionCondition{
					{Type: zabbixv1.ZabbixActionConditionHostGroup, FormulaID: "A",
						HostGroupRef: &zabbixv1.ZabbixHostGroupReference{Name: testHostGroup}},
					{Type: zabbixv1.ZabbixActionConditionTrigger, FormulaID: "B", Trigger: &zabbixv1.ZabbixTriggerReference{
						TemplateRef: &zabbixv1.ZabbixTemplateReference{Name: testTemplate}, Name: testTrigger}},
					{Type: zabbixv1.ZabbixActionConditionEventTagValue, Operator: "Contains", FormulaID: "C",
						Value: "prod", Value2: "env"},
				},
			},
			Operations: []zabbixv1.ZabbixActionOperation{
				{
					Type: zabbixv1.ZabbixActionOperationSendMessage, EscStepTo: &stepTo,
					Conditions: []zabbixv1.ZabbixActionOperationCondition{{Acknowledged: "NotAcknowledged"}},
					Message: &zabbixv1.ZabbixActionMessage{
						MediaTypeRef: &zabbixv1.ZabbixMediaTypeReference{Name: testMediaType}},
					UserGroupRefs: []zabbixv1.ZabbixUserGroupReference{{Name: testUserGroup}},
					UserRefs:      []zabbixv1.ZabbixUserReference{{Name: testUser}},
				},
				{
					Type: zabbixv1.ZabbixActionOperationGlobalScript, EscStepFrom: 2, EscPeriod: "10m",
					ScriptRef: &zabbixv1.ZabbixScriptReference{Name: testScript}, CommandCurrentHost: true,
				},
			},
			RecoveryOperations: []zabbixv1.ZabbixActionOperation{notify},
			UpdateOperations:   []zabbixv1.ZabbixActionOperation{notify},
		},
	}
}

func setup(t *testing.T, triggers int, objects ...client.Object) (*fz.Server, *ZabbixActionReconciler) {
	t.Helper()
	server := fz.NewServer().Register(kind)
	server.Methods["trigger.get"] = func(params any) (any, error) {
		p := params.(map[string]any)
		if !slices.Equal(p["templateids"].([]any), []any{"20"}) {
			t.Errorf("trigger.get params %v, want the ID of the referenced template", p)
		}
		found := make([]any, 0, triggers)
		for range triggers {
			found = append(found, map[string]any{"triggerid": testTriggerID})
		}
		return found, nil
	}
	kubeClient := fz.NewClient(t, &zabbixv1.ZabbixAction{}, controller.Watches, objects...)
	return server, &ZabbixActionReconciler{
		Client: kubeClient, Scheme: kubeClient.Scheme(), OperatorNamespace: fz.OperatorNamespace, NewCaller: server.NewCaller,
	}
}

func TestReconcileTriggerAction(t *testing.T) {
	server, reconciler := setup(t, 1, append(dependencies(zabbixv1.ZabbixScriptScopeActionOperation), triggerAction())...)
	if err := fz.Reconcile(t, reconciler); err != nil {
		t.Fatal(err)
	}
	created := server.Created(t, "action")
	notify := func(operationType string) []any {
		return []any{zabbixobject.Object{operationTypeField: operationType,
			"opmessage": zabbixobject.Object{"default_msg": "1", "mediatypeid": "0"}}}
	}
	want := zabbixobject.Object{
		"name": "Notify ops", "eventsource": "0", "status": "0", escPeriodField: "1h",
		"pause_symptoms": "0", "pause_suppressed": "1", "notify_if_canceled": "1",
		"filter": zabbixobject.Object{
			evalTypeField: "3", "formula": "A and (B or C)",
			"conditions": []any{
				zabbixobject.Object{conditionTypeField: "0", operatorField: "0", zabbixobject.ValueProperty: "11", formulaIDField: "A"},
				zabbixobject.Object{conditionTypeField: "2", operatorField: "0", zabbixobject.ValueProperty: testTriggerID, formulaIDField: "B"},
				zabbixobject.Object{conditionTypeField: "26", operatorField: "2", zabbixobject.ValueProperty: "prod", "value2": "env", formulaIDField: "C"},
			},
		},
		"operations": []any{
			zabbixobject.Object{
				operationTypeField: "0", escPeriodField: "0s", "esc_step_from": "1", "esc_step_to": "0", evalTypeField: "0",
				"opconditions":  []any{zabbixobject.Object{conditionTypeField: "14", operatorField: "0", zabbixobject.ValueProperty: "0"}},
				"opmessage":     zabbixobject.Object{"default_msg": "1", "mediatypeid": "1"},
				"opmessage_grp": []any{zabbixobject.Object{"usrgrpid": "6"}},
				"opmessage_usr": []any{zabbixobject.Object{"userid": "3"}},
			},
			zabbixobject.Object{
				operationTypeField: "1", escPeriodField: "10m", "esc_step_from": "2", "esc_step_to": "1",
				"opcommand":     zabbixobject.Object{"scriptid": "4"},
				"opcommand_grp": []any{},
				"opcommand_hst": []any{zabbixobject.Object{"hostid": "0"}},
			},
		},
		"recovery_operations": notify("11"),
		"update_operations":   notify("12"),
	}
	if diff := zabbixobject.Diff(want, created); len(diff) > 0 {
		t.Fatalf("create params %v differ in %v", created, diff)
	}
	if err := fz.Reconcile(t, reconciler); err != nil || server.Writes() != 1 {
		t.Fatalf("second reconcile returned %v with %d writes, want no further write", err, server.Writes())
	}
	action := fz.Get(t, reconciler.Client, &zabbixv1.ZabbixAction{})
	if target := fz.Target(t, action); !target.Ready || target.ActionID == "" {
		t.Fatalf("got target %+v, want ready with an ID", target)
	}

	fz.Delete(t, reconciler.Client, reconciler, &zabbixv1.ZabbixAction{})
	if len(server.Objects("action")) != 0 {
		t.Fatal("action was not deleted from Zabbix")
	}
}

func TestReconcileAutoregistrationAction(t *testing.T) {
	action := &zabbixv1.ZabbixAction{
		ObjectMeta: fz.ObjectMeta(actionFinalizer),
		Spec: zabbixv1.ZabbixActionSpec{
			ZabbixSyncSpec: fz.SyncSpec(),
			Name:           "Register Linux hosts",
			EventSource:    zabbixv1.ZabbixActionEventSourceAutoregistration,
			Filter: &zabbixv1.ZabbixActionFilter{Conditions: []zabbixv1.ZabbixActionCondition{
				{Type: zabbixv1.ZabbixActionConditionHostMetadata, Operator: "Contains", Value: testOS},
			}},
			Operations: []zabbixv1.ZabbixActionOperation{
				{Type: zabbixv1.ZabbixActionOperationAddHost},
				{Type: zabbixv1.ZabbixActionOperationAddToHostGroup,
					HostGroupRefs: []zabbixv1.ZabbixHostGroupReference{{Name: testHostGroup}}},
				{Type: zabbixv1.ZabbixActionOperationLinkTemplate,
					TemplateRefs: []zabbixv1.ZabbixTemplateReference{{Name: testTemplate}}},
				{Type: zabbixv1.ZabbixActionOperationSetHostInventoryMode, InventoryMode: "Automatic"},
				{Type: zabbixv1.ZabbixActionOperationAddHostTags, Tags: []zabbixv1.ZabbixTag{{Tag: "os", Value: testOS}}},
			},
		},
	}
	server, reconciler := setup(t, 0, append(dependencies(zabbixv1.ZabbixScriptScopeActionOperation), action)...)
	if err := fz.Reconcile(t, reconciler); err != nil {
		t.Fatal(err)
	}
	created := server.Created(t, "action")
	want := zabbixobject.Object{
		"eventsource": "2",
		"filter": zabbixobject.Object{evalTypeField: "0", "conditions": []any{
			zabbixobject.Object{conditionTypeField: "24", operatorField: "2", zabbixobject.ValueProperty: testOS},
		}},
		"operations": []any{
			zabbixobject.Object{operationTypeField: "2"},
			zabbixobject.Object{operationTypeField: "4", "opgroup": []any{zabbixobject.Object{"groupid": "11"}}},
			zabbixobject.Object{operationTypeField: "6", "optemplate": []any{zabbixobject.Object{"templateid": "20"}}},
			zabbixobject.Object{operationTypeField: "10", "opinventory": zabbixobject.Object{"inventory_mode": "1"}},
			zabbixobject.Object{operationTypeField: "13", "optag": []any{zabbixobject.Object{"tag": "os", zabbixobject.ValueProperty: testOS}}},
		},
	}
	if diff := zabbixobject.Diff(want, created); len(diff) > 0 {
		t.Fatalf("create params %v differ in %v", created, diff)
	}
	for _, field := range []string{escPeriodField, "pause_symptoms", "recovery_operations", "update_operations"} {
		if _, ok := created[field]; ok {
			t.Fatalf("create params %v set %s, which autoregistration actions do not support", created, field)
		}
	}
	for _, operation := range created["operations"].([]any) {
		if _, ok := operation.(map[string]any)[escPeriodField]; ok {
			t.Fatalf("operation %v sets escalation properties", operation)
		}
	}
}

func TestReconcileActionDependencyNotReady(t *testing.T) {
	tests := []struct {
		name        string
		triggers    int
		scriptScope zabbixv1.ZabbixScriptScope
	}{
		{name: "trigger name is not unique", triggers: 2, scriptScope: zabbixv1.ZabbixScriptScopeActionOperation},
		{name: "trigger does not exist", triggers: 0, scriptScope: zabbixv1.ZabbixScriptScopeActionOperation},
		{name: "script cannot be used by actions", triggers: 1, scriptScope: zabbixv1.ZabbixScriptScopeManualHostAction},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server, reconciler := setup(t, test.triggers, append(dependencies(test.scriptScope), triggerAction())...)
			if err := fz.Reconcile(t, reconciler); err != nil {
				t.Fatal(err)
			}
			action := fz.Get(t, reconciler.Client, &zabbixv1.ZabbixAction{})
			if server.Writes() != 0 || fz.ReadyReason(action) != "DependencyNotReady" {
				t.Fatalf("got %d writes and reason %q, want DependencyNotReady", server.Writes(), fz.ReadyReason(action))
			}
		})
	}
}

func TestCollectReferences(t *testing.T) {
	got := collectReferences(&triggerAction().Spec)
	want := &references{
		hostGroups: []string{testHostGroup}, templates: []string{testTemplate}, mediaTypes: []string{testMediaType},
		userGroups: []string{testUserGroup}, users: []string{testUser}, scripts: []string{testScript},
	}
	for name, lists := range map[string][2][]string{
		"hostGroups": {got.hostGroups, want.hostGroups}, "hosts": {got.hosts, want.hosts},
		"templates": {got.templates, want.templates}, "proxies": {got.proxies, want.proxies},
		"mediaTypes": {got.mediaTypes, want.mediaTypes}, "userGroups": {got.userGroups, want.userGroups},
		"users": {got.users, want.users}, "scripts": {got.scripts, want.scripts},
	} {
		if !slices.Equal(lists[0], lists[1]) {
			t.Errorf("%s = %v, want %v", name, lists[0], lists[1])
		}
	}
}
