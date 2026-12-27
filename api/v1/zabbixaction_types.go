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

package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// ZabbixActionEventSource is the type of events an action handles. Service actions are not supported.
// +kubebuilder:validation:Enum=Trigger;Discovery;Autoregistration;Internal
type ZabbixActionEventSource string

// Values of ZabbixActionEventSource.
const (
	ZabbixActionEventSourceTrigger          ZabbixActionEventSource = "Trigger"
	ZabbixActionEventSourceDiscovery        ZabbixActionEventSource = "Discovery"
	ZabbixActionEventSourceAutoregistration ZabbixActionEventSource = "Autoregistration"
	ZabbixActionEventSourceInternal         ZabbixActionEventSource = "Internal"
)

// ZabbixActionEvalType is the evaluation method of action or operation conditions.
// +kubebuilder:validation:Enum=AndOr;And;Or;Custom
type ZabbixActionEvalType string

// Values of ZabbixActionEvalType.
const (
	ZabbixActionEvalAndOr  ZabbixActionEvalType = "AndOr"
	ZabbixActionEvalAnd    ZabbixActionEvalType = "And"
	ZabbixActionEvalOr     ZabbixActionEvalType = "Or"
	ZabbixActionEvalCustom ZabbixActionEvalType = "Custom"
)

// ZabbixActionConditionType is the type of an action filter condition. Network discovery rule
// and check conditions are not supported.
// +kubebuilder:validation:Enum=HostGroup;Host;Trigger;EventName;TriggerSeverity;TimePeriod;HostIP;DiscoveredServiceType;DiscoveredServicePort;DiscoveryStatus;UptimeDowntime;ReceivedValue;HostTemplate;ProblemSuppressed;Proxy;DiscoveryObject;HostName;EventType;HostMetadata;EventTag;EventTagValue
type ZabbixActionConditionType string

// Values of ZabbixActionConditionType.
const (
	ZabbixActionConditionHostGroup             ZabbixActionConditionType = "HostGroup"
	ZabbixActionConditionHost                  ZabbixActionConditionType = "Host"
	ZabbixActionConditionTrigger               ZabbixActionConditionType = "Trigger"
	ZabbixActionConditionEventName             ZabbixActionConditionType = "EventName"
	ZabbixActionConditionTriggerSeverity       ZabbixActionConditionType = "TriggerSeverity"
	ZabbixActionConditionTimePeriod            ZabbixActionConditionType = "TimePeriod"
	ZabbixActionConditionHostIP                ZabbixActionConditionType = "HostIP"
	ZabbixActionConditionDiscoveredServiceType ZabbixActionConditionType = "DiscoveredServiceType"
	ZabbixActionConditionDiscoveredServicePort ZabbixActionConditionType = "DiscoveredServicePort"
	ZabbixActionConditionDiscoveryStatus       ZabbixActionConditionType = "DiscoveryStatus"
	ZabbixActionConditionUptimeDowntime        ZabbixActionConditionType = "UptimeDowntime"
	ZabbixActionConditionReceivedValue         ZabbixActionConditionType = "ReceivedValue"
	ZabbixActionConditionHostTemplate          ZabbixActionConditionType = "HostTemplate"
	ZabbixActionConditionProblemSuppressed     ZabbixActionConditionType = "ProblemSuppressed"
	ZabbixActionConditionProxy                 ZabbixActionConditionType = "Proxy"
	ZabbixActionConditionDiscoveryObject       ZabbixActionConditionType = "DiscoveryObject"
	ZabbixActionConditionHostName              ZabbixActionConditionType = "HostName"
	ZabbixActionConditionEventType             ZabbixActionConditionType = "EventType"
	ZabbixActionConditionHostMetadata          ZabbixActionConditionType = "HostMetadata"
	ZabbixActionConditionEventTag              ZabbixActionConditionType = "EventTag"
	ZabbixActionConditionEventTagValue         ZabbixActionConditionType = "EventTagValue"
)

// ZabbixActionOperator is the operator of an action condition.
// +kubebuilder:validation:Enum=Equals;NotEquals;Contains;NotContains;In;GreaterOrEquals;LessOrEquals;NotIn;Matches;NotMatches;Yes;No
type ZabbixActionOperator string

// ZabbixActionOperationType is the type of an action operation. NotifyAllInvolved is supported by
// recovery and update operations only.
// +kubebuilder:validation:Enum=SendMessage;GlobalScript;AddHost;RemoveHost;AddToHostGroup;RemoveFromHostGroup;LinkTemplate;UnlinkTemplate;EnableHost;DisableHost;SetHostInventoryMode;AddHostTags;RemoveHostTags;NotifyAllInvolved
type ZabbixActionOperationType string

// Values of ZabbixActionOperationType.
const (
	ZabbixActionOperationSendMessage          ZabbixActionOperationType = "SendMessage"
	ZabbixActionOperationGlobalScript         ZabbixActionOperationType = "GlobalScript"
	ZabbixActionOperationAddHost              ZabbixActionOperationType = "AddHost"
	ZabbixActionOperationRemoveHost           ZabbixActionOperationType = "RemoveHost"
	ZabbixActionOperationAddToHostGroup       ZabbixActionOperationType = "AddToHostGroup"
	ZabbixActionOperationRemoveFromHostGroup  ZabbixActionOperationType = "RemoveFromHostGroup"
	ZabbixActionOperationLinkTemplate         ZabbixActionOperationType = "LinkTemplate"
	ZabbixActionOperationUnlinkTemplate       ZabbixActionOperationType = "UnlinkTemplate"
	ZabbixActionOperationEnableHost           ZabbixActionOperationType = "EnableHost"
	ZabbixActionOperationDisableHost          ZabbixActionOperationType = "DisableHost"
	ZabbixActionOperationSetHostInventoryMode ZabbixActionOperationType = "SetHostInventoryMode"
	ZabbixActionOperationAddHostTags          ZabbixActionOperationType = "AddHostTags"
	ZabbixActionOperationRemoveHostTags       ZabbixActionOperationType = "RemoveHostTags"
	ZabbixActionOperationNotifyAllInvolved    ZabbixActionOperationType = "NotifyAllInvolved"
)

// ZabbixActionInventoryMode is the host inventory mode set by an action operation.
// +kubebuilder:validation:Enum=Manual;Automatic
type ZabbixActionInventoryMode string

// ZabbixAcknowledgement is the acknowledgement state matched by an operation condition.
// +kubebuilder:validation:Enum=Acknowledged;NotAcknowledged
type ZabbixAcknowledgement string

// ZabbixHostReference refers to a ZabbixHost resource.
type ZabbixHostReference struct {
	// Name is the name of the ZabbixHost resource. The host must be reconciled to every
	// ZabbixInstance the referencing object is synchronized to.
	// +kubebuilder:validation:MinLength=1
	// +required
	Name string `json:"name"`
}

// ZabbixTriggerReference identifies a trigger by its name (description) on a host or template.
// The trigger name must be unique on the host or template.
// +kubebuilder:validation:XValidation:rule="has(self.hostRef) != has(self.templateRef)",message="exactly one of hostRef and templateRef must be set"
type ZabbixTriggerReference struct {
	// HostRef refers to the ZabbixHost resource of the trigger.
	// +optional
	HostRef *ZabbixHostReference `json:"hostRef,omitempty"`

	// TemplateRef refers to the ZabbixTemplate resource of the trigger.
	// +optional
	TemplateRef *ZabbixTemplateReference `json:"templateRef,omitempty"`

	// Name is the name of the trigger (the name field of Zabbix exports).
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=255
	// +required
	Name string `json:"name"`
}

// ZabbixActionCondition is a condition of an action filter. Conditions on host groups, hosts,
// templates, proxies and triggers use references; other conditions use value with the value
// format of the Zabbix API, e.g. 4 for TriggerSeverity High.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/action/object#action-filter-condition
// +kubebuilder:validation:XValidation:rule="(self.type == 'HostGroup') == has(self.hostGroupRef)",message="hostGroupRef is required for HostGroup conditions and cannot be set otherwise"
// +kubebuilder:validation:XValidation:rule="(self.type == 'Host') == has(self.hostRef)",message="hostRef is required for Host conditions and cannot be set otherwise"
// +kubebuilder:validation:XValidation:rule="(self.type == 'HostTemplate') == has(self.templateRef)",message="templateRef is required for HostTemplate conditions and cannot be set otherwise"
// +kubebuilder:validation:XValidation:rule="(self.type == 'Proxy') == has(self.proxyRef)",message="proxyRef is required for Proxy conditions and cannot be set otherwise"
// +kubebuilder:validation:XValidation:rule="(self.type == 'Trigger') == has(self.trigger)",message="trigger is required for Trigger conditions and cannot be set otherwise"
// +kubebuilder:validation:XValidation:rule="!(self.type in ['HostGroup', 'Host', 'HostTemplate', 'Proxy', 'Trigger', 'ProblemSuppressed']) || !has(self.value)",message="value cannot be set for conditions with references and ProblemSuppressed conditions"
// +kubebuilder:validation:XValidation:rule="(self.type == 'EventTagValue') == has(self.value2)",message="value2 is required for EventTagValue conditions and cannot be set otherwise"
type ZabbixActionCondition struct {
	// Type is the type of the condition.
	// +required
	Type ZabbixActionConditionType `json:"type"`

	// Operator is the condition operator.
	// +kubebuilder:default=Equals
	// +optional
	Operator ZabbixActionOperator `json:"operator,omitempty"`

	// Value is the value to compare with, for conditions without references.
	// +kubebuilder:validation:MaxLength=255
	// +optional
	Value string `json:"value,omitempty"`

	// Value2 is the tag name of EventTagValue conditions.
	// +kubebuilder:validation:MaxLength=255
	// +optional
	Value2 string `json:"value2,omitempty"`

	// FormulaID references the condition from a custom filter formula. Required with evalType Custom.
	// +kubebuilder:validation:Pattern=`^[A-Z]+$`
	// +kubebuilder:validation:MaxLength=8
	// +optional
	FormulaID string `json:"formulaID,omitempty"`

	// HostGroupRef refers to the ZabbixHostGroup resource of a HostGroup condition.
	// +optional
	HostGroupRef *ZabbixHostGroupReference `json:"hostGroupRef,omitempty"`

	// HostRef refers to the ZabbixHost resource of a Host condition.
	// +optional
	HostRef *ZabbixHostReference `json:"hostRef,omitempty"`

	// TemplateRef refers to the ZabbixTemplate resource of a HostTemplate condition.
	// +optional
	TemplateRef *ZabbixTemplateReference `json:"templateRef,omitempty"`

	// ProxyRef refers to the ZabbixProxy resource of a Proxy condition.
	// +optional
	ProxyRef *ZabbixProxyReference `json:"proxyRef,omitempty"`

	// Trigger identifies the trigger of a Trigger condition.
	// +optional
	Trigger *ZabbixTriggerReference `json:"trigger,omitempty"`
}

// ZabbixActionFilter selects the events an action handles.
// +kubebuilder:validation:XValidation:rule="(self.evalType == 'Custom') == has(self.formula)",message="formula is required with evalType Custom and cannot be set otherwise"
// +kubebuilder:validation:XValidation:rule="!has(self.conditions) || self.conditions.all(c, has(c.formulaID) == (self.evalType == 'Custom'))",message="formulaID is required for every condition with evalType Custom and cannot be set otherwise"
type ZabbixActionFilter struct {
	// EvalType is the evaluation method of the conditions.
	// +kubebuilder:default=AndOr
	// +optional
	EvalType ZabbixActionEvalType `json:"evalType,omitempty"`

	// Formula is the custom expression of evalType Custom, referencing conditions by formulaID,
	// e.g. A and (B or C).
	// +kubebuilder:validation:MaxLength=255
	// +optional
	Formula string `json:"formula,omitempty"`

	// Conditions are the filter conditions.
	// +kubebuilder:validation:MaxItems=64
	// +optional
	Conditions []ZabbixActionCondition `json:"conditions,omitempty"`
}

// ZabbixActionMessage is the message sent by an operation.
// +kubebuilder:validation:XValidation:rule="!has(self.defaultMessage) || !self.defaultMessage || (!has(self.subject) && !has(self.message))",message="subject and message require defaultMessage false"
type ZabbixActionMessage struct {
	// DefaultMessage uses the message template of the media type instead of subject and message.
	// Defaults to true.
	// +optional
	DefaultMessage *bool `json:"defaultMessage,omitempty"`

	// MediaTypeRef refers to the ZabbixMediaType resource used to send the message. When
	// omitted, all media types of the recipients are used.
	// +optional
	MediaTypeRef *ZabbixMediaTypeReference `json:"mediaTypeRef,omitempty"`

	// Subject is the message subject.
	// +kubebuilder:validation:MaxLength=255
	// +optional
	Subject string `json:"subject,omitempty"`

	// Message is the message text.
	// +kubebuilder:validation:MaxLength=65535
	// +optional
	Message string `json:"message,omitempty"`
}

// ZabbixActionOperationCondition is a condition of an operation of a trigger action.
type ZabbixActionOperationCondition struct {
	// Acknowledged is the event acknowledgement state the operation requires.
	// +required
	Acknowledged ZabbixAcknowledgement `json:"acknowledged"`
}

// ZabbixActionOperation is an operation, recovery operation or update operation of an action.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/action/object#action-operation
// +kubebuilder:validation:XValidation:rule="(self.type in ['SendMessage', 'NotifyAllInvolved']) == has(self.message)",message="message is required for SendMessage and NotifyAllInvolved operations and cannot be set otherwise"
// +kubebuilder:validation:XValidation:rule="self.type == 'SendMessage' ? (has(self.userGroupRefs) || has(self.userRefs)) : (!has(self.userGroupRefs) && !has(self.userRefs))",message="userGroupRefs or userRefs is required for SendMessage operations and cannot be set otherwise"
// +kubebuilder:validation:XValidation:rule="(self.type == 'GlobalScript') == has(self.scriptRef)",message="scriptRef is required for GlobalScript operations and cannot be set otherwise"
// +kubebuilder:validation:XValidation:rule="self.type != 'GlobalScript' || has(self.commandHostGroupRefs) || has(self.commandHostRefs) || (has(self.commandCurrentHost) && self.commandCurrentHost)",message="GlobalScript operations require commandHostGroupRefs, commandHostRefs or commandCurrentHost"
// +kubebuilder:validation:XValidation:rule="self.type == 'GlobalScript' || (!has(self.commandHostGroupRefs) && !has(self.commandHostRefs) && !has(self.commandCurrentHost))",message="commandHostGroupRefs, commandHostRefs and commandCurrentHost can only be set for GlobalScript operations"
// +kubebuilder:validation:XValidation:rule="(self.type in ['AddToHostGroup', 'RemoveFromHostGroup']) == has(self.hostGroupRefs)",message="hostGroupRefs is required for AddToHostGroup and RemoveFromHostGroup operations and cannot be set otherwise"
// +kubebuilder:validation:XValidation:rule="(self.type in ['LinkTemplate', 'UnlinkTemplate']) == has(self.templateRefs)",message="templateRefs is required for LinkTemplate and UnlinkTemplate operations and cannot be set otherwise"
// +kubebuilder:validation:XValidation:rule="(self.type == 'SetHostInventoryMode') == has(self.inventoryMode)",message="inventoryMode is required for SetHostInventoryMode operations and cannot be set otherwise"
// +kubebuilder:validation:XValidation:rule="(self.type in ['AddHostTags', 'RemoveHostTags']) == has(self.tags)",message="tags are required for AddHostTags and RemoveHostTags operations and cannot be set otherwise"
// +kubebuilder:validation:XValidation:rule="!has(self.escStepFrom) || !has(self.escStepTo) || self.escStepTo == 0 || self.escStepTo >= self.escStepFrom",message="escStepTo must be 0 (infinitely) or not less than escStepFrom"
type ZabbixActionOperation struct {
	// Type is the type of the operation.
	// +required
	Type ZabbixActionOperationType `json:"type"`

	// EscPeriod is the duration of an escalation step, e.g. 1h. 0s uses the escalation period
	// of the action. Operations of trigger and internal actions only. Defaults to 0s.
	// +kubebuilder:validation:MaxLength=255
	// +optional
	EscPeriod string `json:"escPeriod,omitempty"`

	// EscStepFrom is the escalation step to start the operation at. Operations of trigger and
	// internal actions only. Defaults to 1.
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=99999
	// +optional
	EscStepFrom int32 `json:"escStepFrom,omitempty"`

	// EscStepTo is the escalation step to end the operation at (0 - infinitely). Operations of
	// trigger and internal actions only. Defaults to 1.
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=99999
	// +optional
	EscStepTo *int32 `json:"escStepTo,omitempty"`

	// EvalType is the evaluation method of the operation conditions. Custom is not supported.
	// Operations of trigger actions only.
	// +kubebuilder:validation:XValidation:rule="self != 'Custom'",message="evalType Custom is not supported for operation conditions"
	// +optional
	EvalType ZabbixActionEvalType `json:"evalType,omitempty"`

	// Conditions are the operation conditions. Operations of trigger actions only.
	// +kubebuilder:validation:MaxItems=16
	// +optional
	Conditions []ZabbixActionOperationCondition `json:"conditions,omitempty"`

	// Message is the message sent by SendMessage and NotifyAllInvolved operations.
	// +optional
	Message *ZabbixActionMessage `json:"message,omitempty"`

	// UserGroupRefs refer to the ZabbixUserGroup resources a SendMessage operation notifies.
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=64
	// +optional
	UserGroupRefs []ZabbixUserGroupReference `json:"userGroupRefs,omitempty"`

	// UserRefs refer to the ZabbixUser resources a SendMessage operation notifies.
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=64
	// +optional
	UserRefs []ZabbixUserReference `json:"userRefs,omitempty"`

	// ScriptRef refers to the ZabbixScript resource a GlobalScript operation runs. The script
	// must have scope ActionOperation.
	// +optional
	ScriptRef *ZabbixScriptReference `json:"scriptRef,omitempty"`

	// CommandHostGroupRefs refer to the ZabbixHostGroup resources whose hosts a GlobalScript
	// operation runs on.
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=64
	// +optional
	CommandHostGroupRefs []ZabbixHostGroupReference `json:"commandHostGroupRefs,omitempty"`

	// CommandHostRefs refer to the ZabbixHost resources a GlobalScript operation runs on.
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=64
	// +optional
	CommandHostRefs []ZabbixHostReference `json:"commandHostRefs,omitempty"`

	// CommandCurrentHost runs a GlobalScript operation on the host of the event.
	// +optional
	CommandCurrentHost bool `json:"commandCurrentHost,omitempty"`

	// HostGroupRefs refer to the ZabbixHostGroup resources of AddToHostGroup and
	// RemoveFromHostGroup operations.
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=64
	// +optional
	HostGroupRefs []ZabbixHostGroupReference `json:"hostGroupRefs,omitempty"`

	// TemplateRefs refer to the ZabbixTemplate resources of LinkTemplate and UnlinkTemplate operations.
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=64
	// +optional
	TemplateRefs []ZabbixTemplateReference `json:"templateRefs,omitempty"`

	// InventoryMode is the inventory mode set by SetHostInventoryMode operations.
	// +optional
	InventoryMode ZabbixActionInventoryMode `json:"inventoryMode,omitempty"`

	// Tags are the host tags of AddHostTags and RemoveHostTags operations.
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=64
	// +optional
	Tags []ZabbixTag `json:"tags,omitempty"`
}

// ZabbixActionSpec defines the desired state of a Zabbix action.
// +kubebuilder:validation:XValidation:rule="self.eventSource in ['Trigger', 'Internal'] || !has(self.escPeriod)",message="escPeriod can only be set for Trigger and Internal actions"
// +kubebuilder:validation:XValidation:rule="self.eventSource == 'Trigger' || (!has(self.pauseSymptoms) && !has(self.pauseSuppressed) && !has(self.notifyIfCanceled))",message="pauseSymptoms, pauseSuppressed and notifyIfCanceled can only be set for Trigger actions"
// +kubebuilder:validation:XValidation:rule="self.eventSource in ['Trigger', 'Internal'] || !has(self.recoveryOperations)",message="recoveryOperations can only be set for Trigger and Internal actions"
// +kubebuilder:validation:XValidation:rule="self.eventSource == 'Trigger' || !has(self.updateOperations)",message="updateOperations can only be set for Trigger actions"
// +kubebuilder:validation:XValidation:rule="!has(self.filter) || !has(self.filter.conditions) || self.filter.conditions.all(c, self.eventSource == 'Trigger' ? c.type in ['HostGroup', 'Host', 'Trigger', 'EventName', 'TriggerSeverity', 'TimePeriod', 'HostTemplate', 'ProblemSuppressed', 'EventTag', 'EventTagValue'] : self.eventSource == 'Discovery' ? c.type in ['HostIP', 'DiscoveredServiceType', 'DiscoveredServicePort', 'DiscoveryStatus', 'UptimeDowntime', 'ReceivedValue', 'Proxy', 'DiscoveryObject'] : self.eventSource == 'Autoregistration' ? c.type in ['Proxy', 'HostName', 'HostMetadata'] : c.type in ['HostGroup', 'Host', 'HostTemplate', 'EventType', 'EventTag', 'EventTagValue'])",message="filter condition type is not supported by the event source"
// +kubebuilder:validation:XValidation:rule="!has(self.operations) || self.operations.all(o, self.eventSource == 'Trigger' ? o.type in ['SendMessage', 'GlobalScript'] : self.eventSource == 'Internal' ? o.type == 'SendMessage' : o.type != 'NotifyAllInvolved')",message="operation type is not supported by the event source"
// +kubebuilder:validation:XValidation:rule="!has(self.recoveryOperations) || self.recoveryOperations.all(o, self.eventSource == 'Trigger' ? o.type in ['SendMessage', 'GlobalScript', 'NotifyAllInvolved'] : o.type in ['SendMessage', 'NotifyAllInvolved'])",message="recovery operation type is not supported by the event source"
// +kubebuilder:validation:XValidation:rule="!has(self.updateOperations) || self.updateOperations.all(o, o.type in ['SendMessage', 'GlobalScript', 'NotifyAllInvolved'])",message="update operation type is not supported"
// +kubebuilder:validation:XValidation:rule="!has(self.operations) || self.eventSource in ['Trigger', 'Internal'] || self.operations.all(o, !has(o.escPeriod) && !has(o.escStepFrom) && !has(o.escStepTo))",message="escalation steps can only be set for operations of Trigger and Internal actions"
// +kubebuilder:validation:XValidation:rule="!has(self.operations) || self.eventSource == 'Trigger' || self.operations.all(o, !has(o.conditions) && !has(o.evalType))",message="operation conditions can only be set for operations of Trigger actions"
// +kubebuilder:validation:XValidation:rule="!has(self.recoveryOperations) || self.recoveryOperations.all(o, !has(o.escPeriod) && !has(o.escStepFrom) && !has(o.escStepTo) && !has(o.conditions) && !has(o.evalType))",message="escalation steps and conditions cannot be set for recovery operations"
// +kubebuilder:validation:XValidation:rule="!has(self.updateOperations) || self.updateOperations.all(o, !has(o.escPeriod) && !has(o.escStepFrom) && !has(o.escStepTo) && !has(o.conditions) && !has(o.evalType))",message="escalation steps and conditions cannot be set for update operations"
type ZabbixActionSpec struct {
	ZabbixSyncSpec `json:",inline"`

	// Name is the name of the action. Zabbix requires it to be unique.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=255
	// +required
	Name string `json:"name"`

	// EventSource is the type of events the action handles. It cannot be changed after creation.
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="eventSource is immutable"
	// +required
	EventSource ZabbixActionEventSource `json:"eventSource"`

	// Status enables or disables the action.
	// +kubebuilder:default=Enabled
	// +optional
	Status ZabbixAccess `json:"status,omitempty"`

	// EscPeriod is the default escalation step duration, e.g. 1h (at least 60s). Trigger and
	// Internal actions only. Defaults to 1h.
	// +kubebuilder:validation:MaxLength=255
	// +optional
	EscPeriod string `json:"escPeriod,omitempty"`

	// PauseSymptoms pauses escalation for symptom problems. Trigger actions only. Defaults to true.
	// +optional
	PauseSymptoms *bool `json:"pauseSymptoms,omitempty"`

	// PauseSuppressed pauses escalation during maintenance. Trigger actions only. Defaults to true.
	// +optional
	PauseSuppressed *bool `json:"pauseSuppressed,omitempty"`

	// NotifyIfCanceled notifies when escalation is canceled. Trigger actions only. Defaults to true.
	// +optional
	NotifyIfCanceled *bool `json:"notifyIfCanceled,omitempty"`

	// Filter selects the events the action handles. Without conditions, all events of the event
	// source are handled.
	// +optional
	Filter *ZabbixActionFilter `json:"filter,omitempty"`

	// Operations are performed when the action handles an event.
	// +kubebuilder:validation:MaxItems=64
	// +optional
	Operations []ZabbixActionOperation `json:"operations,omitempty"`

	// RecoveryOperations are performed when the problem is resolved. Trigger and Internal actions only.
	// +kubebuilder:validation:MaxItems=64
	// +optional
	RecoveryOperations []ZabbixActionOperation `json:"recoveryOperations,omitempty"`

	// UpdateOperations are performed when the problem is updated. Trigger actions only.
	// +kubebuilder:validation:MaxItems=64
	// +optional
	UpdateOperations []ZabbixActionOperation `json:"updateOperations,omitempty"`
}

// ZabbixActionStatus defines the observed state of ZabbixAction.
type ZabbixActionStatus struct {
	ZabbixSyncStatus `json:",inline"`

	// Targets records the result and Zabbix identifier for each selected instance.
	// +listType=map
	// +listMapKey=namespace
	// +listMapKey=name
	Targets []ZabbixActionTargetStatus `json:"targets,omitempty"`
}

// ZabbixActionTargetStatus is the action state in a single ZabbixInstance.
type ZabbixActionTargetStatus struct {
	ZabbixTargetStatus `json:",inline"`

	// ActionID is the Zabbix ID of the action.
	ActionID string `json:"actionID,omitempty"`
}

// GetTargetStatus returns the synchronization result.
func (t ZabbixActionTargetStatus) GetTargetStatus() ZabbixTargetStatus { return t.ZabbixTargetStatus }

// WithTargetStatus returns a copy with the given synchronization result.
func (t ZabbixActionTargetStatus) WithTargetStatus(status ZabbixTargetStatus) ZabbixActionTargetStatus {
	t.ZabbixTargetStatus = status
	return t
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster
// +kubebuilder:printcolumn:name="Action",type=string,JSONPath=".spec.name"
// +kubebuilder:printcolumn:name="Event Source",type=string,JSONPath=".spec.eventSource"
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=".status.conditions[?(@.type=='Ready')].status"

// ZabbixAction is the Schema for the zabbixactions API.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/action/object
type ZabbixAction struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitzero"`

	Spec   ZabbixActionSpec   `json:"spec"`
	Status ZabbixActionStatus `json:"status,omitzero"`
}

// GetSyncSpec returns the instance selection and resynchronization settings.
func (a *ZabbixAction) GetSyncSpec() *ZabbixSyncSpec { return &a.Spec.ZabbixSyncSpec }

// GetSyncStatus returns the observed generation and conditions.
func (a *ZabbixAction) GetSyncStatus() *ZabbixSyncStatus { return &a.Status.ZabbixSyncStatus }

// GetTargets returns the per-instance results.
func (a *ZabbixAction) GetTargets() *[]ZabbixActionTargetStatus { return &a.Status.Targets }

// +kubebuilder:object:root=true

// ZabbixActionList contains a list of ZabbixAction.
type ZabbixActionList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []ZabbixAction `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &ZabbixAction{}, &ZabbixActionList{})
		return nil
	})
}
