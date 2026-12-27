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
	"fmt"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixobject"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixsync"
)

const (
	groupIDField    = "groupid"
	hostIDField     = zabbixobject.HostIDProperty
	evalTypeField   = "evaltype"
	conditionsField = "conditions"
)

var kind = zabbixobject.Kind{
	Method:      "action",
	Description: "action",
	IDField:     "actionid",
	NameField:   zabbixobject.NameProperty,
	GetParams: map[string]any{
		"selectFilter":             zabbixobject.Extend,
		"selectOperations":         zabbixobject.Extend,
		"selectRecoveryOperations": zabbixobject.Extend,
		"selectUpdateOperations":   zabbixobject.Extend,
	},
}

var eventSources = map[zabbixv1.ZabbixActionEventSource]int{
	zabbixv1.ZabbixActionEventSourceTrigger:          0,
	zabbixv1.ZabbixActionEventSourceDiscovery:        1,
	zabbixv1.ZabbixActionEventSourceAutoregistration: 2,
	zabbixv1.ZabbixActionEventSourceInternal:         3,
}

var evalTypes = map[zabbixv1.ZabbixActionEvalType]int{
	zabbixv1.ZabbixActionEvalAndOr:  0,
	zabbixv1.ZabbixActionEvalAnd:    1,
	zabbixv1.ZabbixActionEvalOr:     2,
	zabbixv1.ZabbixActionEvalCustom: 3,
}

var conditionTypes = map[zabbixv1.ZabbixActionConditionType]int{
	zabbixv1.ZabbixActionConditionHostGroup:             0,
	zabbixv1.ZabbixActionConditionHost:                  1,
	zabbixv1.ZabbixActionConditionTrigger:               2,
	zabbixv1.ZabbixActionConditionEventName:             3,
	zabbixv1.ZabbixActionConditionTriggerSeverity:       4,
	zabbixv1.ZabbixActionConditionTimePeriod:            6,
	zabbixv1.ZabbixActionConditionHostIP:                7,
	zabbixv1.ZabbixActionConditionDiscoveredServiceType: 8,
	zabbixv1.ZabbixActionConditionDiscoveredServicePort: 9,
	zabbixv1.ZabbixActionConditionDiscoveryStatus:       10,
	zabbixv1.ZabbixActionConditionUptimeDowntime:        11,
	zabbixv1.ZabbixActionConditionReceivedValue:         12,
	zabbixv1.ZabbixActionConditionHostTemplate:          13,
	zabbixv1.ZabbixActionConditionProblemSuppressed:     16,
	zabbixv1.ZabbixActionConditionProxy:                 20,
	zabbixv1.ZabbixActionConditionDiscoveryObject:       21,
	zabbixv1.ZabbixActionConditionHostName:              22,
	zabbixv1.ZabbixActionConditionEventType:             23,
	zabbixv1.ZabbixActionConditionHostMetadata:          24,
	zabbixv1.ZabbixActionConditionEventTag:              25,
	zabbixv1.ZabbixActionConditionEventTagValue:         26,
}

var operators = map[zabbixv1.ZabbixActionOperator]int{
	"Equals": 0, "NotEquals": 1, "Contains": 2, "NotContains": 3, "In": 4, "GreaterOrEquals": 5,
	"LessOrEquals": 6, "NotIn": 7, "Matches": 8, "NotMatches": 9, "Yes": 10, "No": 11,
}

var operationTypes = map[zabbixv1.ZabbixActionOperationType]int{
	zabbixv1.ZabbixActionOperationSendMessage:          0,
	zabbixv1.ZabbixActionOperationGlobalScript:         1,
	zabbixv1.ZabbixActionOperationAddHost:              2,
	zabbixv1.ZabbixActionOperationRemoveHost:           3,
	zabbixv1.ZabbixActionOperationAddToHostGroup:       4,
	zabbixv1.ZabbixActionOperationRemoveFromHostGroup:  5,
	zabbixv1.ZabbixActionOperationLinkTemplate:         6,
	zabbixv1.ZabbixActionOperationUnlinkTemplate:       7,
	zabbixv1.ZabbixActionOperationEnableHost:           8,
	zabbixv1.ZabbixActionOperationDisableHost:          9,
	zabbixv1.ZabbixActionOperationSetHostInventoryMode: 10,
	zabbixv1.ZabbixActionOperationAddHostTags:          13,
	zabbixv1.ZabbixActionOperationRemoveHostTags:       14,
}

// operationKind distinguishes operations, recovery operations and update operations.
type operationKind int

const (
	problemOperation operationKind = iota
	recoveryOperation
	updateOperation
)

// notifyAllInvolved are the operation types of NotifyAllInvolved by operation kind.
var notifyAllInvolved = map[operationKind]int{recoveryOperation: 11, updateOperation: 12}

type builder struct {
	c      *zabbixobject.Context
	source zabbixv1.ZabbixActionEventSource
}

func desired(ctx context.Context, c *zabbixobject.Context, action *zabbixv1.ZabbixAction) (*zabbixobject.Desired, error) {
	spec := &action.Spec
	b := &builder{c: c, source: spec.EventSource}
	params := zabbixobject.Object{
		zabbixobject.NameProperty:   spec.Name,
		zabbixobject.StatusProperty: zabbixobject.Status(spec.Status, zabbixv1.ZabbixAccessEnabled),
	}
	escalates := b.escalates()
	if escalates {
		params["esc_period"] = zabbixobject.Or(spec.EscPeriod, "1h")
	}
	if spec.EventSource == zabbixv1.ZabbixActionEventSourceTrigger {
		params["pause_symptoms"] = zabbixobject.FlagOr(spec.PauseSymptoms, true)
		params["pause_suppressed"] = zabbixobject.FlagOr(spec.PauseSuppressed, true)
		params["notify_if_canceled"] = zabbixobject.FlagOr(spec.NotifyIfCanceled, true)
	}
	filter, err := b.filter(ctx, spec.Filter)
	if err != nil {
		return nil, err
	}
	params["filter"] = filter
	if params["operations"], err = b.operations(ctx, spec.Operations, problemOperation); err != nil {
		return nil, err
	}
	if escalates {
		if params["recovery_operations"], err = b.operations(ctx, spec.RecoveryOperations, recoveryOperation); err != nil {
			return nil, err
		}
	}
	if spec.EventSource == zabbixv1.ZabbixActionEventSourceTrigger {
		if params["update_operations"], err = b.operations(ctx, spec.UpdateOperations, updateOperation); err != nil {
			return nil, err
		}
	}
	return &zabbixobject.Desired{
		Name:         spec.Name,
		Params:       params,
		CreateParams: zabbixobject.Object{"eventsource": eventSources[spec.EventSource]},
	}, nil
}

// escalates reports whether the event source supports escalations and recovery operations.
func (b *builder) escalates() bool {
	return b.source == zabbixv1.ZabbixActionEventSourceTrigger || b.source == zabbixv1.ZabbixActionEventSourceInternal
}

func (b *builder) filter(ctx context.Context, filter *zabbixv1.ZabbixActionFilter) (zabbixobject.Object, error) {
	if filter == nil {
		filter = &zabbixv1.ZabbixActionFilter{}
	}
	evalType := zabbixobject.Or(filter.EvalType, zabbixv1.ZabbixActionEvalAndOr)
	conditions := make([]any, 0, len(filter.Conditions))
	for i := range filter.Conditions {
		condition, err := b.condition(ctx, &filter.Conditions[i], evalType == zabbixv1.ZabbixActionEvalCustom)
		if err != nil {
			return nil, err
		}
		conditions = append(conditions, condition)
	}
	result := zabbixobject.Object{evalTypeField: evalTypes[evalType], conditionsField: conditions}
	if evalType == zabbixv1.ZabbixActionEvalCustom {
		result["formula"] = filter.Formula
	}
	return result, nil
}

func (b *builder) condition(ctx context.Context, condition *zabbixv1.ZabbixActionCondition, custom bool) (zabbixobject.Object, error) {
	value := condition.Value
	var err error
	switch {
	case condition.HostGroupRef != nil:
		value, err = b.c.Resolver.HostGroupID(ctx, condition.HostGroupRef.Name)
	case condition.HostRef != nil:
		value, err = b.c.Resolver.HostID(ctx, condition.HostRef.Name)
	case condition.TemplateRef != nil:
		value, err = b.c.Resolver.TemplateID(ctx, condition.TemplateRef.Name)
	case condition.ProxyRef != nil:
		value, err = b.c.Resolver.ProxyID(ctx, condition.ProxyRef.Name)
	case condition.Trigger != nil:
		value, err = b.triggerID(ctx, condition.Trigger)
	}
	if err != nil {
		return nil, err
	}
	result := zabbixobject.Object{
		"conditiontype":            conditionTypes[condition.Type],
		"operator":                 operators[zabbixobject.Or(condition.Operator, "Equals")],
		zabbixobject.ValueProperty: value,
	}
	if condition.Type == zabbixv1.ZabbixActionConditionEventTagValue {
		result["value2"] = condition.Value2
	}
	if custom {
		result["formulaid"] = condition.FormulaID
	}
	return result, nil
}

// triggerID resolves a trigger by its name on the host or template of a reference.
func (b *builder) triggerID(ctx context.Context, ref *zabbixv1.ZabbixTriggerReference) (string, error) {
	params := map[string]any{
		zabbixobject.OutputProperty: []string{"triggerid", zabbixobject.DescriptionProperty},
		"filter":                    map[string]any{zabbixobject.DescriptionProperty: []string{ref.Name}},
	}
	var owner string
	switch {
	case ref.HostRef != nil:
		id, err := b.c.Resolver.HostID(ctx, ref.HostRef.Name)
		if err != nil {
			return "", err
		}
		params["hostids"] = []string{id}
		owner = fmt.Sprintf("ZabbixHost %q", ref.HostRef.Name)
	case ref.TemplateRef != nil:
		id, err := b.c.Resolver.TemplateID(ctx, ref.TemplateRef.Name)
		if err != nil {
			return "", err
		}
		params["templateids"] = []string{id}
		owner = fmt.Sprintf("ZabbixTemplate %q", ref.TemplateRef.Name)
	default:
		return "", fmt.Errorf("trigger %q requires hostRef or templateRef", ref.Name)
	}
	var triggers []struct {
		TriggerID string `json:"triggerid"`
	}
	if err := b.c.Caller.Call(ctx, "trigger.get", params, &triggers); err != nil {
		return "", fmt.Errorf("get trigger %q of %s: %w", ref.Name, owner, err)
	}
	if len(triggers) != 1 {
		return "", zabbixsync.NewDependencyError("%s has %d triggers named %q in ZabbixInstance %s/%s, expected one",
			owner, len(triggers), ref.Name, b.c.Resolver.Instance.Namespace, b.c.Resolver.Instance.Name)
	}
	return triggers[0].TriggerID, nil
}

func (b *builder) operations(ctx context.Context, operations []zabbixv1.ZabbixActionOperation, kind operationKind) ([]any, error) {
	list := make([]any, 0, len(operations))
	for i := range operations {
		operation, err := b.operation(ctx, &operations[i], kind)
		if err != nil {
			return nil, err
		}
		list = append(list, operation)
	}
	return list, nil
}

func (b *builder) operation(ctx context.Context, operation *zabbixv1.ZabbixActionOperation, kind operationKind) (zabbixobject.Object, error) {
	operationType, ok := operationTypes[operation.Type]
	if operation.Type == zabbixv1.ZabbixActionOperationNotifyAllInvolved {
		operationType, ok = notifyAllInvolved[kind]
	}
	if !ok {
		return nil, fmt.Errorf("operation type %s is not supported", operation.Type)
	}
	result := zabbixobject.Object{"operationtype": operationType}
	if kind == problemOperation && b.escalates() {
		result["esc_period"] = zabbixobject.Or(operation.EscPeriod, "0s")
		result["esc_step_from"] = zabbixobject.Or(operation.EscStepFrom, 1)
		stepTo := int32(1)
		if operation.EscStepTo != nil {
			stepTo = *operation.EscStepTo
		}
		result["esc_step_to"] = stepTo
	}
	if kind == problemOperation && b.source == zabbixv1.ZabbixActionEventSourceTrigger {
		result[evalTypeField] = evalTypes[zabbixobject.Or(operation.EvalType, zabbixv1.ZabbixActionEvalAndOr)]
		conditions := make([]any, 0, len(operation.Conditions))
		for _, condition := range operation.Conditions {
			conditions = append(conditions, zabbixobject.Object{
				"conditiontype":            14,
				"operator":                 0,
				zabbixobject.ValueProperty: zabbixobject.Flag(condition.Acknowledged == "Acknowledged"),
			})
		}
		result["opconditions"] = conditions
	}
	if err := b.operationDetails(ctx, operation, result); err != nil {
		return nil, err
	}
	return result, nil
}

func (b *builder) operationDetails(ctx context.Context, operation *zabbixv1.ZabbixActionOperation, result zabbixobject.Object) error {
	var err error
	if operation.Message != nil {
		if result["opmessage"], err = b.message(ctx, operation.Message); err != nil {
			return err
		}
	}
	if operation.Type == zabbixv1.ZabbixActionOperationSendMessage {
		if result["opmessage_grp"], err = resolveAll(operation.UserGroupRefs, "usrgrpid",
			func(ref zabbixv1.ZabbixUserGroupReference) (string, error) {
				return b.c.Resolver.UserGroupID(ctx, ref.Name)
			}); err != nil {
			return err
		}
		if result["opmessage_usr"], err = resolveAll(operation.UserRefs, zabbixobject.UserIDProperty,
			func(ref zabbixv1.ZabbixUserReference) (string, error) { return b.c.Resolver.UserID(ctx, ref.Name) }); err != nil {
			return err
		}
	}
	switch operation.Type {
	case zabbixv1.ZabbixActionOperationGlobalScript:
		return b.command(ctx, operation, result)
	case zabbixv1.ZabbixActionOperationAddToHostGroup, zabbixv1.ZabbixActionOperationRemoveFromHostGroup:
		result["opgroup"], err = resolveAll(operation.HostGroupRefs, groupIDField,
			func(ref zabbixv1.ZabbixHostGroupReference) (string, error) {
				return b.c.Resolver.HostGroupID(ctx, ref.Name)
			})
	case zabbixv1.ZabbixActionOperationLinkTemplate, zabbixv1.ZabbixActionOperationUnlinkTemplate:
		result["optemplate"], err = resolveAll(operation.TemplateRefs, "templateid",
			func(ref zabbixv1.ZabbixTemplateReference) (string, error) {
				return b.c.Resolver.TemplateID(ctx, ref.Name)
			})
	case zabbixv1.ZabbixActionOperationSetHostInventoryMode:
		result["opinventory"] = zabbixobject.Object{"inventory_mode": zabbixobject.Flag(operation.InventoryMode == "Automatic")}
	case zabbixv1.ZabbixActionOperationAddHostTags, zabbixv1.ZabbixActionOperationRemoveHostTags:
		tags := make([]any, 0, len(operation.Tags))
		for _, tag := range operation.Tags {
			tags = append(tags, zabbixobject.Object{"tag": tag.Tag, zabbixobject.ValueProperty: tag.Value})
		}
		result["optag"] = tags
	}
	return err
}

func (b *builder) message(ctx context.Context, message *zabbixv1.ZabbixActionMessage) (zabbixobject.Object, error) {
	defaultMessage := message.DefaultMessage == nil || *message.DefaultMessage
	result := zabbixobject.Object{"default_msg": zabbixobject.Flag(defaultMessage), "mediatypeid": "0"}
	if !defaultMessage {
		result["subject"] = message.Subject
		result["message"] = message.Message
	}
	if message.MediaTypeRef != nil {
		_, id, err := b.c.Resolver.MediaType(ctx, message.MediaTypeRef.Name)
		if err != nil {
			return nil, err
		}
		result["mediatypeid"] = id
	}
	return result, nil
}

func (b *builder) command(ctx context.Context, operation *zabbixv1.ZabbixActionOperation, result zabbixobject.Object) error {
	script, id, err := b.c.Resolver.Script(ctx, operation.ScriptRef.Name)
	if err != nil {
		return err
	}
	if script.Spec.Scope != zabbixv1.ZabbixScriptScopeActionOperation {
		return zabbixsync.NewDependencyError("ZabbixScript %q does not have scope ActionOperation", operation.ScriptRef.Name)
	}
	result["opcommand"] = zabbixobject.Object{"scriptid": id}
	if result["opcommand_grp"], err = resolveAll(operation.CommandHostGroupRefs, groupIDField,
		func(ref zabbixv1.ZabbixHostGroupReference) (string, error) {
			return b.c.Resolver.HostGroupID(ctx, ref.Name)
		}); err != nil {
		return err
	}
	hosts, err := resolveAll(operation.CommandHostRefs, hostIDField,
		func(ref zabbixv1.ZabbixHostReference) (string, error) { return b.c.Resolver.HostID(ctx, ref.Name) })
	if err != nil {
		return err
	}
	if operation.CommandCurrentHost {
		// Host ID 0 is the host of the event.
		hosts = append(hosts, zabbixobject.Object{hostIDField: "0"})
	}
	result["opcommand_hst"] = hosts
	return nil
}

func resolveAll[R any](refs []R, field string, resolve func(R) (string, error)) ([]any, error) {
	list := make([]any, 0, len(refs))
	for _, ref := range refs {
		id, err := resolve(ref)
		if err != nil {
			return nil, err
		}
		list = append(list, zabbixobject.Object{field: id})
	}
	return list, nil
}
