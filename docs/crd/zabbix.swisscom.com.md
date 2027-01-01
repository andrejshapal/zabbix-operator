# API Reference

## Packages
- [zabbix.swisscom.com/v1](#zabbixswisscomcomv1)


## zabbix.swisscom.com/v1

Package v1 contains API Schema definitions for the zabbix v1 API group.



### Resource Types
- [ZabbixAction](#zabbixaction)
- [ZabbixActionList](#zabbixactionlist)
- [ZabbixGlobalMacro](#zabbixglobalmacro)
- [ZabbixGlobalMacroList](#zabbixglobalmacrolist)
- [ZabbixHost](#zabbixhost)
- [ZabbixHostGroup](#zabbixhostgroup)
- [ZabbixHostGroupList](#zabbixhostgrouplist)
- [ZabbixHostList](#zabbixhostlist)
- [ZabbixInstance](#zabbixinstance)
- [ZabbixInstanceList](#zabbixinstancelist)
- [ZabbixMediaType](#zabbixmediatype)
- [ZabbixMediaTypeList](#zabbixmediatypelist)
- [ZabbixProxy](#zabbixproxy)
- [ZabbixProxyGroup](#zabbixproxygroup)
- [ZabbixProxyGroupList](#zabbixproxygrouplist)
- [ZabbixProxyList](#zabbixproxylist)
- [ZabbixRole](#zabbixrole)
- [ZabbixRoleList](#zabbixrolelist)
- [ZabbixScript](#zabbixscript)
- [ZabbixScriptList](#zabbixscriptlist)
- [ZabbixTemplate](#zabbixtemplate)
- [ZabbixTemplateGroup](#zabbixtemplategroup)
- [ZabbixTemplateGroupList](#zabbixtemplategrouplist)
- [ZabbixTemplateList](#zabbixtemplatelist)
- [ZabbixUser](#zabbixuser)
- [ZabbixUserGroup](#zabbixusergroup)
- [ZabbixUserGroupList](#zabbixusergrouplist)
- [ZabbixUserList](#zabbixuserlist)



#### ZabbixAccess

_Underlying type:_ _string_

ZabbixAccess enables or disables access.

_Validation:_
- Enum: [Enabled Disabled]

_Appears in:_
- [ZabbixRoleModule](#zabbixrolemodule)
- [ZabbixRoleRule](#zabbixrolerule)
- [ZabbixRoleSpec](#zabbixrolespec)
- [ZabbixUserGroupSpec](#zabbixusergroupspec)

| Field | Description |
| --- | --- |
| `Enabled` |  |
| `Disabled` |  |


#### ZabbixAcknowledgement

_Underlying type:_ _string_

ZabbixAcknowledgement is the acknowledgement state matched by an operation condition.

_Validation:_
- Enum: [Acknowledged NotAcknowledged]

_Appears in:_
- [ZabbixActionOperationCondition](#zabbixactionoperationcondition)



#### ZabbixAction



ZabbixAction is the Schema for the zabbixactions API.
https://www.zabbix.com/documentation/7.4/en/manual/api/reference/action/object



_Appears in:_
- [ZabbixActionList](#zabbixactionlist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `zabbix.swisscom.com/v1` | | |
| `kind` _string_ | `ZabbixAction` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[ZabbixActionSpec](#zabbixactionspec)_ |  |  |  |


#### ZabbixActionCondition



ZabbixActionCondition is a condition of an action filter. Conditions on host groups, hosts,
templates, proxies and triggers use references; other conditions use value with the value
format of the Zabbix API, e.g. 4 for TriggerSeverity High.
https://www.zabbix.com/documentation/7.4/en/manual/api/reference/action/object#action-filter-condition



_Appears in:_
- [ZabbixActionFilter](#zabbixactionfilter)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[ZabbixActionConditionType](#zabbixactionconditiontype)_ | Type is the type of the condition. |  | Enum: [HostGroup Host Trigger EventName TriggerSeverity TimePeriod HostIP DiscoveredServiceType DiscoveredServicePort DiscoveryStatus UptimeDowntime ReceivedValue HostTemplate ProblemSuppressed Proxy DiscoveryObject HostName EventType HostMetadata EventTag EventTagValue] <br />Required: \{\} <br /> |
| `operator` _[ZabbixActionOperator](#zabbixactionoperator)_ | Operator is the condition operator. | Equals | Enum: [Equals NotEquals Contains NotContains In GreaterOrEquals LessOrEquals NotIn Matches NotMatches Yes No] <br />Optional: \{\} <br /> |
| `value` _string_ | Value is the value to compare with, for conditions without references. |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `value2` _string_ | Value2 is the tag name of EventTagValue conditions. |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `formulaID` _string_ | FormulaID references the condition from a custom filter formula. Required with evalType Custom. |  | MaxLength: 8 <br />Pattern: `^[A-Z]+$` <br />Optional: \{\} <br /> |
| `hostGroupRef` _[ZabbixHostGroupReference](#zabbixhostgroupreference)_ | HostGroupRef refers to the ZabbixHostGroup resource of a HostGroup condition. |  | Optional: \{\} <br /> |
| `hostRef` _[ZabbixHostReference](#zabbixhostreference)_ | HostRef refers to the ZabbixHost resource of a Host condition. |  | Optional: \{\} <br /> |
| `templateRef` _[ZabbixTemplateReference](#zabbixtemplatereference)_ | TemplateRef refers to the ZabbixTemplate resource of a HostTemplate condition. |  | Optional: \{\} <br /> |
| `proxyRef` _[ZabbixProxyReference](#zabbixproxyreference)_ | ProxyRef refers to the ZabbixProxy resource of a Proxy condition. |  | Optional: \{\} <br /> |
| `trigger` _[ZabbixTriggerReference](#zabbixtriggerreference)_ | Trigger identifies the trigger of a Trigger condition. |  | Optional: \{\} <br /> |


#### ZabbixActionConditionType

_Underlying type:_ _string_

ZabbixActionConditionType is the type of an action filter condition. Network discovery rule
and check conditions are not supported.

_Validation:_
- Enum: [HostGroup Host Trigger EventName TriggerSeverity TimePeriod HostIP DiscoveredServiceType DiscoveredServicePort DiscoveryStatus UptimeDowntime ReceivedValue HostTemplate ProblemSuppressed Proxy DiscoveryObject HostName EventType HostMetadata EventTag EventTagValue]

_Appears in:_
- [ZabbixActionCondition](#zabbixactioncondition)

| Field | Description |
| --- | --- |
| `HostGroup` |  |
| `Host` |  |
| `Trigger` |  |
| `EventName` |  |
| `TriggerSeverity` |  |
| `TimePeriod` |  |
| `HostIP` |  |
| `DiscoveredServiceType` |  |
| `DiscoveredServicePort` |  |
| `DiscoveryStatus` |  |
| `UptimeDowntime` |  |
| `ReceivedValue` |  |
| `HostTemplate` |  |
| `ProblemSuppressed` |  |
| `Proxy` |  |
| `DiscoveryObject` |  |
| `HostName` |  |
| `EventType` |  |
| `HostMetadata` |  |
| `EventTag` |  |
| `EventTagValue` |  |


#### ZabbixActionEvalType

_Underlying type:_ _string_

ZabbixActionEvalType is the evaluation method of action or operation conditions.

_Validation:_
- Enum: [AndOr And Or Custom]

_Appears in:_
- [ZabbixActionFilter](#zabbixactionfilter)
- [ZabbixActionOperation](#zabbixactionoperation)

| Field | Description |
| --- | --- |
| `AndOr` |  |
| `And` |  |
| `Or` |  |
| `Custom` |  |


#### ZabbixActionEventSource

_Underlying type:_ _string_

ZabbixActionEventSource is the type of events an action handles. Service actions are not supported.

_Validation:_
- Enum: [Trigger Discovery Autoregistration Internal]

_Appears in:_
- [ZabbixActionSpec](#zabbixactionspec)

| Field | Description |
| --- | --- |
| `Trigger` |  |
| `Discovery` |  |
| `Autoregistration` |  |
| `Internal` |  |


#### ZabbixActionFilter



ZabbixActionFilter selects the events an action handles.



_Appears in:_
- [ZabbixActionSpec](#zabbixactionspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `evalType` _[ZabbixActionEvalType](#zabbixactionevaltype)_ | EvalType is the evaluation method of the conditions. | AndOr | Enum: [AndOr And Or Custom] <br />Optional: \{\} <br /> |
| `formula` _string_ | Formula is the custom expression of evalType Custom, referencing conditions by formulaID,<br />e.g. A and (B or C). |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `conditions` _[ZabbixActionCondition](#zabbixactioncondition) array_ | Conditions are the filter conditions. |  | MaxItems: 64 <br />Optional: \{\} <br /> |


#### ZabbixActionInventoryMode

_Underlying type:_ _string_

ZabbixActionInventoryMode is the host inventory mode set by an action operation.

_Validation:_
- Enum: [Manual Automatic]

_Appears in:_
- [ZabbixActionOperation](#zabbixactionoperation)



#### ZabbixActionList



ZabbixActionList contains a list of ZabbixAction.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `zabbix.swisscom.com/v1` | | |
| `kind` _string_ | `ZabbixActionList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[ZabbixAction](#zabbixaction) array_ |  |  |  |


#### ZabbixActionMessage



ZabbixActionMessage is the message sent by an operation.



_Appears in:_
- [ZabbixActionOperation](#zabbixactionoperation)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `defaultMessage` _boolean_ | DefaultMessage uses the message template of the media type instead of subject and message.<br />Defaults to true. |  | Optional: \{\} <br /> |
| `mediaTypeRef` _[ZabbixMediaTypeReference](#zabbixmediatypereference)_ | MediaTypeRef refers to the ZabbixMediaType resource used to send the message. When<br />omitted, all media types of the recipients are used. |  | Optional: \{\} <br /> |
| `subject` _string_ | Subject is the message subject. |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `message` _string_ | Message is the message text. |  | MaxLength: 65535 <br />Optional: \{\} <br /> |


#### ZabbixActionOperation



ZabbixActionOperation is an operation, recovery operation or update operation of an action.
https://www.zabbix.com/documentation/7.4/en/manual/api/reference/action/object#action-operation



_Appears in:_
- [ZabbixActionSpec](#zabbixactionspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[ZabbixActionOperationType](#zabbixactionoperationtype)_ | Type is the type of the operation. |  | Enum: [SendMessage GlobalScript AddHost RemoveHost AddToHostGroup RemoveFromHostGroup LinkTemplate UnlinkTemplate EnableHost DisableHost SetHostInventoryMode AddHostTags RemoveHostTags NotifyAllInvolved] <br />Required: \{\} <br /> |
| `escPeriod` _string_ | EscPeriod is the duration of an escalation step, e.g. 1h. 0s uses the escalation period<br />of the action. Operations of trigger and internal actions only. Defaults to 0s. |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `escStepFrom` _integer_ | EscStepFrom is the escalation step to start the operation at. Operations of trigger and<br />internal actions only. Defaults to 1. |  | Maximum: 99999 <br />Minimum: 1 <br />Optional: \{\} <br /> |
| `escStepTo` _integer_ | EscStepTo is the escalation step to end the operation at (0 - infinitely). Operations of<br />trigger and internal actions only. Defaults to 1. |  | Maximum: 99999 <br />Minimum: 0 <br />Optional: \{\} <br /> |
| `evalType` _[ZabbixActionEvalType](#zabbixactionevaltype)_ | EvalType is the evaluation method of the operation conditions. Custom is not supported.<br />Operations of trigger actions only. |  | Enum: [AndOr And Or Custom] <br />Optional: \{\} <br /> |
| `conditions` _[ZabbixActionOperationCondition](#zabbixactionoperationcondition) array_ | Conditions are the operation conditions. Operations of trigger actions only. |  | MaxItems: 16 <br />Optional: \{\} <br /> |
| `message` _[ZabbixActionMessage](#zabbixactionmessage)_ | Message is the message sent by SendMessage and NotifyAllInvolved operations. |  | Optional: \{\} <br /> |
| `userGroupRefs` _[ZabbixUserGroupReference](#zabbixusergroupreference) array_ | UserGroupRefs refer to the ZabbixUserGroup resources a SendMessage operation notifies. |  | MaxItems: 64 <br />MinItems: 1 <br />Optional: \{\} <br /> |
| `userRefs` _[ZabbixUserReference](#zabbixuserreference) array_ | UserRefs refer to the ZabbixUser resources a SendMessage operation notifies. |  | MaxItems: 64 <br />MinItems: 1 <br />Optional: \{\} <br /> |
| `scriptRef` _[ZabbixScriptReference](#zabbixscriptreference)_ | ScriptRef refers to the ZabbixScript resource a GlobalScript operation runs. The script<br />must have scope ActionOperation. |  | Optional: \{\} <br /> |
| `commandHostGroupRefs` _[ZabbixHostGroupReference](#zabbixhostgroupreference) array_ | CommandHostGroupRefs refer to the ZabbixHostGroup resources whose hosts a GlobalScript<br />operation runs on. |  | MaxItems: 64 <br />MinItems: 1 <br />Optional: \{\} <br /> |
| `commandHostRefs` _[ZabbixHostReference](#zabbixhostreference) array_ | CommandHostRefs refer to the ZabbixHost resources a GlobalScript operation runs on. |  | MaxItems: 64 <br />MinItems: 1 <br />Optional: \{\} <br /> |
| `commandCurrentHost` _boolean_ | CommandCurrentHost runs a GlobalScript operation on the host of the event. |  | Optional: \{\} <br /> |
| `hostGroupRefs` _[ZabbixHostGroupReference](#zabbixhostgroupreference) array_ | HostGroupRefs refer to the ZabbixHostGroup resources of AddToHostGroup and<br />RemoveFromHostGroup operations. |  | MaxItems: 64 <br />MinItems: 1 <br />Optional: \{\} <br /> |
| `templateRefs` _[ZabbixTemplateReference](#zabbixtemplatereference) array_ | TemplateRefs refer to the ZabbixTemplate resources of LinkTemplate and UnlinkTemplate operations. |  | MaxItems: 64 <br />MinItems: 1 <br />Optional: \{\} <br /> |
| `inventoryMode` _[ZabbixActionInventoryMode](#zabbixactioninventorymode)_ | InventoryMode is the inventory mode set by SetHostInventoryMode operations. |  | Enum: [Manual Automatic] <br />Optional: \{\} <br /> |
| `tags` _[ZabbixTag](#zabbixtag) array_ | Tags are the host tags of AddHostTags and RemoveHostTags operations. |  | MaxItems: 64 <br />MinItems: 1 <br />Optional: \{\} <br /> |


#### ZabbixActionOperationCondition



ZabbixActionOperationCondition is a condition of an operation of a trigger action.



_Appears in:_
- [ZabbixActionOperation](#zabbixactionoperation)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `acknowledged` _[ZabbixAcknowledgement](#zabbixacknowledgement)_ | Acknowledged is the event acknowledgement state the operation requires. |  | Enum: [Acknowledged NotAcknowledged] <br />Required: \{\} <br /> |


#### ZabbixActionOperationType

_Underlying type:_ _string_

ZabbixActionOperationType is the type of an action operation. NotifyAllInvolved is supported by
recovery and update operations only.

_Validation:_
- Enum: [SendMessage GlobalScript AddHost RemoveHost AddToHostGroup RemoveFromHostGroup LinkTemplate UnlinkTemplate EnableHost DisableHost SetHostInventoryMode AddHostTags RemoveHostTags NotifyAllInvolved]

_Appears in:_
- [ZabbixActionOperation](#zabbixactionoperation)

| Field | Description |
| --- | --- |
| `SendMessage` |  |
| `GlobalScript` |  |
| `AddHost` |  |
| `RemoveHost` |  |
| `AddToHostGroup` |  |
| `RemoveFromHostGroup` |  |
| `LinkTemplate` |  |
| `UnlinkTemplate` |  |
| `EnableHost` |  |
| `DisableHost` |  |
| `SetHostInventoryMode` |  |
| `AddHostTags` |  |
| `RemoveHostTags` |  |
| `NotifyAllInvolved` |  |


#### ZabbixActionOperator

_Underlying type:_ _string_

ZabbixActionOperator is the operator of an action condition.

_Validation:_
- Enum: [Equals NotEquals Contains NotContains In GreaterOrEquals LessOrEquals NotIn Matches NotMatches Yes No]

_Appears in:_
- [ZabbixActionCondition](#zabbixactioncondition)



#### ZabbixActionSpec



ZabbixActionSpec defines the desired state of a Zabbix action.



_Appears in:_
- [ZabbixAction](#zabbixaction)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `resyncPeriod` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#duration-v1-meta)_ | ResyncPeriod controls how often a successfully reconciled object is<br />checked against Zabbix. Zero disables periodic reconciliation.<br />When omitted, the operator-wide default is used. |  |  |
| `fullDriftCheckPeriod` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#duration-v1-meta)_ | FullDriftCheckPeriod limits full exports of unchanged hosts and templates.<br />Omitted or zero checks on every reconciliation. |  |  |
| `zabbixInstanceSelector` _[LabelSelector](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#labelselector-v1-meta)_ | ZabbixInstanceSelector selects all ZabbixInstances that receive this object.<br />Instances are selected in all namespaces. |  | Required: \{\} <br /> |
| `name` _string_ | Name is the name of the action. Zabbix requires it to be unique. |  | MaxLength: 255 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `eventSource` _[ZabbixActionEventSource](#zabbixactioneventsource)_ | EventSource is the type of events the action handles. It cannot be changed after creation. |  | Enum: [Trigger Discovery Autoregistration Internal] <br />Required: \{\} <br /> |
| `escPeriod` _string_ | EscPeriod is the default escalation step duration, e.g. 1h (at least 60s). Trigger and<br />Internal actions only. Defaults to 1h. |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `pauseSymptoms` _boolean_ | PauseSymptoms pauses escalation for symptom problems. Trigger actions only. Defaults to true. |  | Optional: \{\} <br /> |
| `pauseSuppressed` _boolean_ | PauseSuppressed pauses escalation during maintenance. Trigger actions only. Defaults to true. |  | Optional: \{\} <br /> |
| `notifyIfCanceled` _boolean_ | NotifyIfCanceled notifies when escalation is canceled. Trigger actions only. Defaults to true. |  | Optional: \{\} <br /> |
| `filter` _[ZabbixActionFilter](#zabbixactionfilter)_ | Filter selects the events the action handles. Without conditions, all events of the event<br />source are handled. |  | Optional: \{\} <br /> |
| `operations` _[ZabbixActionOperation](#zabbixactionoperation) array_ | Operations are performed when the action handles an event. |  | MaxItems: 64 <br />Optional: \{\} <br /> |
| `recoveryOperations` _[ZabbixActionOperation](#zabbixactionoperation) array_ | RecoveryOperations are performed when the problem is resolved. Trigger and Internal actions only. |  | MaxItems: 64 <br />Optional: \{\} <br /> |
| `updateOperations` _[ZabbixActionOperation](#zabbixactionoperation) array_ | UpdateOperations are performed when the problem is updated. Trigger actions only. |  | MaxItems: 64 <br />Optional: \{\} <br /> |




#### ZabbixActionTargetStatus



ZabbixActionTargetStatus is the action state in a single ZabbixInstance.



_Appears in:_
- [ZabbixActionStatus](#zabbixactionstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ |  |  |  |
| `namespace` _string_ |  |  |  |
| `ready` _boolean_ |  |  |  |
| `message` _string_ |  |  |  |
| `observedGeneration` _integer_ |  |  |  |
| `instanceUID` _string_ |  |  |  |
| `reason` _string_ |  |  |  |
| `lastTransitionTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#time-v1-meta)_ |  |  |  |
| `lastDriftCheck` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#time-v1-meta)_ |  |  |  |
| `lastReconcileRequest` _string_ | LastReconcileRequest identifies the last successfully processed manual request. |  |  |
| `actionID` _string_ | ActionID is the Zabbix ID of the action. |  |  |


#### ZabbixAgent







_Appears in:_
- [ZabbixInstanceSpec](#zabbixinstancespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `resources` _[ResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#resourcerequirements-v1-core)_ |  | \{  \} |  |
| `service` _[ZabbixService](#zabbixservice)_ |  |  |  |
| `config` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#envvar-v1-core) array_ | config provides container environment variables for this service.<br />Variables override operator-wide configuration with the same name. |  |  |
| `extraEnv` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#envvar-v1-core) array_ |  |  |  |
| `extraVolumeMounts` _[VolumeMount](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#volumemount-v1-core) array_ |  |  |  |
| `extraContainers` _[Container](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#container-v1-core) array_ |  |  |  |
| `extraInitContainers` _[Container](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#container-v1-core) array_ |  |  |  |
| `extraVolumes` _[Volume](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#volume-v1-core) array_ |  |  |  |
| `podSecurityContext` _[PodSecurityContext](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#podsecuritycontext-v1-core)_ |  |  |  |
| `livenessProbe` _[Probe](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#probe-v1-core)_ |  |  |  |
| `readinessProbe` _[Probe](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#probe-v1-core)_ |  |  |  |
| `startupProbe` _[Probe](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#probe-v1-core)_ |  |  |  |
| `nodeSelector` _object (keys:string, values:string)_ |  |  |  |
| `image` _[ZabbixImage](#zabbiximage)_ |  |  |  |


#### ZabbixAuthentication



ZabbixAuthentication defines the authentication settings of a Zabbix instance. When it is set,
the operator owns all settings: settings that are not specified are reset to the Zabbix
defaults. Optional features (http, ldap, saml and mfa) are enabled when their section is set.



_Appears in:_
- [ZabbixInstanceSpec](#zabbixinstancespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `defaultAuthentication` _[ZabbixAuthenticationType](#zabbixauthenticationtype)_ | DefaultAuthentication is the authentication method of user groups with frontend access<br />SystemDefault. | Internal | Enum: [Internal LDAP] <br />Optional: \{\} <br /> |
| `passwordPolicy` _[ZabbixPasswordPolicy](#zabbixpasswordpolicy)_ | PasswordPolicy defines the requirements for passwords of internal users. | \{  \} | Optional: \{\} <br /> |
| `http` _[ZabbixFrontendHTTPAuthentication](#zabbixfrontendhttpauthentication)_ | HTTP enables HTTP authentication. Requires $ALLOW_HTTP_AUTH in the frontend configuration. |  | Optional: \{\} <br /> |
| `ldap` _[ZabbixLDAPAuthentication](#zabbixldapauthentication)_ | LDAP enables LDAP authentication. |  | Optional: \{\} <br /> |
| `saml` _[ZabbixSAMLAuthentication](#zabbixsamlauthentication)_ | SAML enables SAML authentication. |  | Optional: \{\} <br /> |
| `deprovisionedUserGroupRef` _[ZabbixUserGroupReference](#zabbixusergroupreference)_ | DeprovisionedUserGroupRef names the ZabbixUserGroup that provisioned users are moved to<br />when they are deprovisioned. The user group must be disabled. |  | Optional: \{\} <br /> |
| `mfa` _[ZabbixMFAAuthentication](#zabbixmfaauthentication)_ | MFA enables multi-factor authentication for all configured MFA methods. |  | Optional: \{\} <br /> |


#### ZabbixAuthenticationType

_Underlying type:_ _string_

ZabbixAuthenticationType is the default frontend authentication method.

_Validation:_
- Enum: [Internal LDAP]

_Appears in:_
- [ZabbixAuthentication](#zabbixauthentication)

| Field | Description |
| --- | --- |
| `Internal` |  |
| `LDAP` |  |


#### ZabbixBase







_Appears in:_
- [ZabbixAgent](#zabbixagent)
- [ZabbixServer](#zabbixserver)
- [ZabbixWebServer](#zabbixwebserver)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `resources` _[ResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#resourcerequirements-v1-core)_ |  | \{  \} |  |
| `service` _[ZabbixService](#zabbixservice)_ |  |  |  |
| `config` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#envvar-v1-core) array_ | config provides container environment variables for this service.<br />Variables override operator-wide configuration with the same name. |  |  |
| `extraEnv` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#envvar-v1-core) array_ |  |  |  |
| `extraVolumeMounts` _[VolumeMount](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#volumemount-v1-core) array_ |  |  |  |
| `extraContainers` _[Container](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#container-v1-core) array_ |  |  |  |
| `extraInitContainers` _[Container](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#container-v1-core) array_ |  |  |  |
| `extraVolumes` _[Volume](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#volume-v1-core) array_ |  |  |  |
| `podSecurityContext` _[PodSecurityContext](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#podsecuritycontext-v1-core)_ |  |  |  |
| `livenessProbe` _[Probe](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#probe-v1-core)_ |  |  |  |
| `readinessProbe` _[Probe](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#probe-v1-core)_ |  |  |  |
| `startupProbe` _[Probe](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#probe-v1-core)_ |  |  |  |
| `nodeSelector` _object (keys:string, values:string)_ |  |  |  |


#### ZabbixDashboard



ZabbixDashboard is a template dashboard, as in Zabbix exports.
https://www.zabbix.com/documentation/7.4/en/manual/api/reference/templatedashboard/object



_Appears in:_
- [ZabbixTemplateSpec](#zabbixtemplatespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `uuid` _string_ | UUID is the universal identifier of the object, 32 lowercase hexadecimal characters. When<br />omitted, the operator derives a stable UUID from the template UUID and the identity of the object.<br />Not supported in hosts. |  | Optional: \{\} <br /> |
| `name` _string_ | Name is the name field of Zabbix exports. |  | Required: \{\} <br /> |
| `display_period` _string_ | DisplayPeriod is the display_period field of Zabbix exports. |  | Optional: \{\} <br /> |
| `auto_start` _[ZabbixExportBoolean](#zabbixexportboolean)_ | AutoStart is the auto_start field of Zabbix exports. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `pages` _[ZabbixDashboardPage](#zabbixdashboardpage) array_ | Pages is the pages field of Zabbix exports. |  | Optional: \{\} <br /> |


#### ZabbixDashboardPage



ZabbixDashboardPage is a page of a dashboard.



_Appears in:_
- [ZabbixDashboard](#zabbixdashboard)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name field of Zabbix exports. |  | Optional: \{\} <br /> |
| `display_period` _string_ | DisplayPeriod is the display_period field of Zabbix exports. |  | Optional: \{\} <br /> |
| `widgets` _[ZabbixDashboardWidget](#zabbixdashboardwidget) array_ | Widgets is the widgets field of Zabbix exports. |  | Optional: \{\} <br /> |


#### ZabbixDashboardWidget



ZabbixDashboardWidget is a widget of a dashboard page.



_Appears in:_
- [ZabbixDashboardPage](#zabbixdashboardpage)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _string_ | Type is the type field of Zabbix exports. |  | Required: \{\} <br /> |
| `name` _string_ | Name is the name field of Zabbix exports. |  | Optional: \{\} <br /> |
| `x` _string_ | X is the x field of Zabbix exports. |  | Optional: \{\} <br /> |
| `y` _string_ | Y is the y field of Zabbix exports. |  | Optional: \{\} <br /> |
| `width` _string_ | Width is the width field of Zabbix exports. |  | Optional: \{\} <br /> |
| `height` _string_ | Height is the height field of Zabbix exports. |  | Optional: \{\} <br /> |
| `hide_header` _[ZabbixExportBoolean](#zabbixexportboolean)_ | HideHeader is the hide_header field of Zabbix exports. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `fields` _[ZabbixDashboardWidgetField](#zabbixdashboardwidgetfield) array_ | Fields is the fields field of Zabbix exports. |  | Optional: \{\} <br /> |


#### ZabbixDashboardWidgetField



ZabbixDashboardWidgetField is a field of a dashboard widget.



_Appears in:_
- [ZabbixDashboardWidget](#zabbixdashboardwidget)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[ZabbixDashboardWidgetFieldType](#zabbixdashboardwidgetfieldtype)_ | Type is the type field of Zabbix exports. |  | Enum: [INTEGER STRING HOST ITEM ITEM_PROTOTYPE GRAPH GRAPH_PROTOTYPE MAP SERVICE SLA USER ACTION MEDIA_TYPE] <br />Required: \{\} <br /> |
| `name` _string_ | Name is the name field of Zabbix exports. |  | Required: \{\} <br /> |
| `value` _[JSON](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#json-v1-apiextensions-k8s-io)_ | Value is the value field of Zabbix exports. |  | Schemaless: \{\} <br />Required: \{\} <br /> |


#### ZabbixDashboardWidgetFieldType

_Underlying type:_ _string_

ZabbixDashboardWidgetFieldType is a value of Zabbix exports.

_Validation:_
- Enum: [INTEGER STRING HOST ITEM ITEM_PROTOTYPE GRAPH GRAPH_PROTOTYPE MAP SERVICE SLA USER ACTION MEDIA_TYPE]

_Appears in:_
- [ZabbixDashboardWidgetField](#zabbixdashboardwidgetfield)

| Field | Description |
| --- | --- |
| `INTEGER` |  |
| `STRING` |  |
| `HOST` |  |
| `ITEM` |  |
| `ITEM_PROTOTYPE` |  |
| `GRAPH` |  |
| `GRAPH_PROTOTYPE` |  |
| `MAP` |  |
| `SERVICE` |  |
| `SLA` |  |
| `USER` |  |
| `ACTION` |  |
| `MEDIA_TYPE` |  |


#### ZabbixDiscoverMode

_Underlying type:_ _string_

ZabbixDiscoverMode is a value of Zabbix exports.

_Validation:_
- Enum: [DISCOVER NO_DISCOVER]

_Appears in:_
- [ZabbixDiscoveryRule](#zabbixdiscoveryrule)
- [ZabbixGraphPrototype](#zabbixgraphprototype)
- [ZabbixHostPrototype](#zabbixhostprototype)
- [ZabbixItemPrototype](#zabbixitemprototype)
- [ZabbixLLDOverrideOperation](#zabbixlldoverrideoperation)
- [ZabbixTriggerPrototype](#zabbixtriggerprototype)

| Field | Description |
| --- | --- |
| `DISCOVER` |  |
| `NO_DISCOVER` |  |


#### ZabbixDiscoveryRule



ZabbixDiscoveryRule is a low-level discovery rule of a template or host, as in Zabbix exports.
https://www.zabbix.com/documentation/7.4/en/manual/api/reference/discoveryrule/object



_Appears in:_
- [ZabbixHostSpec](#zabbixhostspec)
- [ZabbixTemplateSpec](#zabbixtemplatespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `uuid` _string_ | UUID is the universal identifier of the object, 32 lowercase hexadecimal characters. When<br />omitted, the operator derives a stable UUID from the template UUID and the identity of the object.<br />Not supported in hosts. |  | Optional: \{\} <br /> |
| `name` _string_ | Name is the name field of Zabbix exports. |  | Required: \{\} <br /> |
| `type` _[ZabbixDiscoveryRuleType](#zabbixdiscoveryruletype)_ | Type is the type field of Zabbix exports. |  | Enum: [ZABBIX_PASSIVE TRAP SIMPLE INTERNAL ZABBIX_ACTIVE EXTERNAL ODBC IPMI SSH TELNET JMX DEPENDENT HTTP_AGENT SNMP_AGENT SCRIPT BROWSER NESTED] <br />Optional: \{\} <br /> |
| `interface_ref` _string_ | InterfaceRef is the interface_ref field of Zabbix exports: the interface_ref of the host<br />interface the check uses, e.g. if1. Supported in hosts only. |  | Optional: \{\} <br /> |
| `snmp_oid` _string_ | SNMPOID is the snmp_oid field of Zabbix exports. |  | Optional: \{\} <br /> |
| `key` _string_ | Key is the key field of Zabbix exports. |  | Required: \{\} <br /> |
| `delay` _string_ | Delay is the delay field of Zabbix exports. |  | Optional: \{\} <br /> |
| `allow_traps` _[ZabbixExportBoolean](#zabbixexportboolean)_ | AllowTraps is the allow_traps field of Zabbix exports. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `allowed_hosts` _string_ | AllowedHosts is the allowed_hosts field of Zabbix exports. |  | Optional: \{\} <br /> |
| `params` _string_ | Params is the params field of Zabbix exports. |  | Optional: \{\} <br /> |
| `ipmi_sensor` _string_ | IPMISensor is the ipmi_sensor field of Zabbix exports. |  | Optional: \{\} <br /> |
| `authtype` _[ZabbixItemAuthType](#zabbixitemauthtype)_ | AuthType is the authtype field of Zabbix exports. |  | Enum: [NONE BASIC NTLM KERBEROS DIGEST PASSWORD PUBLIC_KEY] <br />Optional: \{\} <br /> |
| `username` _string_ | Username is the username field of Zabbix exports. |  | Optional: \{\} <br /> |
| `password` _string_ | Password is the password field of Zabbix exports. |  | Optional: \{\} <br /> |
| `publickey` _string_ | PublicKey is the publickey field of Zabbix exports. |  | Optional: \{\} <br /> |
| `privatekey` _string_ | PrivateKey is the privatekey field of Zabbix exports. |  | Optional: \{\} <br /> |
| `description` _string_ | Description is the description field of Zabbix exports. |  | Optional: \{\} <br /> |
| `jmx_endpoint` _string_ | JMXEndpoint is the jmx_endpoint field of Zabbix exports. |  | Optional: \{\} <br /> |
| `master_item` _[ZabbixItemKeyReference](#zabbixitemkeyreference)_ | MasterItem is the master_item field of Zabbix exports. |  | Optional: \{\} <br /> |
| `timeout` _string_ | Timeout is the timeout field of Zabbix exports. |  | Optional: \{\} <br /> |
| `url` _string_ | URL is the url field of Zabbix exports. |  | Optional: \{\} <br /> |
| `query_fields` _[ZabbixNameValue](#zabbixnamevalue) array_ | QueryFields is the query_fields field of Zabbix exports. |  | Optional: \{\} <br /> |
| `parameters` _[ZabbixNameValue](#zabbixnamevalue) array_ | Parameters is the parameters field of Zabbix exports. |  | Optional: \{\} <br /> |
| `status_codes` _string_ | StatusCodes is the status_codes field of Zabbix exports. |  | Optional: \{\} <br /> |
| `follow_redirects` _[ZabbixExportBoolean](#zabbixexportboolean)_ | FollowRedirects is the follow_redirects field of Zabbix exports. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `post_type` _[ZabbixHTTPPostType](#zabbixhttpposttype)_ | PostType is the post_type field of Zabbix exports. |  | Enum: [RAW JSON XML] <br />Optional: \{\} <br /> |
| `posts` _string_ | Posts is the posts field of Zabbix exports. |  | Optional: \{\} <br /> |
| `http_proxy` _string_ | HTTPProxy is the http_proxy field of Zabbix exports. |  | Optional: \{\} <br /> |
| `headers` _[ZabbixHTTPHeader](#zabbixhttpheader) array_ | Headers is the headers field of Zabbix exports. |  | Optional: \{\} <br /> |
| `retrieve_mode` _[ZabbixHTTPRetrieveMode](#zabbixhttpretrievemode)_ | RetrieveMode is the retrieve_mode field of Zabbix exports. |  | Enum: [BODY HEADERS BOTH] <br />Optional: \{\} <br /> |
| `request_method` _[ZabbixHTTPRequestMethod](#zabbixhttprequestmethod)_ | RequestMethod is the request_method field of Zabbix exports. |  | Enum: [GET POST PUT HEAD] <br />Optional: \{\} <br /> |
| `ssl_cert_file` _string_ | SSLCertFile is the ssl_cert_file field of Zabbix exports. |  | Optional: \{\} <br /> |
| `ssl_key_file` _string_ | SSLKeyFile is the ssl_key_file field of Zabbix exports. |  | Optional: \{\} <br /> |
| `ssl_key_password` _string_ | SSLKeyPassword is the ssl_key_password field of Zabbix exports. |  | Optional: \{\} <br /> |
| `verify_peer` _[ZabbixExportBoolean](#zabbixexportboolean)_ | VerifyPeer is the verify_peer field of Zabbix exports. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `verify_host` _[ZabbixExportBoolean](#zabbixexportboolean)_ | VerifyHost is the verify_host field of Zabbix exports. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `filter` _[ZabbixLLDFilter](#zabbixlldfilter)_ | Filter is the filter field of Zabbix exports. |  | Optional: \{\} <br /> |
| `lifetime_type` _[ZabbixLLDLifetimeType](#zabbixlldlifetimetype)_ | LifetimeType is the lifetime_type field of Zabbix exports. |  | Enum: [DELETE_AFTER DELETE_NEVER DELETE_IMMEDIATELY] <br />Optional: \{\} <br /> |
| `lifetime` _string_ | Lifetime is the lifetime field of Zabbix exports. |  | Optional: \{\} <br /> |
| `enabled_lifetime_type` _[ZabbixLLDEnabledLifetimeType](#zabbixlldenabledlifetimetype)_ | EnabledLifetimeType is the enabled_lifetime_type field of Zabbix exports. |  | Enum: [DISABLE_AFTER DISABLE_NEVER DISABLE_IMMEDIATELY] <br />Optional: \{\} <br /> |
| `enabled_lifetime` _string_ | EnabledLifetime is the enabled_lifetime field of Zabbix exports. |  | Optional: \{\} <br /> |
| `item_prototypes` _[ZabbixItemPrototype](#zabbixitemprototype) array_ | ItemPrototypes is the item_prototypes field of Zabbix exports. |  | Optional: \{\} <br /> |
| `trigger_prototypes` _[ZabbixTriggerPrototype](#zabbixtriggerprototype) array_ | TriggerPrototypes is the trigger_prototypes field of Zabbix exports. |  | Optional: \{\} <br /> |
| `graph_prototypes` _[ZabbixGraphPrototype](#zabbixgraphprototype) array_ | GraphPrototypes is the graph_prototypes field of Zabbix exports. |  | Optional: \{\} <br /> |
| `host_prototypes` _[ZabbixHostPrototype](#zabbixhostprototype) array_ | HostPrototypes is the host_prototypes field of Zabbix exports. |  | MaxItems: 10 <br />Optional: \{\} <br /> |
| `parent_discovery_rule` _[ZabbixItemKeyReference](#zabbixitemkeyreference)_ | ParentDiscoveryRule is the parent_discovery_rule field of Zabbix exports. |  | Optional: \{\} <br /> |
| `discover` _[ZabbixDiscoverMode](#zabbixdiscovermode)_ | Discover is the discover field of Zabbix exports. |  | Enum: [DISCOVER NO_DISCOVER] <br />Optional: \{\} <br /> |
| `lld_macro_paths` _[ZabbixLLDMacroPath](#zabbixlldmacropath) array_ | LLDMacroPaths is the lld_macro_paths field of Zabbix exports. |  | Optional: \{\} <br /> |
| `preprocessing` _[ZabbixLLDPreprocessingStep](#zabbixlldpreprocessingstep) array_ | Preprocessing is the preprocessing field of Zabbix exports. |  | Optional: \{\} <br /> |
| `overrides` _[ZabbixLLDOverride](#zabbixlldoverride) array_ | Overrides is the overrides field of Zabbix exports. |  | Optional: \{\} <br /> |


#### ZabbixDiscoveryRuleType

_Underlying type:_ _string_

ZabbixDiscoveryRuleType is a value of Zabbix exports.

_Validation:_
- Enum: [ZABBIX_PASSIVE TRAP SIMPLE INTERNAL ZABBIX_ACTIVE EXTERNAL ODBC IPMI SSH TELNET JMX DEPENDENT HTTP_AGENT SNMP_AGENT SCRIPT BROWSER NESTED]

_Appears in:_
- [ZabbixDiscoveryRule](#zabbixdiscoveryrule)

| Field | Description |
| --- | --- |
| `ZABBIX_PASSIVE` |  |
| `TRAP` |  |
| `SIMPLE` |  |
| `INTERNAL` |  |
| `ZABBIX_ACTIVE` |  |
| `EXTERNAL` |  |
| `ODBC` |  |
| `IPMI` |  |
| `SSH` |  |
| `TELNET` |  |
| `JMX` |  |
| `DEPENDENT` |  |
| `HTTP_AGENT` |  |
| `SNMP_AGENT` |  |
| `SCRIPT` |  |
| `BROWSER` |  |
| `NESTED` |  |


#### ZabbixEventSource

_Underlying type:_ _string_

ZabbixEventSource is an event source in Zabbix exports.

_Validation:_
- Enum: [TRIGGERS DISCOVERY AUTOREGISTRATION INTERNAL SERVICE]

_Appears in:_
- [ZabbixMessageTemplate](#zabbixmessagetemplate)



#### ZabbixExportBoolean

_Underlying type:_ _string_

ZabbixExportBoolean is a value of Zabbix exports.

_Validation:_
- Enum: [NO YES]

_Appears in:_
- [ZabbixDashboard](#zabbixdashboard)
- [ZabbixDashboardWidget](#zabbixdashboardwidget)
- [ZabbixDiscoveryRule](#zabbixdiscoveryrule)
- [ZabbixGraph](#zabbixgraph)
- [ZabbixGraphPrototype](#zabbixgraphprototype)
- [ZabbixHTTPTest](#zabbixhttptest)
- [ZabbixHTTPTestStep](#zabbixhttpteststep)
- [ZabbixHostInterface](#zabbixhostinterface)
- [ZabbixHostPrototype](#zabbixhostprototype)
- [ZabbixHostPrototypeInterface](#zabbixhostprototypeinterface)
- [ZabbixItem](#zabbixitem)
- [ZabbixItemBase](#zabbixitembase)
- [ZabbixItemCheck](#zabbixitemcheck)
- [ZabbixItemPrototype](#zabbixitemprototype)
- [ZabbixMacroConfig](#zabbixmacroconfig)
- [ZabbixMediaTypeSpec](#zabbixmediatypespec)
- [ZabbixSNMPInterfaceDetails](#zabbixsnmpinterfacedetails)
- [ZabbixTemplateSpec](#zabbixtemplatespec)
- [ZabbixTrigger](#zabbixtrigger)
- [ZabbixTriggerPrototype](#zabbixtriggerprototype)

| Field | Description |
| --- | --- |
| `NO` |  |
| `YES` |  |




#### ZabbixFrontendHTTPAuthentication



ZabbixFrontendHTTPAuthentication configures HTTP authentication.



_Appears in:_
- [ZabbixAuthentication](#zabbixauthentication)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `loginForm` _[ZabbixLoginForm](#zabbixloginform)_ | LoginForm is the default login form. | Zabbix | Enum: [Zabbix HTTP] <br />Optional: \{\} <br /> |
| `stripDomains` _string array_ | StripDomains are the domain names removed from the user names. |  | items:MinLength: 1 <br />items:Pattern: `^[^,]+$` <br />Optional: \{\} <br /> |
| `caseSensitive` _boolean_ | CaseSensitive enables case-sensitive login. | true | Optional: \{\} <br /> |


#### ZabbixGUIAccess

_Underlying type:_ _string_

ZabbixGUIAccess is the frontend authentication method of a user group.

_Validation:_
- Enum: [SystemDefault Internal LDAP Disabled]

_Appears in:_
- [ZabbixUserGroupSpec](#zabbixusergroupspec)

| Field | Description |
| --- | --- |
| `SystemDefault` |  |
| `Internal` |  |
| `LDAP` |  |
| `Disabled` |  |


#### ZabbixGlobal







_Appears in:_
- [ZabbixInstanceSpec](#zabbixinstancespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `commonLabels` _object (keys:string, values:string)_ |  |  |  |
| `zabbixImageTag` _string_ |  |  | MinLength: 1 <br /> |
| `imageRegistry` _string_ |  |  | MinLength: 1 <br /> |
| `imageRepository` _string_ |  |  | MinLength: 1 <br /> |


#### ZabbixGlobalMacro



ZabbixGlobalMacro is the Schema for the zabbixglobalmacros API.
https://www.zabbix.com/documentation/7.4/en/manual/api/reference/usermacro/object#global-macro



_Appears in:_
- [ZabbixGlobalMacroList](#zabbixglobalmacrolist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `zabbix.swisscom.com/v1` | | |
| `kind` _string_ | `ZabbixGlobalMacro` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[ZabbixGlobalMacroSpec](#zabbixglobalmacrospec)_ |  |  |  |


#### ZabbixGlobalMacroList



ZabbixGlobalMacroList contains a list of ZabbixGlobalMacro.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `zabbix.swisscom.com/v1` | | |
| `kind` _string_ | `ZabbixGlobalMacroList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[ZabbixGlobalMacro](#zabbixglobalmacro) array_ |  |  |  |


#### ZabbixGlobalMacroSpec



ZabbixGlobalMacroSpec defines the desired state of a Zabbix global macro.
Global macros have no UUID; the operator tracks them by ID and falls back to the macro name and
context, which Zabbix keeps unique.



_Appears in:_
- [ZabbixGlobalMacro](#zabbixglobalmacro)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `resyncPeriod` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#duration-v1-meta)_ | ResyncPeriod controls how often a successfully reconciled object is<br />checked against Zabbix. Zero disables periodic reconciliation.<br />When omitted, the operator-wide default is used. |  |  |
| `fullDriftCheckPeriod` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#duration-v1-meta)_ | FullDriftCheckPeriod limits full exports of unchanged hosts and templates.<br />Omitted or zero checks on every reconciliation. |  |  |
| `zabbixInstanceSelector` _[LabelSelector](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#labelselector-v1-meta)_ | ZabbixInstanceSelector selects all ZabbixInstances that receive this object.<br />Instances are selected in all namespaces. |  | Required: \{\} <br /> |
| `macro` _string_ | Macro is the macro name with an optional context, e.g. \{$SNMP_COMMUNITY\},<br />\{$LOW_SPACE_LIMIT:"/tmp"\} or \{$LOW_SPACE_LIMIT:regex:"^/var"\}. Equivalent forms, such as quoted<br />and unquoted contexts, identify the same macro. |  | MaxLength: 255 <br />MinLength: 4 <br />Pattern: `^\\{\$[A-Z0-9_.]+(:.*)?\\}$` <br />Required: \{\} <br /> |
| `type` _[ZabbixMacroType](#zabbixmacrotype)_ | Type is the type of the macro. Secret macros must read their value from a Secret. | TEXT | Enum: [TEXT SECRET_TEXT VAULT] <br />Optional: \{\} <br /> |
| `value` _string_ | Value is the macro value. For vault macros, it is the path to the vault secret, e.g.<br />secret/zabbix/database:password. Mutually exclusive with valueFrom. |  | MaxLength: 2048 <br />Optional: \{\} <br /> |
| `valueFrom` _[ZabbixSecretValueSource](#zabbixsecretvaluesource)_ | ValueFrom reads the macro value from a Secret in the operator namespace. The value must not<br />exceed 2048 characters. Mutually exclusive with value. |  | Optional: \{\} <br /> |
| `description` _string_ | Description is the description of the macro. |  | Optional: \{\} <br /> |




#### ZabbixGlobalMacroTargetStatus



ZabbixGlobalMacroTargetStatus is the global macro state in a single ZabbixInstance.



_Appears in:_
- [ZabbixGlobalMacroStatus](#zabbixglobalmacrostatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ |  |  |  |
| `namespace` _string_ |  |  |  |
| `ready` _boolean_ |  |  |  |
| `message` _string_ |  |  |  |
| `observedGeneration` _integer_ |  |  |  |
| `instanceUID` _string_ |  |  |  |
| `reason` _string_ |  |  |  |
| `lastTransitionTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#time-v1-meta)_ |  |  |  |
| `lastDriftCheck` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#time-v1-meta)_ |  |  |  |
| `lastReconcileRequest` _string_ | LastReconcileRequest identifies the last successfully processed manual request. |  |  |
| `globalMacroID` _string_ | GlobalMacroID is the Zabbix ID of the global macro. |  |  |
| `valueChecksum` _string_ | ValueChecksum identifies the value of a secret macro last written to Zabbix. Zabbix does not<br />return secret values, so the checksum is used to detect changes. It is an HMAC-SHA256 keyed<br />with the API token of the operator in the instance. |  | Optional: \{\} <br /> |


#### ZabbixGraph



ZabbixGraph is a graph, as in Zabbix exports.
https://www.zabbix.com/documentation/7.4/en/manual/api/reference/graph/object



_Appears in:_
- [ZabbixGraphPrototype](#zabbixgraphprototype)
- [ZabbixHostSpec](#zabbixhostspec)
- [ZabbixTemplateSpec](#zabbixtemplatespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `uuid` _string_ | UUID is the universal identifier of the object, 32 lowercase hexadecimal characters. When<br />omitted, the operator derives a stable UUID from the template UUID and the identity of the object.<br />Not supported in hosts. |  | Optional: \{\} <br /> |
| `name` _string_ | Name is the name field of Zabbix exports. |  | Required: \{\} <br /> |
| `width` _string_ | Width is the width field of Zabbix exports. |  | Optional: \{\} <br /> |
| `height` _string_ | Height is the height field of Zabbix exports. |  | Optional: \{\} <br /> |
| `yaxismin` _string_ | YAxisMin is the yaxismin field of Zabbix exports. |  | Optional: \{\} <br /> |
| `yaxismax` _string_ | YAxisMax is the yaxismax field of Zabbix exports. |  | Optional: \{\} <br /> |
| `show_work_period` _[ZabbixExportBoolean](#zabbixexportboolean)_ | ShowWorkPeriod is the show_work_period field of Zabbix exports. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `show_triggers` _[ZabbixExportBoolean](#zabbixexportboolean)_ | ShowTriggers is the show_triggers field of Zabbix exports. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `type` _[ZabbixGraphType](#zabbixgraphtype)_ | Type is the type field of Zabbix exports. |  | Enum: [NORMAL STACKED PIE EXPLODED] <br />Optional: \{\} <br /> |
| `show_legend` _[ZabbixExportBoolean](#zabbixexportboolean)_ | ShowLegend is the show_legend field of Zabbix exports. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `show_3d` _[ZabbixExportBoolean](#zabbixexportboolean)_ | Show3D is the show_3d field of Zabbix exports. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `percent_left` _string_ | PercentLeft is the percent_left field of Zabbix exports. |  | Optional: \{\} <br /> |
| `percent_right` _string_ | PercentRight is the percent_right field of Zabbix exports. |  | Optional: \{\} <br /> |
| `ymin_type_1` _[ZabbixGraphYAxisType](#zabbixgraphyaxistype)_ | YMinType1 is the ymin_type_1 field of Zabbix exports. |  | Enum: [CALCULATED FIXED ITEM] <br />Optional: \{\} <br /> |
| `ymin_item_1` _[ZabbixGraphItemReference](#zabbixgraphitemreference)_ | YMinItem1 is the ymin_item_1 field of Zabbix exports. |  | Optional: \{\} <br /> |
| `ymax_type_1` _[ZabbixGraphYAxisType](#zabbixgraphyaxistype)_ | YMaxType1 is the ymax_type_1 field of Zabbix exports. |  | Enum: [CALCULATED FIXED ITEM] <br />Optional: \{\} <br /> |
| `ymax_item_1` _[ZabbixGraphItemReference](#zabbixgraphitemreference)_ | YMaxItem1 is the ymax_item_1 field of Zabbix exports. |  | Optional: \{\} <br /> |
| `graph_items` _[ZabbixGraphItem](#zabbixgraphitem) array_ | GraphItems is the graph_items field of Zabbix exports. |  | MinItems: 1 <br />Required: \{\} <br /> |


#### ZabbixGraphItem



ZabbixGraphItem is an item displayed in a graph.



_Appears in:_
- [ZabbixGraph](#zabbixgraph)
- [ZabbixGraphPrototype](#zabbixgraphprototype)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `sortorder` _string_ | SortOrder is the sortorder field of Zabbix exports. |  | Optional: \{\} <br /> |
| `drawtype` _[ZabbixGraphItemDrawType](#zabbixgraphitemdrawtype)_ | DrawType is the drawtype field of Zabbix exports. |  | Enum: [SINGLE_LINE FILLED_REGION BOLD_LINE DOTTED_LINE DASHED_LINE GRADIENT_LINE] <br />Optional: \{\} <br /> |
| `color` _string_ | Color is the color field of Zabbix exports. |  | Optional: \{\} <br /> |
| `yaxisside` _[ZabbixGraphItemYAxisSide](#zabbixgraphitemyaxisside)_ | YAxisSide is the yaxisside field of Zabbix exports. |  | Enum: [LEFT RIGHT] <br />Optional: \{\} <br /> |
| `calc_fnc` _[ZabbixGraphItemFunction](#zabbixgraphitemfunction)_ | CalcFnc is the calc_fnc field of Zabbix exports. |  | Enum: [MIN AVG MAX ALL LAST] <br />Optional: \{\} <br /> |
| `type` _[ZabbixGraphItemType](#zabbixgraphitemtype)_ | Type is the type field of Zabbix exports. |  | Enum: [SIMPLE GRAPH_SUM] <br />Optional: \{\} <br /> |
| `item` _[ZabbixGraphItemReference](#zabbixgraphitemreference)_ | Item is the item field of Zabbix exports. |  | Required: \{\} <br /> |


#### ZabbixGraphItemDrawType

_Underlying type:_ _string_

ZabbixGraphItemDrawType is a value of Zabbix exports.

_Validation:_
- Enum: [SINGLE_LINE FILLED_REGION BOLD_LINE DOTTED_LINE DASHED_LINE GRADIENT_LINE]

_Appears in:_
- [ZabbixGraphItem](#zabbixgraphitem)

| Field | Description |
| --- | --- |
| `SINGLE_LINE` |  |
| `FILLED_REGION` |  |
| `BOLD_LINE` |  |
| `DOTTED_LINE` |  |
| `DASHED_LINE` |  |
| `GRADIENT_LINE` |  |


#### ZabbixGraphItemFunction

_Underlying type:_ _string_

ZabbixGraphItemFunction is a value of Zabbix exports.

_Validation:_
- Enum: [MIN AVG MAX ALL LAST]

_Appears in:_
- [ZabbixGraphItem](#zabbixgraphitem)

| Field | Description |
| --- | --- |
| `MIN` |  |
| `AVG` |  |
| `MAX` |  |
| `ALL` |  |
| `LAST` |  |


#### ZabbixGraphItemReference



ZabbixGraphItemReference identifies an item by the technical name of its template or host and its key.



_Appears in:_
- [ZabbixGraph](#zabbixgraph)
- [ZabbixGraphItem](#zabbixgraphitem)
- [ZabbixGraphPrototype](#zabbixgraphprototype)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `host` _string_ | Host is the host field of Zabbix exports. |  | Required: \{\} <br /> |
| `key` _string_ | Key is the key field of Zabbix exports. |  | Required: \{\} <br /> |


#### ZabbixGraphItemType

_Underlying type:_ _string_

ZabbixGraphItemType is a value of Zabbix exports.

_Validation:_
- Enum: [SIMPLE GRAPH_SUM]

_Appears in:_
- [ZabbixGraphItem](#zabbixgraphitem)

| Field | Description |
| --- | --- |
| `SIMPLE` |  |
| `GRAPH_SUM` |  |


#### ZabbixGraphItemYAxisSide

_Underlying type:_ _string_

ZabbixGraphItemYAxisSide is a value of Zabbix exports.

_Validation:_
- Enum: [LEFT RIGHT]

_Appears in:_
- [ZabbixGraphItem](#zabbixgraphitem)

| Field | Description |
| --- | --- |
| `LEFT` |  |
| `RIGHT` |  |


#### ZabbixGraphPrototype



ZabbixGraphPrototype is a graph prototype of a discovery rule, as in Zabbix exports.
https://www.zabbix.com/documentation/7.4/en/manual/api/reference/graphprototype/object



_Appears in:_
- [ZabbixDiscoveryRule](#zabbixdiscoveryrule)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `uuid` _string_ | UUID is the universal identifier of the object, 32 lowercase hexadecimal characters. When<br />omitted, the operator derives a stable UUID from the template UUID and the identity of the object.<br />Not supported in hosts. |  | Optional: \{\} <br /> |
| `name` _string_ | Name is the name field of Zabbix exports. |  | Required: \{\} <br /> |
| `width` _string_ | Width is the width field of Zabbix exports. |  | Optional: \{\} <br /> |
| `height` _string_ | Height is the height field of Zabbix exports. |  | Optional: \{\} <br /> |
| `yaxismin` _string_ | YAxisMin is the yaxismin field of Zabbix exports. |  | Optional: \{\} <br /> |
| `yaxismax` _string_ | YAxisMax is the yaxismax field of Zabbix exports. |  | Optional: \{\} <br /> |
| `show_work_period` _[ZabbixExportBoolean](#zabbixexportboolean)_ | ShowWorkPeriod is the show_work_period field of Zabbix exports. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `show_triggers` _[ZabbixExportBoolean](#zabbixexportboolean)_ | ShowTriggers is the show_triggers field of Zabbix exports. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `type` _[ZabbixGraphType](#zabbixgraphtype)_ | Type is the type field of Zabbix exports. |  | Enum: [NORMAL STACKED PIE EXPLODED] <br />Optional: \{\} <br /> |
| `show_legend` _[ZabbixExportBoolean](#zabbixexportboolean)_ | ShowLegend is the show_legend field of Zabbix exports. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `show_3d` _[ZabbixExportBoolean](#zabbixexportboolean)_ | Show3D is the show_3d field of Zabbix exports. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `percent_left` _string_ | PercentLeft is the percent_left field of Zabbix exports. |  | Optional: \{\} <br /> |
| `percent_right` _string_ | PercentRight is the percent_right field of Zabbix exports. |  | Optional: \{\} <br /> |
| `ymin_type_1` _[ZabbixGraphYAxisType](#zabbixgraphyaxistype)_ | YMinType1 is the ymin_type_1 field of Zabbix exports. |  | Enum: [CALCULATED FIXED ITEM] <br />Optional: \{\} <br /> |
| `ymin_item_1` _[ZabbixGraphItemReference](#zabbixgraphitemreference)_ | YMinItem1 is the ymin_item_1 field of Zabbix exports. |  | Optional: \{\} <br /> |
| `ymax_type_1` _[ZabbixGraphYAxisType](#zabbixgraphyaxistype)_ | YMaxType1 is the ymax_type_1 field of Zabbix exports. |  | Enum: [CALCULATED FIXED ITEM] <br />Optional: \{\} <br /> |
| `ymax_item_1` _[ZabbixGraphItemReference](#zabbixgraphitemreference)_ | YMaxItem1 is the ymax_item_1 field of Zabbix exports. |  | Optional: \{\} <br /> |
| `graph_items` _[ZabbixGraphItem](#zabbixgraphitem) array_ | GraphItems is the graph_items field of Zabbix exports. |  | MinItems: 1 <br />Required: \{\} <br /> |
| `discover` _[ZabbixDiscoverMode](#zabbixdiscovermode)_ | Discover is the discover field of Zabbix exports. |  | Enum: [DISCOVER NO_DISCOVER] <br />Optional: \{\} <br /> |


#### ZabbixGraphType

_Underlying type:_ _string_

ZabbixGraphType is a value of Zabbix exports.

_Validation:_
- Enum: [NORMAL STACKED PIE EXPLODED]

_Appears in:_
- [ZabbixGraph](#zabbixgraph)
- [ZabbixGraphPrototype](#zabbixgraphprototype)

| Field | Description |
| --- | --- |
| `NORMAL` |  |
| `STACKED` |  |
| `PIE` |  |
| `EXPLODED` |  |


#### ZabbixGraphYAxisType

_Underlying type:_ _string_

ZabbixGraphYAxisType is a value of Zabbix exports.

_Validation:_
- Enum: [CALCULATED FIXED ITEM]

_Appears in:_
- [ZabbixGraph](#zabbixgraph)
- [ZabbixGraphPrototype](#zabbixgraphprototype)

| Field | Description |
| --- | --- |
| `CALCULATED` |  |
| `FIXED` |  |
| `ITEM` |  |


#### ZabbixGroupSpec



ZabbixGroupSpec defines the desired state of a Zabbix host group or template group.



_Appears in:_
- [ZabbixHostGroup](#zabbixhostgroup)
- [ZabbixTemplateGroup](#zabbixtemplategroup)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `resyncPeriod` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#duration-v1-meta)_ | ResyncPeriod controls how often a successfully reconciled object is<br />checked against Zabbix. Zero disables periodic reconciliation.<br />When omitted, the operator-wide default is used. |  |  |
| `fullDriftCheckPeriod` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#duration-v1-meta)_ | FullDriftCheckPeriod limits full exports of unchanged hosts and templates.<br />Omitted or zero checks on every reconciliation. |  |  |
| `zabbixInstanceSelector` _[LabelSelector](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#labelselector-v1-meta)_ | ZabbixInstanceSelector selects all ZabbixInstances that receive this object.<br />Instances are selected in all namespaces. |  | Required: \{\} <br /> |
| `name` _string_ | Name is the group name in Zabbix. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `uuid` _string_ | UUID is the Zabbix UUID used to identify the group.<br />Zabbix does not allow changing the UUID after creation. |  | Pattern: `^[0-9a-f]\{32\}$` <br />Required: \{\} <br /> |




#### ZabbixGroupTargetStatus



ZabbixGroupTargetStatus is the group state in a single ZabbixInstance.



_Appears in:_
- [ZabbixGroupStatus](#zabbixgroupstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ |  |  |  |
| `namespace` _string_ |  |  |  |
| `ready` _boolean_ |  |  |  |
| `message` _string_ |  |  |  |
| `observedGeneration` _integer_ |  |  |  |
| `instanceUID` _string_ |  |  |  |
| `reason` _string_ |  |  |  |
| `lastTransitionTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#time-v1-meta)_ |  |  |  |
| `lastDriftCheck` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#time-v1-meta)_ |  |  |  |
| `lastReconcileRequest` _string_ | LastReconcileRequest identifies the last successfully processed manual request. |  |  |
| `groupID` _string_ | GroupID is the Zabbix ID of the group (groupid, or proxy_groupid for proxy groups). |  |  |
| `uuid` _string_ | UUID is the Zabbix UUID of the group. Reported for host groups and template groups only. |  |  |
| `flags` _string_ | Flags is the Zabbix origin of the group (0 - plain, 4 - discovered). Reported for host groups only. |  |  |
| `state` _string_ | State is the proxy group state as observed during the last reconciliation<br />(0 - unknown, 1 - offline, 2 - recovering, 3 - online, 4 - degrading). Reported for proxy groups only. |  |  |


#### ZabbixHTTPAuthentication

_Underlying type:_ _string_

ZabbixHTTPAuthentication is a value of Zabbix exports.

_Validation:_
- Enum: [NONE BASIC NTLM KERBEROS DIGEST]

_Appears in:_
- [ZabbixHTTPTest](#zabbixhttptest)

| Field | Description |
| --- | --- |
| `NONE` |  |
| `BASIC` |  |
| `NTLM` |  |
| `KERBEROS` |  |
| `DIGEST` |  |


#### ZabbixHTTPHeader



ZabbixHTTPHeader is an HTTP header or variable.



_Appears in:_
- [ZabbixDiscoveryRule](#zabbixdiscoveryrule)
- [ZabbixHTTPTest](#zabbixhttptest)
- [ZabbixHTTPTestStep](#zabbixhttpteststep)
- [ZabbixItem](#zabbixitem)
- [ZabbixItemBase](#zabbixitembase)
- [ZabbixItemCheck](#zabbixitemcheck)
- [ZabbixItemPrototype](#zabbixitemprototype)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name field of Zabbix exports. |  | Required: \{\} <br /> |
| `value` _string_ | Value is the value field of Zabbix exports. |  | Required: \{\} <br /> |


#### ZabbixHTTPOutputFormat

_Underlying type:_ _string_

ZabbixHTTPOutputFormat is a value of Zabbix exports.

_Validation:_
- Enum: [RAW JSON]

_Appears in:_
- [ZabbixItem](#zabbixitem)
- [ZabbixItemBase](#zabbixitembase)
- [ZabbixItemPrototype](#zabbixitemprototype)

| Field | Description |
| --- | --- |
| `RAW` |  |
| `JSON` |  |


#### ZabbixHTTPPostType

_Underlying type:_ _string_

ZabbixHTTPPostType is a value of Zabbix exports.

_Validation:_
- Enum: [RAW JSON XML]

_Appears in:_
- [ZabbixDiscoveryRule](#zabbixdiscoveryrule)
- [ZabbixItem](#zabbixitem)
- [ZabbixItemBase](#zabbixitembase)
- [ZabbixItemCheck](#zabbixitemcheck)
- [ZabbixItemPrototype](#zabbixitemprototype)

| Field | Description |
| --- | --- |
| `RAW` |  |
| `JSON` |  |
| `XML` |  |


#### ZabbixHTTPRequestMethod

_Underlying type:_ _string_

ZabbixHTTPRequestMethod is a value of Zabbix exports.

_Validation:_
- Enum: [GET POST PUT HEAD]

_Appears in:_
- [ZabbixDiscoveryRule](#zabbixdiscoveryrule)
- [ZabbixItem](#zabbixitem)
- [ZabbixItemBase](#zabbixitembase)
- [ZabbixItemCheck](#zabbixitemcheck)
- [ZabbixItemPrototype](#zabbixitemprototype)

| Field | Description |
| --- | --- |
| `GET` |  |
| `POST` |  |
| `PUT` |  |
| `HEAD` |  |


#### ZabbixHTTPRetrieveMode

_Underlying type:_ _string_

ZabbixHTTPRetrieveMode is a value of Zabbix exports.

_Validation:_
- Enum: [BODY HEADERS BOTH]

_Appears in:_
- [ZabbixDiscoveryRule](#zabbixdiscoveryrule)
- [ZabbixHTTPTestStep](#zabbixhttpteststep)
- [ZabbixItem](#zabbixitem)
- [ZabbixItemBase](#zabbixitembase)
- [ZabbixItemCheck](#zabbixitemcheck)
- [ZabbixItemPrototype](#zabbixitemprototype)

| Field | Description |
| --- | --- |
| `BODY` |  |
| `HEADERS` |  |
| `BOTH` |  |


#### ZabbixHTTPTest



ZabbixHTTPTest is a web scenario, as in Zabbix exports.
https://www.zabbix.com/documentation/7.4/en/manual/api/reference/httptest/object



_Appears in:_
- [ZabbixHostSpec](#zabbixhostspec)
- [ZabbixTemplateSpec](#zabbixtemplatespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `uuid` _string_ | UUID is the universal identifier of the object, 32 lowercase hexadecimal characters. When<br />omitted, the operator derives a stable UUID from the template UUID and the identity of the object.<br />Not supported in hosts. |  | Optional: \{\} <br /> |
| `name` _string_ | Name is the name field of Zabbix exports. |  | Required: \{\} <br /> |
| `delay` _string_ | Delay is the delay field of Zabbix exports. |  | Optional: \{\} <br /> |
| `attempts` _string_ | Attempts is the attempts field of Zabbix exports. |  | Optional: \{\} <br /> |
| `agent` _string_ | Agent is the agent field of Zabbix exports. |  | Optional: \{\} <br /> |
| `http_proxy` _string_ | HTTPProxy is the http_proxy field of Zabbix exports. |  | Optional: \{\} <br /> |
| `variables` _[ZabbixHTTPHeader](#zabbixhttpheader) array_ | Variables is the variables field of Zabbix exports. |  | Optional: \{\} <br /> |
| `headers` _[ZabbixHTTPHeader](#zabbixhttpheader) array_ | Headers is the headers field of Zabbix exports. |  | Optional: \{\} <br /> |
| `authentication` _[ZabbixHTTPAuthentication](#zabbixhttpauthentication)_ | Authentication is the authentication field of Zabbix exports. |  | Enum: [NONE BASIC NTLM KERBEROS DIGEST] <br />Optional: \{\} <br /> |
| `http_user` _string_ | HTTPUser is the http_user field of Zabbix exports. |  | Optional: \{\} <br /> |
| `http_password` _string_ | HTTPPassword is the http_password field of Zabbix exports. |  | Optional: \{\} <br /> |
| `verify_peer` _[ZabbixExportBoolean](#zabbixexportboolean)_ | VerifyPeer is the verify_peer field of Zabbix exports. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `verify_host` _[ZabbixExportBoolean](#zabbixexportboolean)_ | VerifyHost is the verify_host field of Zabbix exports. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `ssl_cert_file` _string_ | SSLCertFile is the ssl_cert_file field of Zabbix exports. |  | Optional: \{\} <br /> |
| `ssl_key_file` _string_ | SSLKeyFile is the ssl_key_file field of Zabbix exports. |  | Optional: \{\} <br /> |
| `ssl_key_password` _string_ | SSLKeyPassword is the ssl_key_password field of Zabbix exports. |  | Optional: \{\} <br /> |
| `steps` _[ZabbixHTTPTestStep](#zabbixhttpteststep) array_ | Steps is the steps field of Zabbix exports. |  | MinItems: 1 <br />Required: \{\} <br /> |
| `tags` _[ZabbixTag](#zabbixtag) array_ | Tags is the tags field of Zabbix exports. |  | Optional: \{\} <br /> |


#### ZabbixHTTPTestStep



ZabbixHTTPTestStep is a step of a web scenario.



_Appears in:_
- [ZabbixHTTPTest](#zabbixhttptest)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name field of Zabbix exports. |  | Required: \{\} <br /> |
| `url` _string_ | URL is the url field of Zabbix exports. |  | Required: \{\} <br /> |
| `query_fields` _[ZabbixNameValue](#zabbixnamevalue) array_ | QueryFields is the query_fields field of Zabbix exports. |  | Optional: \{\} <br /> |
| `posts` _[JSON](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#json-v1-apiextensions-k8s-io)_ | Posts is the posts field of Zabbix exports. |  | Schemaless: \{\} <br />Optional: \{\} <br /> |
| `variables` _[ZabbixHTTPHeader](#zabbixhttpheader) array_ | Variables is the variables field of Zabbix exports. |  | Optional: \{\} <br /> |
| `headers` _[ZabbixHTTPHeader](#zabbixhttpheader) array_ | Headers is the headers field of Zabbix exports. |  | Optional: \{\} <br /> |
| `follow_redirects` _[ZabbixExportBoolean](#zabbixexportboolean)_ | FollowRedirects is the follow_redirects field of Zabbix exports. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `retrieve_mode` _[ZabbixHTTPRetrieveMode](#zabbixhttpretrievemode)_ | RetrieveMode is the retrieve_mode field of Zabbix exports. |  | Enum: [BODY HEADERS BOTH] <br />Optional: \{\} <br /> |
| `timeout` _string_ | Timeout is the timeout field of Zabbix exports. |  | Optional: \{\} <br /> |
| `required` _string_ | Required is the required field of Zabbix exports. |  | Optional: \{\} <br /> |
| `status_codes` _string_ | StatusCodes is the status_codes field of Zabbix exports. |  | Optional: \{\} <br /> |


#### ZabbixHost



ZabbixHost is the Schema for the zabbixhosts API.
https://www.zabbix.com/documentation/7.4/en/manual/api/reference/host/object



_Appears in:_
- [ZabbixHostList](#zabbixhostlist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `zabbix.swisscom.com/v1` | | |
| `kind` _string_ | `ZabbixHost` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[ZabbixHostSpec](#zabbixhostspec)_ |  |  |  |


#### ZabbixHostGroup



ZabbixHostGroup is the Schema for the zabbixhostgroups API.
https://www.zabbix.com/documentation/current/en/manual/api/reference/hostgroup/object



_Appears in:_
- [ZabbixHostGroupList](#zabbixhostgrouplist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `zabbix.swisscom.com/v1` | | |
| `kind` _string_ | `ZabbixHostGroup` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[ZabbixGroupSpec](#zabbixgroupspec)_ |  |  |  |


#### ZabbixHostGroupList



ZabbixHostGroupList contains a list of ZabbixHostGroup.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `zabbix.swisscom.com/v1` | | |
| `kind` _string_ | `ZabbixHostGroupList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[ZabbixHostGroup](#zabbixhostgroup) array_ |  |  |  |


#### ZabbixHostGroupReference



ZabbixHostGroupReference refers to a ZabbixHostGroup resource.



_Appears in:_
- [ZabbixActionCondition](#zabbixactioncondition)
- [ZabbixActionOperation](#zabbixactionoperation)
- [ZabbixHostGroupRight](#zabbixhostgroupright)
- [ZabbixHostPrototype](#zabbixhostprototype)
- [ZabbixHostSpec](#zabbixhostspec)
- [ZabbixScriptSpec](#zabbixscriptspec)
- [ZabbixTagFilter](#zabbixtagfilter)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name of the ZabbixHostGroup resource. The host group must be reconciled to every<br />ZabbixInstance the referencing object is synchronized to. |  | MinLength: 1 <br />Required: \{\} <br /> |


#### ZabbixHostGroupRight



ZabbixHostGroupRight is the permission of a user group to a host group.



_Appears in:_
- [ZabbixUserGroupSpec](#zabbixusergroupspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `hostGroupRef` _[ZabbixHostGroupReference](#zabbixhostgroupreference)_ | HostGroupRef refers to the ZabbixHostGroup resource. |  | Required: \{\} <br /> |
| `permission` _[ZabbixPermission](#zabbixpermission)_ | Permission is the access level to the host group. |  | Enum: [Deny Read ReadWrite] <br />Required: \{\} <br /> |


#### ZabbixHostInterface



ZabbixHostInterface is an interface of a host, as in Zabbix exports.
https://www.zabbix.com/documentation/7.4/en/manual/api/reference/hostinterface/object



_Appears in:_
- [ZabbixHostSpec](#zabbixhostspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `default` _[ZabbixExportBoolean](#zabbixexportboolean)_ | Default marks the default interface of its type. Defaults to YES. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `type` _[ZabbixInterfaceType](#zabbixinterfacetype)_ | Type is the interface type. Defaults to ZABBIX. |  | Enum: [ZABBIX SNMP IPMI JMX] <br />Optional: \{\} <br /> |
| `useip` _[ZabbixExportBoolean](#zabbixexportboolean)_ | UseIP selects whether connections use the IP address (YES) or the DNS name (NO). Defaults to YES. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `ip` _string_ | IP is the IP address of the interface. Defaults to 127.0.0.1. |  | Optional: \{\} <br /> |
| `dns` _string_ | DNS is the DNS name of the interface. |  | Optional: \{\} <br /> |
| `port` _string_ | Port is the port of the interface. Defaults to 10050. |  | Optional: \{\} <br /> |
| `details` _[ZabbixSNMPInterfaceDetails](#zabbixsnmpinterfacedetails)_ | Details are the details of an SNMP interface. |  | Optional: \{\} <br /> |
| `interface_ref` _string_ | InterfaceRef identifies the interface in the export, e.g. if1. Items and discovery rules<br />refer to it with their interface_ref. |  | MinLength: 1 <br />Required: \{\} <br /> |


#### ZabbixHostInventory



ZabbixHostInventory is the inventory of a host, as in Zabbix exports.
https://www.zabbix.com/documentation/7.4/en/manual/api/reference/host/object#host-inventory



_Appears in:_
- [ZabbixHostSpec](#zabbixhostspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _string_ | Type is the type inventory field. |  | Optional: \{\} <br /> |
| `type_full` _string_ | TypeFull is the type_full inventory field. |  | Optional: \{\} <br /> |
| `name` _string_ | Name is the name inventory field. |  | Optional: \{\} <br /> |
| `alias` _string_ | Alias is the alias inventory field. |  | Optional: \{\} <br /> |
| `os` _string_ | OS is the os inventory field. |  | Optional: \{\} <br /> |
| `os_full` _string_ | OSFull is the os_full inventory field. |  | Optional: \{\} <br /> |
| `os_short` _string_ | OSShort is the os_short inventory field. |  | Optional: \{\} <br /> |
| `serialno_a` _string_ | SerialnoA is the serialno_a inventory field. |  | Optional: \{\} <br /> |
| `serialno_b` _string_ | SerialnoB is the serialno_b inventory field. |  | Optional: \{\} <br /> |
| `tag` _string_ | Tag is the tag inventory field. |  | Optional: \{\} <br /> |
| `asset_tag` _string_ | AssetTag is the asset_tag inventory field. |  | Optional: \{\} <br /> |
| `macaddress_a` _string_ | MacaddressA is the macaddress_a inventory field. |  | Optional: \{\} <br /> |
| `macaddress_b` _string_ | MacaddressB is the macaddress_b inventory field. |  | Optional: \{\} <br /> |
| `hardware` _string_ | Hardware is the hardware inventory field. |  | Optional: \{\} <br /> |
| `hardware_full` _string_ | HardwareFull is the hardware_full inventory field. |  | Optional: \{\} <br /> |
| `software` _string_ | Software is the software inventory field. |  | Optional: \{\} <br /> |
| `software_full` _string_ | SoftwareFull is the software_full inventory field. |  | Optional: \{\} <br /> |
| `software_app_a` _string_ | SoftwareAppA is the software_app_a inventory field. |  | Optional: \{\} <br /> |
| `software_app_b` _string_ | SoftwareAppB is the software_app_b inventory field. |  | Optional: \{\} <br /> |
| `software_app_c` _string_ | SoftwareAppC is the software_app_c inventory field. |  | Optional: \{\} <br /> |
| `software_app_d` _string_ | SoftwareAppD is the software_app_d inventory field. |  | Optional: \{\} <br /> |
| `software_app_e` _string_ | SoftwareAppE is the software_app_e inventory field. |  | Optional: \{\} <br /> |
| `contact` _string_ | Contact is the contact inventory field. |  | Optional: \{\} <br /> |
| `location` _string_ | Location is the location inventory field. |  | Optional: \{\} <br /> |
| `location_lat` _string_ | LocationLat is the location_lat inventory field. |  | Optional: \{\} <br /> |
| `location_lon` _string_ | LocationLon is the location_lon inventory field. |  | Optional: \{\} <br /> |
| `notes` _string_ | Notes is the notes inventory field. |  | Optional: \{\} <br /> |
| `chassis` _string_ | Chassis is the chassis inventory field. |  | Optional: \{\} <br /> |
| `model` _string_ | Model is the model inventory field. |  | Optional: \{\} <br /> |
| `hw_arch` _string_ | HWArch is the hw_arch inventory field. |  | Optional: \{\} <br /> |
| `vendor` _string_ | Vendor is the vendor inventory field. |  | Optional: \{\} <br /> |
| `contract_number` _string_ | ContractNumber is the contract_number inventory field. |  | Optional: \{\} <br /> |
| `installer_name` _string_ | InstallerName is the installer_name inventory field. |  | Optional: \{\} <br /> |
| `url_a` _string_ | URLA is the url_a inventory field. |  | Optional: \{\} <br /> |
| `url_b` _string_ | URLB is the url_b inventory field. |  | Optional: \{\} <br /> |
| `url_c` _string_ | URLC is the url_c inventory field. |  | Optional: \{\} <br /> |
| `host_networks` _string_ | HostNetworks is the host_networks inventory field. |  | Optional: \{\} <br /> |
| `host_netmask` _string_ | HostNetmask is the host_netmask inventory field. |  | Optional: \{\} <br /> |
| `host_router` _string_ | HostRouter is the host_router inventory field. |  | Optional: \{\} <br /> |
| `oob_ip` _string_ | OOBIP is the oob_ip inventory field. |  | Optional: \{\} <br /> |
| `oob_netmask` _string_ | OOBNetmask is the oob_netmask inventory field. |  | Optional: \{\} <br /> |
| `oob_router` _string_ | OOBRouter is the oob_router inventory field. |  | Optional: \{\} <br /> |
| `date_hw_purchase` _string_ | DateHWPurchase is the date_hw_purchase inventory field. |  | Optional: \{\} <br /> |
| `date_hw_install` _string_ | DateHWInstall is the date_hw_install inventory field. |  | Optional: \{\} <br /> |
| `date_hw_expiry` _string_ | DateHWExpiry is the date_hw_expiry inventory field. |  | Optional: \{\} <br /> |
| `date_hw_decomm` _string_ | DateHWDecomm is the date_hw_decomm inventory field. |  | Optional: \{\} <br /> |
| `site_address_a` _string_ | SiteAddressA is the site_address_a inventory field. |  | Optional: \{\} <br /> |
| `site_address_b` _string_ | SiteAddressB is the site_address_b inventory field. |  | Optional: \{\} <br /> |
| `site_address_c` _string_ | SiteAddressC is the site_address_c inventory field. |  | Optional: \{\} <br /> |
| `site_city` _string_ | SiteCity is the site_city inventory field. |  | Optional: \{\} <br /> |
| `site_state` _string_ | SiteState is the site_state inventory field. |  | Optional: \{\} <br /> |
| `site_country` _string_ | SiteCountry is the site_country inventory field. |  | Optional: \{\} <br /> |
| `site_zip` _string_ | SiteZip is the site_zip inventory field. |  | Optional: \{\} <br /> |
| `site_rack` _string_ | SiteRack is the site_rack inventory field. |  | Optional: \{\} <br /> |
| `site_notes` _string_ | SiteNotes is the site_notes inventory field. |  | Optional: \{\} <br /> |
| `poc_1_name` _string_ | POC1Name is the poc_1_name inventory field. |  | Optional: \{\} <br /> |
| `poc_1_email` _string_ | POC1Email is the poc_1_email inventory field. |  | Optional: \{\} <br /> |
| `poc_1_phone_a` _string_ | POC1PhoneA is the poc_1_phone_a inventory field. |  | Optional: \{\} <br /> |
| `poc_1_phone_b` _string_ | POC1PhoneB is the poc_1_phone_b inventory field. |  | Optional: \{\} <br /> |
| `poc_1_cell` _string_ | POC1Cell is the poc_1_cell inventory field. |  | Optional: \{\} <br /> |
| `poc_1_screen` _string_ | POC1Screen is the poc_1_screen inventory field. |  | Optional: \{\} <br /> |
| `poc_1_notes` _string_ | POC1Notes is the poc_1_notes inventory field. |  | Optional: \{\} <br /> |
| `poc_2_name` _string_ | POC2Name is the poc_2_name inventory field. |  | Optional: \{\} <br /> |
| `poc_2_email` _string_ | POC2Email is the poc_2_email inventory field. |  | Optional: \{\} <br /> |
| `poc_2_phone_a` _string_ | POC2PhoneA is the poc_2_phone_a inventory field. |  | Optional: \{\} <br /> |
| `poc_2_phone_b` _string_ | POC2PhoneB is the poc_2_phone_b inventory field. |  | Optional: \{\} <br /> |
| `poc_2_cell` _string_ | POC2Cell is the poc_2_cell inventory field. |  | Optional: \{\} <br /> |
| `poc_2_screen` _string_ | POC2Screen is the poc_2_screen inventory field. |  | Optional: \{\} <br /> |
| `poc_2_notes` _string_ | POC2Notes is the poc_2_notes inventory field. |  | Optional: \{\} <br /> |


#### ZabbixHostList



ZabbixHostList contains a list of ZabbixHost.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `zabbix.swisscom.com/v1` | | |
| `kind` _string_ | `ZabbixHostList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[ZabbixHost](#zabbixhost) array_ |  |  |  |


#### ZabbixHostMacro



ZabbixHostMacro is a user macro of a host, host prototype or template. Host macros have no
resource of their own; they are declared in the specs of the resources they belong to.



_Appears in:_
- [ZabbixTemplateSpec](#zabbixtemplatespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `macro` _string_ | Macro is the macro name with an optional context, e.g. \{$SNMP_COMMUNITY\},<br />\{$LOW_SPACE_LIMIT:"/tmp"\} or \{$LOW_SPACE_LIMIT:regex:"^/var"\}. Equivalent forms, such as quoted<br />and unquoted contexts, identify the same macro. |  | MaxLength: 255 <br />MinLength: 4 <br />Pattern: `^\\{\$[A-Z0-9_.]+(:.*)?\\}$` <br />Required: \{\} <br /> |
| `type` _[ZabbixMacroType](#zabbixmacrotype)_ | Type is the type of the macro. Secret macros must read their value from a Secret. | TEXT | Enum: [TEXT SECRET_TEXT VAULT] <br />Optional: \{\} <br /> |
| `value` _string_ | Value is the macro value. For vault macros, it is the path to the vault secret, e.g.<br />secret/zabbix/database:password. Mutually exclusive with valueFrom. |  | MaxLength: 2048 <br />Optional: \{\} <br /> |
| `valueFrom` _[ZabbixSecretValueSource](#zabbixsecretvaluesource)_ | ValueFrom reads the macro value from a Secret in the operator namespace. The value must not<br />exceed 2048 characters. Mutually exclusive with value. |  | Optional: \{\} <br /> |
| `description` _string_ | Description is the description of the macro. |  | Optional: \{\} <br /> |
| `config` _[ZabbixMacroConfig](#zabbixmacroconfig)_ | Config defines how the macro is displayed in the Host Wizard. Supported by template macros only. |  | Optional: \{\} <br /> |


#### ZabbixHostMonitoredBy

_Underlying type:_ _string_

ZabbixHostMonitoredBy is the source that monitors a host, a value of Zabbix exports.

_Validation:_
- Enum: [SERVER PROXY PROXY_GROUP]

_Appears in:_
- [ZabbixHostSpec](#zabbixhostspec)

| Field | Description |
| --- | --- |
| `SERVER` |  |
| `PROXY` |  |
| `PROXY_GROUP` |  |


#### ZabbixHostPrototype



ZabbixHostPrototype is a host prototype of a discovery rule, as in Zabbix exports, except that
host groups and templates are referenced by resource name.
https://www.zabbix.com/documentation/7.4/en/manual/api/reference/hostprototype/object



_Appears in:_
- [ZabbixDiscoveryRule](#zabbixdiscoveryrule)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `uuid` _string_ | UUID is the universal identifier of the object, 32 lowercase hexadecimal characters. When<br />omitted, the operator derives a stable UUID from the template UUID and the identity of the object.<br />Not supported in hosts. |  | Optional: \{\} <br /> |
| `host` _string_ | Host is the host field of Zabbix exports. |  | Required: \{\} <br /> |
| `name` _string_ | Name is the name field of Zabbix exports. |  | Optional: \{\} <br /> |
| `discover` _[ZabbixDiscoverMode](#zabbixdiscovermode)_ | Discover is the discover field of Zabbix exports. |  | Enum: [DISCOVER NO_DISCOVER] <br />Optional: \{\} <br /> |
| `inventory_mode` _[ZabbixInventoryMode](#zabbixinventorymode)_ | InventoryMode is the inventory_mode field of Zabbix exports. |  | Enum: [DISABLED MANUAL AUTOMATIC] <br />Optional: \{\} <br /> |
| `hostGroupRefs` _[ZabbixHostGroupReference](#zabbixhostgroupreference) array_ | HostGroupRefs are the ZabbixHostGroup resources that discovered hosts are added to. |  | MaxItems: 100 <br />MinItems: 1 <br />Required: \{\} <br /> |
| `group_prototypes` _[ZabbixNameReference](#zabbixnamereference) array_ | GroupPrototypes is the group_prototypes field of Zabbix exports. |  | Optional: \{\} <br /> |
| `templateRefs` _[ZabbixTemplateReference](#zabbixtemplatereference) array_ | TemplateRefs are the ZabbixTemplate resources linked to the discovered hosts. |  | MaxItems: 100 <br />Optional: \{\} <br /> |
| `macros` _[ZabbixMacro](#zabbixmacro) array_ | Macros are the user macros of the discovered hosts. |  | MaxItems: 100 <br />Optional: \{\} <br /> |
| `tags` _[ZabbixTag](#zabbixtag) array_ | Tags is the tags field of Zabbix exports. |  | Optional: \{\} <br /> |
| `custom_interfaces` _[ZabbixExportBoolean](#zabbixexportboolean)_ | CustomInterfaces is the custom_interfaces field of Zabbix exports. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `interfaces` _[ZabbixHostPrototypeInterface](#zabbixhostprototypeinterface) array_ | Interfaces is the interfaces field of Zabbix exports. |  | Optional: \{\} <br /> |


#### ZabbixHostPrototypeInterface



ZabbixHostPrototypeInterface is a custom interface of a host prototype.



_Appears in:_
- [ZabbixHostPrototype](#zabbixhostprototype)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `default` _[ZabbixExportBoolean](#zabbixexportboolean)_ | Default is the default field of Zabbix exports. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `type` _[ZabbixInterfaceType](#zabbixinterfacetype)_ | Type is the type field of Zabbix exports. |  | Enum: [ZABBIX SNMP IPMI JMX] <br />Optional: \{\} <br /> |
| `useip` _[ZabbixExportBoolean](#zabbixexportboolean)_ | UseIP is the useip field of Zabbix exports. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `ip` _string_ | IP is the ip field of Zabbix exports. |  | Optional: \{\} <br /> |
| `dns` _string_ | DNS is the dns field of Zabbix exports. |  | Optional: \{\} <br /> |
| `port` _string_ | Port is the port field of Zabbix exports. |  | Optional: \{\} <br /> |
| `details` _[ZabbixSNMPInterfaceDetails](#zabbixsnmpinterfacedetails)_ | Details is the details field of Zabbix exports. |  | Optional: \{\} <br /> |


#### ZabbixHostReference



ZabbixHostReference refers to a ZabbixHost resource.



_Appears in:_
- [ZabbixActionCondition](#zabbixactioncondition)
- [ZabbixActionOperation](#zabbixactionoperation)
- [ZabbixTriggerReference](#zabbixtriggerreference)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name of the ZabbixHost resource. The host must be reconciled to every<br />ZabbixInstance the referencing object is synchronized to. |  | MinLength: 1 <br />Required: \{\} <br /> |


#### ZabbixHostSpec



ZabbixHostSpec defines the desired state of a Zabbix host. Apart from the operator fields
(zabbixInstanceSelector, resyncPeriod, the references, ipmiPasswordFrom, the TLS fields and the
valueFrom of macros), its fields match a host of a Zabbix YAML or JSON export, so that an
exported host can be used as the spec. The groups, templates, proxy and proxy_group of the
export are replaced by hostGroupRefs, templateRefs, proxyRef and proxyGroupRef, and the
top-level triggers and graphs of the export that belong to the host are moved into the spec.
Hosts have no UUIDs: uuid fields of items and other entities must not be set.
https://www.zabbix.com/documentation/7.4/en/manual/api/reference/host/object



_Appears in:_
- [ZabbixHost](#zabbixhost)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `resyncPeriod` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#duration-v1-meta)_ | ResyncPeriod controls how often a successfully reconciled object is<br />checked against Zabbix. Zero disables periodic reconciliation.<br />When omitted, the operator-wide default is used. |  |  |
| `fullDriftCheckPeriod` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#duration-v1-meta)_ | FullDriftCheckPeriod limits full exports of unchanged hosts and templates.<br />Omitted or zero checks on every reconciliation. |  |  |
| `zabbixInstanceSelector` _[LabelSelector](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#labelselector-v1-meta)_ | ZabbixInstanceSelector selects all ZabbixInstances that receive this object.<br />Instances are selected in all namespaces. |  | Required: \{\} <br /> |
| `host` _string_ | Host is the technical name of the host. Zabbix requires it to be unique. Changing it renames<br />the host in Zabbix. |  | MaxLength: 128 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `name` _string_ | Name is the visible name of the host. Defaults to the technical name. |  | MaxLength: 128 <br />Optional: \{\} <br /> |
| `description` _string_ | Description is the description of the host. |  | Optional: \{\} <br /> |
| `monitored_by` _[ZabbixHostMonitoredBy](#zabbixhostmonitoredby)_ | MonitoredBy is the source that monitors the host. Defaults to SERVER. |  | Enum: [SERVER PROXY PROXY_GROUP] <br />Optional: \{\} <br /> |
| `proxyRef` _[ZabbixProxyReference](#zabbixproxyreference)_ | ProxyRef is the ZabbixProxy that monitors the host. Replaces the proxy of Zabbix exports.<br />Required when monitored_by is PROXY. |  | Optional: \{\} <br /> |
| `proxyGroupRef` _[ZabbixProxyGroupReference](#zabbixproxygroupreference)_ | ProxyGroupRef is the ZabbixProxyGroup that monitors the host. Replaces the proxy_group of<br />Zabbix exports. Required when monitored_by is PROXY_GROUP. |  | Optional: \{\} <br /> |
| `ipmi_authtype` _[ZabbixIPMIAuthType](#zabbixipmiauthtype)_ | IPMIAuthType is the IPMI authentication algorithm. Defaults to DEFAULT. |  | Enum: [DEFAULT NONE MD2 MD5 STRAIGHT OEM RMCP_PLUS] <br />Optional: \{\} <br /> |
| `ipmi_privilege` _[ZabbixIPMIPrivilege](#zabbixipmiprivilege)_ | IPMIPrivilege is the IPMI privilege level. Defaults to USER. |  | Enum: [CALLBACK USER OPERATOR ADMIN OEM] <br />Optional: \{\} <br /> |
| `ipmi_username` _string_ | IPMIUsername is the IPMI username. |  | MaxLength: 16 <br />Optional: \{\} <br /> |
| `ipmi_password` _string_ | IPMIPassword is the IPMI password. Prefer ipmiPasswordFrom, which reads it from a Secret. |  | MaxLength: 20 <br />Optional: \{\} <br /> |
| `ipmiPasswordFrom` _[ZabbixSecretValueSource](#zabbixsecretvaluesource)_ | IPMIPasswordFrom reads the IPMI password from a Secret in the operator namespace instead of<br />ipmi_password. |  | Optional: \{\} <br /> |
| `hostGroupRefs` _[ZabbixHostGroupReference](#zabbixhostgroupreference) array_ | HostGroupRefs are the ZabbixHostGroups of the host. Replaces the groups of Zabbix exports. |  | MinItems: 1 <br />Required: \{\} <br /> |
| `templateRefs` _[ZabbixTemplateReference](#zabbixtemplatereference) array_ | TemplateRefs are the ZabbixTemplates linked to the host. Replaces the templates of Zabbix<br />exports. |  | Optional: \{\} <br /> |
| `interfaces` _[ZabbixHostInterface](#zabbixhostinterface) array_ | Interfaces are the interfaces of the host. |  | Optional: \{\} <br /> |
| `items` _[ZabbixItem](#zabbixitem) array_ | Items are the items of the host. |  | Optional: \{\} <br /> |
| `discovery_rules` _[ZabbixDiscoveryRule](#zabbixdiscoveryrule) array_ | DiscoveryRules are the low-level discovery rules of the host. |  | MaxItems: 500 <br />Optional: \{\} <br /> |
| `httptests` _[ZabbixHTTPTest](#zabbixhttptest) array_ | HTTPTests are the web scenarios of the host. |  | Optional: \{\} <br /> |
| `macros` _[ZabbixMacro](#zabbixmacro) array_ | Macros are the user macros of the host. |  | MaxItems: 1000 <br />Optional: \{\} <br /> |
| `inventory_mode` _[ZabbixInventoryMode](#zabbixinventorymode)_ | InventoryMode is the host inventory mode. Defaults to DISABLED. |  | Enum: [DISABLED MANUAL AUTOMATIC] <br />Optional: \{\} <br /> |
| `inventory` _[ZabbixHostInventory](#zabbixhostinventory)_ | Inventory is the host inventory. Ignored when inventory_mode is DISABLED. With AUTOMATIC<br />mode, fields populated by items should be omitted. |  | Optional: \{\} <br /> |
| `tags` _[ZabbixTag](#zabbixtag) array_ | Tags are the tags of the host. |  | Optional: \{\} <br /> |
| `valuemaps` _[ZabbixValueMap](#zabbixvaluemap) array_ | ValueMaps are the value maps of the host. |  | Optional: \{\} <br /> |
| `triggers` _[ZabbixTrigger](#zabbixtrigger) array_ | Triggers are the triggers of the host whose expressions reference more than one item.<br />Zabbix exports them at the top level of the export instead of in the host. |  | Optional: \{\} <br /> |
| `graphs` _[ZabbixGraph](#zabbixgraph) array_ | Graphs are the graphs of the host. Zabbix exports them at the top level of the export<br />instead of in the host. |  | Optional: \{\} <br /> |
| `tlsConnect` _[ZabbixProxyEncryption](#zabbixproxyencryption)_ | TLSConnect is the encryption of connections to the host. Not part of Zabbix exports. | NoEncryption | Enum: [NoEncryption PSK Certificate] <br />Optional: \{\} <br /> |
| `tlsAccept` _[ZabbixProxyEncryption](#zabbixproxyencryption) array_ | TLSAccept is the set of encryption types accepted from the host. Not part of Zabbix exports. | [NoEncryption] | Enum: [NoEncryption PSK Certificate] <br />MaxItems: 3 <br />MinItems: 1 <br />Optional: \{\} <br /> |
| `tlsIssuer` _string_ | TLSIssuer is the certificate issuer. Used only with certificate encryption. |  | MaxLength: 1024 <br />Optional: \{\} <br /> |
| `tlsSubject` _string_ | TLSSubject is the certificate subject. Used only with certificate encryption. |  | MaxLength: 1024 <br />Optional: \{\} <br /> |
| `tlsPSKIdentity` _[ZabbixSecretValueSource](#zabbixsecretvaluesource)_ | TLSPSKIdentity is the PSK identity, read from a Secret in the operator namespace.<br />Required when PSK encryption is used. The value must not exceed 128 characters. |  | Optional: \{\} <br /> |
| `tlsPSK` _[ZabbixSecretValueSource](#zabbixsecretvaluesource)_ | TLSPSK is the pre-shared key, read from a Secret in the operator namespace. Required when PSK<br />encryption is used. The value must be at least 32 hexadecimal digits. |  | Optional: \{\} <br /> |




#### ZabbixHostTargetStatus



ZabbixHostTargetStatus is the host state in a single ZabbixInstance.



_Appears in:_
- [ZabbixHostStatus](#zabbixhoststatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ |  |  |  |
| `namespace` _string_ |  |  |  |
| `ready` _boolean_ |  |  |  |
| `message` _string_ |  |  |  |
| `observedGeneration` _integer_ |  |  |  |
| `instanceUID` _string_ |  |  |  |
| `reason` _string_ |  |  |  |
| `lastTransitionTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#time-v1-meta)_ |  |  |  |
| `lastDriftCheck` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#time-v1-meta)_ |  |  |  |
| `lastReconcileRequest` _string_ | LastReconcileRequest identifies the last successfully processed manual request. |  |  |
| `hostID` _string_ | HostID is the Zabbix ID of the host. |  |  |
| `documentChecksum` _string_ | DocumentChecksum identifies the export document last imported. The document contains secret<br />values, which Zabbix does not export, so the checksum is an HMAC-SHA256 keyed with the API<br />token of the operator in the instance. |  | Optional: \{\} <br /> |
| `exportChecksum` _string_ | ExportChecksum is the SHA-256 checksum of the Zabbix export of the object after the last<br />import. A different checksum of the current export means that the object was changed in<br />Zabbix, and the document is imported again. |  | Optional: \{\} <br /> |
| `tlsPSKChecksum` _string_ | TLSPSKChecksum is the HMAC-SHA256 checksum of the PSK identity and PSK last written to Zabbix,<br />keyed with the API token of the operator in the instance. Zabbix does not return PSKs, so<br />the checksum is used to detect Secret changes. |  | Optional: \{\} <br /> |


#### ZabbixIPMIAuthType

_Underlying type:_ _string_

ZabbixIPMIAuthType is the IPMI authentication algorithm, a value of Zabbix exports.

_Validation:_
- Enum: [DEFAULT NONE MD2 MD5 STRAIGHT OEM RMCP_PLUS]

_Appears in:_
- [ZabbixHostSpec](#zabbixhostspec)



#### ZabbixIPMIPrivilege

_Underlying type:_ _string_

ZabbixIPMIPrivilege is the IPMI privilege level, a value of Zabbix exports.

_Validation:_
- Enum: [CALLBACK USER OPERATOR ADMIN OEM]

_Appears in:_
- [ZabbixHostSpec](#zabbixhostspec)



#### ZabbixImage







_Appears in:_
- [ZabbixAgent](#zabbixagent)
- [ZabbixServer](#zabbixserver)
- [ZabbixWebServer](#zabbixwebserver)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `registry` _string_ |  |  |  |
| `repository` _string_ |  |  |  |
| `name` _string_ |  |  | MinLength: 1 <br /> |
| `tag` _string_ |  |  |  |
| `pullPolicy` _[PullPolicy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#pullpolicy-v1-core)_ |  |  |  |
| `pullSecrets` _[LocalObjectReference](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#localobjectreference-v1-core) array_ |  |  |  |


#### ZabbixImportStatus



ZabbixImportStatus identifies the document last imported into an instance and the export of
the imported object, so that changes of either are detected without comparing the documents.



_Appears in:_
- [ZabbixHostTargetStatus](#zabbixhosttargetstatus)
- [ZabbixTemplateTargetStatus](#zabbixtemplatetargetstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `documentChecksum` _string_ | DocumentChecksum identifies the export document last imported. The document contains secret<br />values, which Zabbix does not export, so the checksum is an HMAC-SHA256 keyed with the API<br />token of the operator in the instance. |  | Optional: \{\} <br /> |
| `exportChecksum` _string_ | ExportChecksum is the SHA-256 checksum of the Zabbix export of the object after the last<br />import. A different checksum of the current export means that the object was changed in<br />Zabbix, and the document is imported again. |  | Optional: \{\} <br /> |


#### ZabbixIngress







_Appears in:_
- [ZabbixWebServer](#zabbixwebserver)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ |  |  |  |
| `annotations` _object (keys:string, values:string)_ |  |  |  |
| `hosts` _[ZabbixIngressHost](#zabbixingresshost) array_ |  |  |  |
| `tls` _[IngressTLS](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#ingresstls-v1-networking) array_ |  |  |  |
| `ingressClassName` _string_ |  |  |  |


#### ZabbixIngressHost







_Appears in:_
- [ZabbixIngress](#zabbixingress)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `host` _string_ |  |  |  |
| `paths` _[HTTPIngressPath](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#httpingresspath-v1-networking) array_ |  |  |  |


#### ZabbixInstance



ZabbixInstance is the Schema for the zabbixinstances API



_Appears in:_
- [ZabbixInstanceList](#zabbixinstancelist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `zabbix.swisscom.com/v1` | | |
| `kind` _string_ | `ZabbixInstance` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[ZabbixInstanceSpec](#zabbixinstancespec)_ | spec defines the desired state of ZabbixInstance |  | Required: \{\} <br /> |


#### ZabbixInstanceList



ZabbixInstanceList contains a list of ZabbixInstance





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `zabbix.swisscom.com/v1` | | |
| `kind` _string_ | `ZabbixInstanceList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[ZabbixInstance](#zabbixinstance) array_ |  |  |  |


#### ZabbixInstanceSpec



ZabbixInstanceSpec defines the desired state of ZabbixInstance



_Appears in:_
- [ZabbixInstance](#zabbixinstance)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `global` _[ZabbixGlobal](#zabbixglobal)_ |  |  |  |
| `mysql` _[ZabbixMySQL](#zabbixmysql)_ |  |  |  |
| `server` _[ZabbixServer](#zabbixserver)_ |  | \{  \} |  |
| `webServer` _[ZabbixWebServer](#zabbixwebserver)_ |  | \{  \} |  |
| `agent` _[ZabbixAgent](#zabbixagent)_ |  | \{  \} |  |
| `authentication` _[ZabbixAuthentication](#zabbixauthentication)_ | Authentication configures the authentication settings in Zabbix. When it is not set, the<br />operator does not manage them. |  | Optional: \{\} <br /> |




#### ZabbixInterfaceType

_Underlying type:_ _string_

ZabbixInterfaceType is a value of Zabbix exports.

_Validation:_
- Enum: [ZABBIX SNMP IPMI JMX]

_Appears in:_
- [ZabbixHostInterface](#zabbixhostinterface)
- [ZabbixHostPrototypeInterface](#zabbixhostprototypeinterface)

| Field | Description |
| --- | --- |
| `ZABBIX` |  |
| `SNMP` |  |
| `IPMI` |  |
| `JMX` |  |


#### ZabbixInventoryField

_Underlying type:_ _string_

ZabbixInventoryField is a value of Zabbix exports.

_Validation:_
- Enum: [NONE ALIAS ASSET_TAG CHASSIS CONTACT CONTRACT_NUMBER DATE_HW_DECOMM DATE_HW_EXPIRY DATE_HW_INSTALL DATE_HW_PURCHASE DEPLOYMENT_STATUS HARDWARE HARDWARE_FULL HOST_NETMASK HOST_NETWORKS HOST_ROUTER HW_ARCH INSTALLER_NAME LOCATION LOCATION_LAT LOCATION_LON MACADDRESS_A MACADDRESS_B MODEL NAME NOTES OOB_IP OOB_NETMASK OOB_ROUTER OS OS_FULL OS_SHORT POC_1_CELL POC_1_EMAIL POC_1_NAME POC_1_NOTES POC_1_PHONE_A POC_1_PHONE_B POC_1_SCREEN POC_2_CELL POC_2_EMAIL POC_2_NAME POC_2_NOTES POC_2_PHONE_A POC_2_PHONE_B POC_2_SCREEN SERIALNO_A SERIALNO_B SITE_ADDRESS_A SITE_ADDRESS_B SITE_ADDRESS_C SITE_CITY SITE_COUNTRY SITE_NOTES SITE_RACK SITE_STATE SITE_ZIP SOFTWARE SOFTWARE_APP_A SOFTWARE_APP_B SOFTWARE_APP_C SOFTWARE_APP_D SOFTWARE_APP_E SOFTWARE_FULL TAG TYPE TYPE_FULL URL_A URL_B URL_C VENDOR]

_Appears in:_
- [ZabbixItem](#zabbixitem)

| Field | Description |
| --- | --- |
| `NONE` |  |
| `ALIAS` |  |
| `ASSET_TAG` |  |
| `CHASSIS` |  |
| `CONTACT` |  |
| `CONTRACT_NUMBER` |  |
| `DATE_HW_DECOMM` |  |
| `DATE_HW_EXPIRY` |  |
| `DATE_HW_INSTALL` |  |
| `DATE_HW_PURCHASE` |  |
| `DEPLOYMENT_STATUS` |  |
| `HARDWARE` |  |
| `HARDWARE_FULL` |  |
| `HOST_NETMASK` |  |
| `HOST_NETWORKS` |  |
| `HOST_ROUTER` |  |
| `HW_ARCH` |  |
| `INSTALLER_NAME` |  |
| `LOCATION` |  |
| `LOCATION_LAT` |  |
| `LOCATION_LON` |  |
| `MACADDRESS_A` |  |
| `MACADDRESS_B` |  |
| `MODEL` |  |
| `NAME` |  |
| `NOTES` |  |
| `OOB_IP` |  |
| `OOB_NETMASK` |  |
| `OOB_ROUTER` |  |
| `OS` |  |
| `OS_FULL` |  |
| `OS_SHORT` |  |
| `POC_1_CELL` |  |
| `POC_1_EMAIL` |  |
| `POC_1_NAME` |  |
| `POC_1_NOTES` |  |
| `POC_1_PHONE_A` |  |
| `POC_1_PHONE_B` |  |
| `POC_1_SCREEN` |  |
| `POC_2_CELL` |  |
| `POC_2_EMAIL` |  |
| `POC_2_NAME` |  |
| `POC_2_NOTES` |  |
| `POC_2_PHONE_A` |  |
| `POC_2_PHONE_B` |  |
| `POC_2_SCREEN` |  |
| `SERIALNO_A` |  |
| `SERIALNO_B` |  |
| `SITE_ADDRESS_A` |  |
| `SITE_ADDRESS_B` |  |
| `SITE_ADDRESS_C` |  |
| `SITE_CITY` |  |
| `SITE_COUNTRY` |  |
| `SITE_NOTES` |  |
| `SITE_RACK` |  |
| `SITE_STATE` |  |
| `SITE_ZIP` |  |
| `SOFTWARE` |  |
| `SOFTWARE_APP_A` |  |
| `SOFTWARE_APP_B` |  |
| `SOFTWARE_APP_C` |  |
| `SOFTWARE_APP_D` |  |
| `SOFTWARE_APP_E` |  |
| `SOFTWARE_FULL` |  |
| `TAG` |  |
| `TYPE` |  |
| `TYPE_FULL` |  |
| `URL_A` |  |
| `URL_B` |  |
| `URL_C` |  |
| `VENDOR` |  |


#### ZabbixInventoryMode

_Underlying type:_ _string_

ZabbixInventoryMode is a value of Zabbix exports.

_Validation:_
- Enum: [DISABLED MANUAL AUTOMATIC]

_Appears in:_
- [ZabbixHostPrototype](#zabbixhostprototype)
- [ZabbixHostSpec](#zabbixhostspec)
- [ZabbixLLDOverrideOperation](#zabbixlldoverrideoperation)

| Field | Description |
| --- | --- |
| `DISABLED` |  |
| `MANUAL` |  |
| `AUTOMATIC` |  |


#### ZabbixItem



ZabbixItem is an item of a template or host, as in Zabbix exports.
https://www.zabbix.com/documentation/7.4/en/manual/api/reference/item/object



_Appears in:_
- [ZabbixHostSpec](#zabbixhostspec)
- [ZabbixTemplateSpec](#zabbixtemplatespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `uuid` _string_ | UUID is the universal identifier of the object, 32 lowercase hexadecimal characters. When<br />omitted, the operator derives a stable UUID from the template UUID and the identity of the object.<br />Not supported in hosts. |  | Optional: \{\} <br /> |
| `name` _string_ | Name is the name field of Zabbix exports. |  | Required: \{\} <br /> |
| `type` _[ZabbixItemType](#zabbixitemtype)_ | Type is the type field of Zabbix exports. |  | Enum: [ZABBIX_PASSIVE TRAP SIMPLE INTERNAL ZABBIX_ACTIVE EXTERNAL ODBC IPMI SSH TELNET CALCULATED JMX SNMP_TRAP DEPENDENT HTTP_AGENT SNMP_AGENT SCRIPT BROWSER] <br />Optional: \{\} <br /> |
| `interface_ref` _string_ | InterfaceRef is the interface_ref field of Zabbix exports: the interface_ref of the host<br />interface the check uses, e.g. if1. Supported in hosts only. |  | Optional: \{\} <br /> |
| `snmp_oid` _string_ | SNMPOID is the snmp_oid field of Zabbix exports. |  | Optional: \{\} <br /> |
| `key` _string_ | Key is the key field of Zabbix exports. |  | Required: \{\} <br /> |
| `delay` _string_ | Delay is the delay field of Zabbix exports. |  | Optional: \{\} <br /> |
| `allow_traps` _[ZabbixExportBoolean](#zabbixexportboolean)_ | AllowTraps is the allow_traps field of Zabbix exports. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `allowed_hosts` _string_ | AllowedHosts is the allowed_hosts field of Zabbix exports. |  | Optional: \{\} <br /> |
| `params` _string_ | Params is the params field of Zabbix exports. |  | Optional: \{\} <br /> |
| `ipmi_sensor` _string_ | IPMISensor is the ipmi_sensor field of Zabbix exports. |  | Optional: \{\} <br /> |
| `authtype` _[ZabbixItemAuthType](#zabbixitemauthtype)_ | AuthType is the authtype field of Zabbix exports. |  | Enum: [NONE BASIC NTLM KERBEROS DIGEST PASSWORD PUBLIC_KEY] <br />Optional: \{\} <br /> |
| `username` _string_ | Username is the username field of Zabbix exports. |  | Optional: \{\} <br /> |
| `password` _string_ | Password is the password field of Zabbix exports. |  | Optional: \{\} <br /> |
| `publickey` _string_ | PublicKey is the publickey field of Zabbix exports. |  | Optional: \{\} <br /> |
| `privatekey` _string_ | PrivateKey is the privatekey field of Zabbix exports. |  | Optional: \{\} <br /> |
| `description` _string_ | Description is the description field of Zabbix exports. |  | Optional: \{\} <br /> |
| `jmx_endpoint` _string_ | JMXEndpoint is the jmx_endpoint field of Zabbix exports. |  | Optional: \{\} <br /> |
| `master_item` _[ZabbixItemKeyReference](#zabbixitemkeyreference)_ | MasterItem is the master_item field of Zabbix exports. |  | Optional: \{\} <br /> |
| `timeout` _string_ | Timeout is the timeout field of Zabbix exports. |  | Optional: \{\} <br /> |
| `url` _string_ | URL is the url field of Zabbix exports. |  | Optional: \{\} <br /> |
| `query_fields` _[ZabbixNameValue](#zabbixnamevalue) array_ | QueryFields is the query_fields field of Zabbix exports. |  | Optional: \{\} <br /> |
| `parameters` _[ZabbixNameValue](#zabbixnamevalue) array_ | Parameters is the parameters field of Zabbix exports. |  | Optional: \{\} <br /> |
| `status_codes` _string_ | StatusCodes is the status_codes field of Zabbix exports. |  | Optional: \{\} <br /> |
| `follow_redirects` _[ZabbixExportBoolean](#zabbixexportboolean)_ | FollowRedirects is the follow_redirects field of Zabbix exports. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `post_type` _[ZabbixHTTPPostType](#zabbixhttpposttype)_ | PostType is the post_type field of Zabbix exports. |  | Enum: [RAW JSON XML] <br />Optional: \{\} <br /> |
| `posts` _string_ | Posts is the posts field of Zabbix exports. |  | Optional: \{\} <br /> |
| `http_proxy` _string_ | HTTPProxy is the http_proxy field of Zabbix exports. |  | Optional: \{\} <br /> |
| `headers` _[ZabbixHTTPHeader](#zabbixhttpheader) array_ | Headers is the headers field of Zabbix exports. |  | Optional: \{\} <br /> |
| `retrieve_mode` _[ZabbixHTTPRetrieveMode](#zabbixhttpretrievemode)_ | RetrieveMode is the retrieve_mode field of Zabbix exports. |  | Enum: [BODY HEADERS BOTH] <br />Optional: \{\} <br /> |
| `request_method` _[ZabbixHTTPRequestMethod](#zabbixhttprequestmethod)_ | RequestMethod is the request_method field of Zabbix exports. |  | Enum: [GET POST PUT HEAD] <br />Optional: \{\} <br /> |
| `ssl_cert_file` _string_ | SSLCertFile is the ssl_cert_file field of Zabbix exports. |  | Optional: \{\} <br /> |
| `ssl_key_file` _string_ | SSLKeyFile is the ssl_key_file field of Zabbix exports. |  | Optional: \{\} <br /> |
| `ssl_key_password` _string_ | SSLKeyPassword is the ssl_key_password field of Zabbix exports. |  | Optional: \{\} <br /> |
| `verify_peer` _[ZabbixExportBoolean](#zabbixexportboolean)_ | VerifyPeer is the verify_peer field of Zabbix exports. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `verify_host` _[ZabbixExportBoolean](#zabbixexportboolean)_ | VerifyHost is the verify_host field of Zabbix exports. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `history` _string_ | History is the history field of Zabbix exports. |  | Optional: \{\} <br /> |
| `value_type` _[ZabbixItemValueType](#zabbixitemvaluetype)_ | ValueType is the value_type field of Zabbix exports. |  | Enum: [FLOAT CHAR LOG UNSIGNED TEXT BINARY] <br />Optional: \{\} <br /> |
| `trends` _string_ | Trends is the trends field of Zabbix exports. |  | Optional: \{\} <br /> |
| `units` _string_ | Units is the units field of Zabbix exports. |  | Optional: \{\} <br /> |
| `valuemap` _[ZabbixNameReference](#zabbixnamereference)_ | Valuemap is the valuemap field of Zabbix exports. |  | Optional: \{\} <br /> |
| `logtimefmt` _string_ | LogTimeFmt is the logtimefmt field of Zabbix exports. |  | Optional: \{\} <br /> |
| `preprocessing` _[ZabbixPreprocessingStep](#zabbixpreprocessingstep) array_ | Preprocessing is the preprocessing field of Zabbix exports. |  | Optional: \{\} <br /> |
| `output_format` _[ZabbixHTTPOutputFormat](#zabbixhttpoutputformat)_ | OutputFormat is the output_format field of Zabbix exports. |  | Enum: [RAW JSON] <br />Optional: \{\} <br /> |
| `tags` _[ZabbixTag](#zabbixtag) array_ | Tags is the tags field of Zabbix exports. |  | Optional: \{\} <br /> |
| `inventory_link` _[ZabbixInventoryField](#zabbixinventoryfield)_ | InventoryLink is the inventory_link field of Zabbix exports. |  | Enum: [NONE ALIAS ASSET_TAG CHASSIS CONTACT CONTRACT_NUMBER DATE_HW_DECOMM DATE_HW_EXPIRY DATE_HW_INSTALL DATE_HW_PURCHASE DEPLOYMENT_STATUS HARDWARE HARDWARE_FULL HOST_NETMASK HOST_NETWORKS HOST_ROUTER HW_ARCH INSTALLER_NAME LOCATION LOCATION_LAT LOCATION_LON MACADDRESS_A MACADDRESS_B MODEL NAME NOTES OOB_IP OOB_NETMASK OOB_ROUTER OS OS_FULL OS_SHORT POC_1_CELL POC_1_EMAIL POC_1_NAME POC_1_NOTES POC_1_PHONE_A POC_1_PHONE_B POC_1_SCREEN POC_2_CELL POC_2_EMAIL POC_2_NAME POC_2_NOTES POC_2_PHONE_A POC_2_PHONE_B POC_2_SCREEN SERIALNO_A SERIALNO_B SITE_ADDRESS_A SITE_ADDRESS_B SITE_ADDRESS_C SITE_CITY SITE_COUNTRY SITE_NOTES SITE_RACK SITE_STATE SITE_ZIP SOFTWARE SOFTWARE_APP_A SOFTWARE_APP_B SOFTWARE_APP_C SOFTWARE_APP_D SOFTWARE_APP_E SOFTWARE_FULL TAG TYPE TYPE_FULL URL_A URL_B URL_C VENDOR] <br />Optional: \{\} <br /> |
| `triggers` _[ZabbixTrigger](#zabbixtrigger) array_ | Triggers is the triggers field of Zabbix exports. |  | Optional: \{\} <br /> |


#### ZabbixItemAuthType

_Underlying type:_ _string_

ZabbixItemAuthType is a value of Zabbix exports.

_Validation:_
- Enum: [NONE BASIC NTLM KERBEROS DIGEST PASSWORD PUBLIC_KEY]

_Appears in:_
- [ZabbixDiscoveryRule](#zabbixdiscoveryrule)
- [ZabbixItem](#zabbixitem)
- [ZabbixItemBase](#zabbixitembase)
- [ZabbixItemCheck](#zabbixitemcheck)
- [ZabbixItemPrototype](#zabbixitemprototype)

| Field | Description |
| --- | --- |
| `NONE` |  |
| `BASIC` |  |
| `NTLM` |  |
| `KERBEROS` |  |
| `DIGEST` |  |
| `PASSWORD` |  |
| `PUBLIC_KEY` |  |


#### ZabbixItemBase



ZabbixItemBase are the fields shared by items and item prototypes.



_Appears in:_
- [ZabbixItem](#zabbixitem)
- [ZabbixItemPrototype](#zabbixitemprototype)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `uuid` _string_ | UUID is the universal identifier of the object, 32 lowercase hexadecimal characters. When<br />omitted, the operator derives a stable UUID from the template UUID and the identity of the object.<br />Not supported in hosts. |  | Optional: \{\} <br /> |
| `name` _string_ | Name is the name field of Zabbix exports. |  | Required: \{\} <br /> |
| `type` _[ZabbixItemType](#zabbixitemtype)_ | Type is the type field of Zabbix exports. |  | Enum: [ZABBIX_PASSIVE TRAP SIMPLE INTERNAL ZABBIX_ACTIVE EXTERNAL ODBC IPMI SSH TELNET CALCULATED JMX SNMP_TRAP DEPENDENT HTTP_AGENT SNMP_AGENT SCRIPT BROWSER] <br />Optional: \{\} <br /> |
| `interface_ref` _string_ | InterfaceRef is the interface_ref field of Zabbix exports: the interface_ref of the host<br />interface the check uses, e.g. if1. Supported in hosts only. |  | Optional: \{\} <br /> |
| `snmp_oid` _string_ | SNMPOID is the snmp_oid field of Zabbix exports. |  | Optional: \{\} <br /> |
| `key` _string_ | Key is the key field of Zabbix exports. |  | Required: \{\} <br /> |
| `delay` _string_ | Delay is the delay field of Zabbix exports. |  | Optional: \{\} <br /> |
| `allow_traps` _[ZabbixExportBoolean](#zabbixexportboolean)_ | AllowTraps is the allow_traps field of Zabbix exports. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `allowed_hosts` _string_ | AllowedHosts is the allowed_hosts field of Zabbix exports. |  | Optional: \{\} <br /> |
| `params` _string_ | Params is the params field of Zabbix exports. |  | Optional: \{\} <br /> |
| `ipmi_sensor` _string_ | IPMISensor is the ipmi_sensor field of Zabbix exports. |  | Optional: \{\} <br /> |
| `authtype` _[ZabbixItemAuthType](#zabbixitemauthtype)_ | AuthType is the authtype field of Zabbix exports. |  | Enum: [NONE BASIC NTLM KERBEROS DIGEST PASSWORD PUBLIC_KEY] <br />Optional: \{\} <br /> |
| `username` _string_ | Username is the username field of Zabbix exports. |  | Optional: \{\} <br /> |
| `password` _string_ | Password is the password field of Zabbix exports. |  | Optional: \{\} <br /> |
| `publickey` _string_ | PublicKey is the publickey field of Zabbix exports. |  | Optional: \{\} <br /> |
| `privatekey` _string_ | PrivateKey is the privatekey field of Zabbix exports. |  | Optional: \{\} <br /> |
| `description` _string_ | Description is the description field of Zabbix exports. |  | Optional: \{\} <br /> |
| `jmx_endpoint` _string_ | JMXEndpoint is the jmx_endpoint field of Zabbix exports. |  | Optional: \{\} <br /> |
| `master_item` _[ZabbixItemKeyReference](#zabbixitemkeyreference)_ | MasterItem is the master_item field of Zabbix exports. |  | Optional: \{\} <br /> |
| `timeout` _string_ | Timeout is the timeout field of Zabbix exports. |  | Optional: \{\} <br /> |
| `url` _string_ | URL is the url field of Zabbix exports. |  | Optional: \{\} <br /> |
| `query_fields` _[ZabbixNameValue](#zabbixnamevalue) array_ | QueryFields is the query_fields field of Zabbix exports. |  | Optional: \{\} <br /> |
| `parameters` _[ZabbixNameValue](#zabbixnamevalue) array_ | Parameters is the parameters field of Zabbix exports. |  | Optional: \{\} <br /> |
| `status_codes` _string_ | StatusCodes is the status_codes field of Zabbix exports. |  | Optional: \{\} <br /> |
| `follow_redirects` _[ZabbixExportBoolean](#zabbixexportboolean)_ | FollowRedirects is the follow_redirects field of Zabbix exports. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `post_type` _[ZabbixHTTPPostType](#zabbixhttpposttype)_ | PostType is the post_type field of Zabbix exports. |  | Enum: [RAW JSON XML] <br />Optional: \{\} <br /> |
| `posts` _string_ | Posts is the posts field of Zabbix exports. |  | Optional: \{\} <br /> |
| `http_proxy` _string_ | HTTPProxy is the http_proxy field of Zabbix exports. |  | Optional: \{\} <br /> |
| `headers` _[ZabbixHTTPHeader](#zabbixhttpheader) array_ | Headers is the headers field of Zabbix exports. |  | Optional: \{\} <br /> |
| `retrieve_mode` _[ZabbixHTTPRetrieveMode](#zabbixhttpretrievemode)_ | RetrieveMode is the retrieve_mode field of Zabbix exports. |  | Enum: [BODY HEADERS BOTH] <br />Optional: \{\} <br /> |
| `request_method` _[ZabbixHTTPRequestMethod](#zabbixhttprequestmethod)_ | RequestMethod is the request_method field of Zabbix exports. |  | Enum: [GET POST PUT HEAD] <br />Optional: \{\} <br /> |
| `ssl_cert_file` _string_ | SSLCertFile is the ssl_cert_file field of Zabbix exports. |  | Optional: \{\} <br /> |
| `ssl_key_file` _string_ | SSLKeyFile is the ssl_key_file field of Zabbix exports. |  | Optional: \{\} <br /> |
| `ssl_key_password` _string_ | SSLKeyPassword is the ssl_key_password field of Zabbix exports. |  | Optional: \{\} <br /> |
| `verify_peer` _[ZabbixExportBoolean](#zabbixexportboolean)_ | VerifyPeer is the verify_peer field of Zabbix exports. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `verify_host` _[ZabbixExportBoolean](#zabbixexportboolean)_ | VerifyHost is the verify_host field of Zabbix exports. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `history` _string_ | History is the history field of Zabbix exports. |  | Optional: \{\} <br /> |
| `value_type` _[ZabbixItemValueType](#zabbixitemvaluetype)_ | ValueType is the value_type field of Zabbix exports. |  | Enum: [FLOAT CHAR LOG UNSIGNED TEXT BINARY] <br />Optional: \{\} <br /> |
| `trends` _string_ | Trends is the trends field of Zabbix exports. |  | Optional: \{\} <br /> |
| `units` _string_ | Units is the units field of Zabbix exports. |  | Optional: \{\} <br /> |
| `valuemap` _[ZabbixNameReference](#zabbixnamereference)_ | Valuemap is the valuemap field of Zabbix exports. |  | Optional: \{\} <br /> |
| `logtimefmt` _string_ | LogTimeFmt is the logtimefmt field of Zabbix exports. |  | Optional: \{\} <br /> |
| `preprocessing` _[ZabbixPreprocessingStep](#zabbixpreprocessingstep) array_ | Preprocessing is the preprocessing field of Zabbix exports. |  | Optional: \{\} <br /> |
| `output_format` _[ZabbixHTTPOutputFormat](#zabbixhttpoutputformat)_ | OutputFormat is the output_format field of Zabbix exports. |  | Enum: [RAW JSON] <br />Optional: \{\} <br /> |
| `tags` _[ZabbixTag](#zabbixtag) array_ | Tags is the tags field of Zabbix exports. |  | Optional: \{\} <br /> |


#### ZabbixItemCheck



ZabbixItemCheck are the data collection fields shared by items, item prototypes and discovery rules.



_Appears in:_
- [ZabbixDiscoveryRule](#zabbixdiscoveryrule)
- [ZabbixItem](#zabbixitem)
- [ZabbixItemBase](#zabbixitembase)
- [ZabbixItemPrototype](#zabbixitemprototype)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `interface_ref` _string_ | InterfaceRef is the interface_ref field of Zabbix exports: the interface_ref of the host<br />interface the check uses, e.g. if1. Supported in hosts only. |  | Optional: \{\} <br /> |
| `snmp_oid` _string_ | SNMPOID is the snmp_oid field of Zabbix exports. |  | Optional: \{\} <br /> |
| `key` _string_ | Key is the key field of Zabbix exports. |  | Required: \{\} <br /> |
| `delay` _string_ | Delay is the delay field of Zabbix exports. |  | Optional: \{\} <br /> |
| `allow_traps` _[ZabbixExportBoolean](#zabbixexportboolean)_ | AllowTraps is the allow_traps field of Zabbix exports. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `allowed_hosts` _string_ | AllowedHosts is the allowed_hosts field of Zabbix exports. |  | Optional: \{\} <br /> |
| `params` _string_ | Params is the params field of Zabbix exports. |  | Optional: \{\} <br /> |
| `ipmi_sensor` _string_ | IPMISensor is the ipmi_sensor field of Zabbix exports. |  | Optional: \{\} <br /> |
| `authtype` _[ZabbixItemAuthType](#zabbixitemauthtype)_ | AuthType is the authtype field of Zabbix exports. |  | Enum: [NONE BASIC NTLM KERBEROS DIGEST PASSWORD PUBLIC_KEY] <br />Optional: \{\} <br /> |
| `username` _string_ | Username is the username field of Zabbix exports. |  | Optional: \{\} <br /> |
| `password` _string_ | Password is the password field of Zabbix exports. |  | Optional: \{\} <br /> |
| `publickey` _string_ | PublicKey is the publickey field of Zabbix exports. |  | Optional: \{\} <br /> |
| `privatekey` _string_ | PrivateKey is the privatekey field of Zabbix exports. |  | Optional: \{\} <br /> |
| `description` _string_ | Description is the description field of Zabbix exports. |  | Optional: \{\} <br /> |
| `jmx_endpoint` _string_ | JMXEndpoint is the jmx_endpoint field of Zabbix exports. |  | Optional: \{\} <br /> |
| `master_item` _[ZabbixItemKeyReference](#zabbixitemkeyreference)_ | MasterItem is the master_item field of Zabbix exports. |  | Optional: \{\} <br /> |
| `timeout` _string_ | Timeout is the timeout field of Zabbix exports. |  | Optional: \{\} <br /> |
| `url` _string_ | URL is the url field of Zabbix exports. |  | Optional: \{\} <br /> |
| `query_fields` _[ZabbixNameValue](#zabbixnamevalue) array_ | QueryFields is the query_fields field of Zabbix exports. |  | Optional: \{\} <br /> |
| `parameters` _[ZabbixNameValue](#zabbixnamevalue) array_ | Parameters is the parameters field of Zabbix exports. |  | Optional: \{\} <br /> |
| `status_codes` _string_ | StatusCodes is the status_codes field of Zabbix exports. |  | Optional: \{\} <br /> |
| `follow_redirects` _[ZabbixExportBoolean](#zabbixexportboolean)_ | FollowRedirects is the follow_redirects field of Zabbix exports. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `post_type` _[ZabbixHTTPPostType](#zabbixhttpposttype)_ | PostType is the post_type field of Zabbix exports. |  | Enum: [RAW JSON XML] <br />Optional: \{\} <br /> |
| `posts` _string_ | Posts is the posts field of Zabbix exports. |  | Optional: \{\} <br /> |
| `http_proxy` _string_ | HTTPProxy is the http_proxy field of Zabbix exports. |  | Optional: \{\} <br /> |
| `headers` _[ZabbixHTTPHeader](#zabbixhttpheader) array_ | Headers is the headers field of Zabbix exports. |  | Optional: \{\} <br /> |
| `retrieve_mode` _[ZabbixHTTPRetrieveMode](#zabbixhttpretrievemode)_ | RetrieveMode is the retrieve_mode field of Zabbix exports. |  | Enum: [BODY HEADERS BOTH] <br />Optional: \{\} <br /> |
| `request_method` _[ZabbixHTTPRequestMethod](#zabbixhttprequestmethod)_ | RequestMethod is the request_method field of Zabbix exports. |  | Enum: [GET POST PUT HEAD] <br />Optional: \{\} <br /> |
| `ssl_cert_file` _string_ | SSLCertFile is the ssl_cert_file field of Zabbix exports. |  | Optional: \{\} <br /> |
| `ssl_key_file` _string_ | SSLKeyFile is the ssl_key_file field of Zabbix exports. |  | Optional: \{\} <br /> |
| `ssl_key_password` _string_ | SSLKeyPassword is the ssl_key_password field of Zabbix exports. |  | Optional: \{\} <br /> |
| `verify_peer` _[ZabbixExportBoolean](#zabbixexportboolean)_ | VerifyPeer is the verify_peer field of Zabbix exports. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `verify_host` _[ZabbixExportBoolean](#zabbixexportboolean)_ | VerifyHost is the verify_host field of Zabbix exports. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |


#### ZabbixItemKeyReference



ZabbixItemKeyReference identifies an item or discovery rule of the same template or host by key.



_Appears in:_
- [ZabbixDiscoveryRule](#zabbixdiscoveryrule)
- [ZabbixItem](#zabbixitem)
- [ZabbixItemBase](#zabbixitembase)
- [ZabbixItemCheck](#zabbixitemcheck)
- [ZabbixItemPrototype](#zabbixitemprototype)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `key` _string_ | Key is the key field of Zabbix exports. |  | Required: \{\} <br /> |


#### ZabbixItemPrototype



ZabbixItemPrototype is an item prototype of a discovery rule, as in Zabbix exports.
https://www.zabbix.com/documentation/7.4/en/manual/api/reference/itemprototype/object



_Appears in:_
- [ZabbixDiscoveryRule](#zabbixdiscoveryrule)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `uuid` _string_ | UUID is the universal identifier of the object, 32 lowercase hexadecimal characters. When<br />omitted, the operator derives a stable UUID from the template UUID and the identity of the object.<br />Not supported in hosts. |  | Optional: \{\} <br /> |
| `name` _string_ | Name is the name field of Zabbix exports. |  | Required: \{\} <br /> |
| `type` _[ZabbixItemType](#zabbixitemtype)_ | Type is the type field of Zabbix exports. |  | Enum: [ZABBIX_PASSIVE TRAP SIMPLE INTERNAL ZABBIX_ACTIVE EXTERNAL ODBC IPMI SSH TELNET CALCULATED JMX SNMP_TRAP DEPENDENT HTTP_AGENT SNMP_AGENT SCRIPT BROWSER] <br />Optional: \{\} <br /> |
| `interface_ref` _string_ | InterfaceRef is the interface_ref field of Zabbix exports: the interface_ref of the host<br />interface the check uses, e.g. if1. Supported in hosts only. |  | Optional: \{\} <br /> |
| `snmp_oid` _string_ | SNMPOID is the snmp_oid field of Zabbix exports. |  | Optional: \{\} <br /> |
| `key` _string_ | Key is the key field of Zabbix exports. |  | Required: \{\} <br /> |
| `delay` _string_ | Delay is the delay field of Zabbix exports. |  | Optional: \{\} <br /> |
| `allow_traps` _[ZabbixExportBoolean](#zabbixexportboolean)_ | AllowTraps is the allow_traps field of Zabbix exports. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `allowed_hosts` _string_ | AllowedHosts is the allowed_hosts field of Zabbix exports. |  | Optional: \{\} <br /> |
| `params` _string_ | Params is the params field of Zabbix exports. |  | Optional: \{\} <br /> |
| `ipmi_sensor` _string_ | IPMISensor is the ipmi_sensor field of Zabbix exports. |  | Optional: \{\} <br /> |
| `authtype` _[ZabbixItemAuthType](#zabbixitemauthtype)_ | AuthType is the authtype field of Zabbix exports. |  | Enum: [NONE BASIC NTLM KERBEROS DIGEST PASSWORD PUBLIC_KEY] <br />Optional: \{\} <br /> |
| `username` _string_ | Username is the username field of Zabbix exports. |  | Optional: \{\} <br /> |
| `password` _string_ | Password is the password field of Zabbix exports. |  | Optional: \{\} <br /> |
| `publickey` _string_ | PublicKey is the publickey field of Zabbix exports. |  | Optional: \{\} <br /> |
| `privatekey` _string_ | PrivateKey is the privatekey field of Zabbix exports. |  | Optional: \{\} <br /> |
| `description` _string_ | Description is the description field of Zabbix exports. |  | Optional: \{\} <br /> |
| `jmx_endpoint` _string_ | JMXEndpoint is the jmx_endpoint field of Zabbix exports. |  | Optional: \{\} <br /> |
| `master_item` _[ZabbixItemKeyReference](#zabbixitemkeyreference)_ | MasterItem is the master_item field of Zabbix exports. |  | Optional: \{\} <br /> |
| `timeout` _string_ | Timeout is the timeout field of Zabbix exports. |  | Optional: \{\} <br /> |
| `url` _string_ | URL is the url field of Zabbix exports. |  | Optional: \{\} <br /> |
| `query_fields` _[ZabbixNameValue](#zabbixnamevalue) array_ | QueryFields is the query_fields field of Zabbix exports. |  | Optional: \{\} <br /> |
| `parameters` _[ZabbixNameValue](#zabbixnamevalue) array_ | Parameters is the parameters field of Zabbix exports. |  | Optional: \{\} <br /> |
| `status_codes` _string_ | StatusCodes is the status_codes field of Zabbix exports. |  | Optional: \{\} <br /> |
| `follow_redirects` _[ZabbixExportBoolean](#zabbixexportboolean)_ | FollowRedirects is the follow_redirects field of Zabbix exports. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `post_type` _[ZabbixHTTPPostType](#zabbixhttpposttype)_ | PostType is the post_type field of Zabbix exports. |  | Enum: [RAW JSON XML] <br />Optional: \{\} <br /> |
| `posts` _string_ | Posts is the posts field of Zabbix exports. |  | Optional: \{\} <br /> |
| `http_proxy` _string_ | HTTPProxy is the http_proxy field of Zabbix exports. |  | Optional: \{\} <br /> |
| `headers` _[ZabbixHTTPHeader](#zabbixhttpheader) array_ | Headers is the headers field of Zabbix exports. |  | Optional: \{\} <br /> |
| `retrieve_mode` _[ZabbixHTTPRetrieveMode](#zabbixhttpretrievemode)_ | RetrieveMode is the retrieve_mode field of Zabbix exports. |  | Enum: [BODY HEADERS BOTH] <br />Optional: \{\} <br /> |
| `request_method` _[ZabbixHTTPRequestMethod](#zabbixhttprequestmethod)_ | RequestMethod is the request_method field of Zabbix exports. |  | Enum: [GET POST PUT HEAD] <br />Optional: \{\} <br /> |
| `ssl_cert_file` _string_ | SSLCertFile is the ssl_cert_file field of Zabbix exports. |  | Optional: \{\} <br /> |
| `ssl_key_file` _string_ | SSLKeyFile is the ssl_key_file field of Zabbix exports. |  | Optional: \{\} <br /> |
| `ssl_key_password` _string_ | SSLKeyPassword is the ssl_key_password field of Zabbix exports. |  | Optional: \{\} <br /> |
| `verify_peer` _[ZabbixExportBoolean](#zabbixexportboolean)_ | VerifyPeer is the verify_peer field of Zabbix exports. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `verify_host` _[ZabbixExportBoolean](#zabbixexportboolean)_ | VerifyHost is the verify_host field of Zabbix exports. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `history` _string_ | History is the history field of Zabbix exports. |  | Optional: \{\} <br /> |
| `value_type` _[ZabbixItemValueType](#zabbixitemvaluetype)_ | ValueType is the value_type field of Zabbix exports. |  | Enum: [FLOAT CHAR LOG UNSIGNED TEXT BINARY] <br />Optional: \{\} <br /> |
| `trends` _string_ | Trends is the trends field of Zabbix exports. |  | Optional: \{\} <br /> |
| `units` _string_ | Units is the units field of Zabbix exports. |  | Optional: \{\} <br /> |
| `valuemap` _[ZabbixNameReference](#zabbixnamereference)_ | Valuemap is the valuemap field of Zabbix exports. |  | Optional: \{\} <br /> |
| `logtimefmt` _string_ | LogTimeFmt is the logtimefmt field of Zabbix exports. |  | Optional: \{\} <br /> |
| `preprocessing` _[ZabbixPreprocessingStep](#zabbixpreprocessingstep) array_ | Preprocessing is the preprocessing field of Zabbix exports. |  | Optional: \{\} <br /> |
| `output_format` _[ZabbixHTTPOutputFormat](#zabbixhttpoutputformat)_ | OutputFormat is the output_format field of Zabbix exports. |  | Enum: [RAW JSON] <br />Optional: \{\} <br /> |
| `tags` _[ZabbixTag](#zabbixtag) array_ | Tags is the tags field of Zabbix exports. |  | Optional: \{\} <br /> |
| `discover` _[ZabbixDiscoverMode](#zabbixdiscovermode)_ | Discover is the discover field of Zabbix exports. |  | Enum: [DISCOVER NO_DISCOVER] <br />Optional: \{\} <br /> |
| `trigger_prototypes` _[ZabbixTriggerPrototype](#zabbixtriggerprototype) array_ | TriggerPrototypes is the trigger_prototypes field of Zabbix exports. |  | Optional: \{\} <br /> |


#### ZabbixItemType

_Underlying type:_ _string_

ZabbixItemType is a value of Zabbix exports.

_Validation:_
- Enum: [ZABBIX_PASSIVE TRAP SIMPLE INTERNAL ZABBIX_ACTIVE EXTERNAL ODBC IPMI SSH TELNET CALCULATED JMX SNMP_TRAP DEPENDENT HTTP_AGENT SNMP_AGENT SCRIPT BROWSER]

_Appears in:_
- [ZabbixItem](#zabbixitem)
- [ZabbixItemBase](#zabbixitembase)
- [ZabbixItemPrototype](#zabbixitemprototype)

| Field | Description |
| --- | --- |
| `ZABBIX_PASSIVE` |  |
| `TRAP` |  |
| `SIMPLE` |  |
| `INTERNAL` |  |
| `ZABBIX_ACTIVE` |  |
| `EXTERNAL` |  |
| `ODBC` |  |
| `IPMI` |  |
| `SSH` |  |
| `TELNET` |  |
| `CALCULATED` |  |
| `JMX` |  |
| `SNMP_TRAP` |  |
| `DEPENDENT` |  |
| `HTTP_AGENT` |  |
| `SNMP_AGENT` |  |
| `SCRIPT` |  |
| `BROWSER` |  |


#### ZabbixItemValueType

_Underlying type:_ _string_

ZabbixItemValueType is a value of Zabbix exports.

_Validation:_
- Enum: [FLOAT CHAR LOG UNSIGNED TEXT BINARY]

_Appears in:_
- [ZabbixItem](#zabbixitem)
- [ZabbixItemBase](#zabbixitembase)
- [ZabbixItemPrototype](#zabbixitemprototype)

| Field | Description |
| --- | --- |
| `FLOAT` |  |
| `CHAR` |  |
| `LOG` |  |
| `UNSIGNED` |  |
| `TEXT` |  |
| `BINARY` |  |


#### ZabbixLDAPAuthentication



ZabbixLDAPAuthentication configures LDAP authentication.



_Appears in:_
- [ZabbixAuthentication](#zabbixauthentication)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `userDirectory` _string_ | UserDirectory is the name of the default LDAP user directory in Zabbix. It is one of<br />userDirectories or a user directory created outside the operator, which must then exist in<br />the instance. |  | MaxLength: 128 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `userDirectories` _[ZabbixLDAPUserDirectory](#zabbixldapuserdirectory) array_ | UserDirectories are the LDAP user directories managed by the operator. They are created<br />before the authentication settings are applied and deleted when they are removed from the<br />list. User directories that were never listed are not touched. |  | MaxItems: 64 <br />Optional: \{\} <br /> |
| `caseSensitive` _boolean_ | CaseSensitive enables case-sensitive login. | true | Optional: \{\} <br /> |
| `provisioning` _boolean_ | Provisioning enables just-in-time provisioning for the configured LDAP user directories. |  | Optional: \{\} <br /> |
| `provisionInterval` _string_ | ProvisionInterval is the interval between provisioning requests for logged-in users,<br />e.g. 1h. The minimum is 1h. | 1h | MinLength: 1 <br />Optional: \{\} <br /> |


#### ZabbixLDAPProvisioning



ZabbixLDAPProvisioning configures how users of an LDAP user directory are provisioned.



_Appears in:_
- [ZabbixLDAPUserDirectory](#zabbixldapuserdirectory)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `groups` _[ZabbixProvisionGroup](#zabbixprovisiongroup) array_ | Groups map identity provider groups to Zabbix user groups and a role. |  | MaxItems: 64 <br />MinItems: 1 <br />Required: \{\} <br /> |
| `media` _[ZabbixProvisionMedia](#zabbixprovisionmedia) array_ | Media map identity provider attributes to media of provisioned users. |  | MaxItems: 64 <br />Optional: \{\} <br /> |
| `groupBaseDN` _string_ | GroupBaseDN is the base path to search groups in, e.g. ou=Groups,dc=example,dc=org. |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `groupName` _string_ | GroupName is the LDAP group attribute with the group name, e.g. cn. |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `groupMember` _string_ | GroupMember is the LDAP group attribute with the group members, e.g. member. |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `groupFilter` _string_ | GroupFilter is the filter to find the groups of a user, e.g. (%\{groupattr\}=%\{user\}). |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `groupMembership` _string_ | GroupMembership is the LDAP user attribute with the groups of the user, e.g. memberOf.<br />When set, it is used instead of GroupBaseDN, GroupMember and GroupFilter. |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `userRefAttribute` _string_ | UserRefAttribute is the LDAP user attribute referenced by GroupFilter. |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `userName` _string_ | UserName is the LDAP user attribute with the first name of the user. |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `userLastName` _string_ | UserLastName is the LDAP user attribute with the last name of the user. |  | MaxLength: 255 <br />Optional: \{\} <br /> |


#### ZabbixLDAPUserDirectory



ZabbixLDAPUserDirectory is an LDAP user directory.
https://www.zabbix.com/documentation/current/en/manual/api/reference/userdirectory/object



_Appears in:_
- [ZabbixLDAPAuthentication](#zabbixldapauthentication)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the unique name of the user directory in Zabbix. |  | MaxLength: 128 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `description` _string_ | Description of the user directory. |  | Optional: \{\} <br /> |
| `host` _string_ | Host is the LDAP server, e.g. ldap.example.com or ldaps://ldap.example.com. |  | MaxLength: 255 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `port` _integer_ | Port is the port of the LDAP server. | 389 | Maximum: 65535 <br />Minimum: 1 <br />Optional: \{\} <br /> |
| `baseDN` _string_ | BaseDN is the base path to search accounts in, e.g. ou=Users,dc=example,dc=org. |  | MaxLength: 255 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `searchAttribute` _string_ | SearchAttribute is the LDAP account attribute matched against the user name, e.g. uid. |  | MaxLength: 128 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `bindDN` _string_ | BindDN is the LDAP account used to bind and search. Anonymous binding is used when empty. |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `bindPasswordSecretKeyRef` _[SecretKeySelector](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#secretkeyselector-v1-core)_ | BindPasswordSecretKeyRef selects the password of BindDN in a Secret in the namespace of the<br />ZabbixInstance. Zabbix does not return it, so it is only written when the value changes. |  | Optional: \{\} <br /> |
| `searchFilter` _string_ | SearchFilter is a custom search filter, e.g. (%\{attr\}=%\{user\}). |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `startTLS` _boolean_ | StartTLS enables StartTLS. Not supported with ldaps:// hosts. |  | Optional: \{\} <br /> |
| `provisioning` _[ZabbixLDAPProvisioning](#zabbixldapprovisioning)_ | Provisioning enables provisioning of users from this user directory. Users are provisioned<br />on login when spec.authentication.ldap.provisioning is enabled. Until the referenced roles,<br />user groups and media types are ready, the user directory is kept without provisioning. |  | Optional: \{\} <br /> |


#### ZabbixLLDEnabledLifetimeType

_Underlying type:_ _string_

ZabbixLLDEnabledLifetimeType is a value of Zabbix exports.

_Validation:_
- Enum: [DISABLE_AFTER DISABLE_NEVER DISABLE_IMMEDIATELY]

_Appears in:_
- [ZabbixDiscoveryRule](#zabbixdiscoveryrule)

| Field | Description |
| --- | --- |
| `DISABLE_AFTER` |  |
| `DISABLE_NEVER` |  |
| `DISABLE_IMMEDIATELY` |  |


#### ZabbixLLDFilter



ZabbixLLDFilter filters the entities discovered by a discovery rule or matched by an override.



_Appears in:_
- [ZabbixDiscoveryRule](#zabbixdiscoveryrule)
- [ZabbixLLDOverride](#zabbixlldoverride)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `evaltype` _[ZabbixLLDFilterEvalType](#zabbixlldfilterevaltype)_ | EvalType is the evaltype field of Zabbix exports. |  | Enum: [AND_OR AND OR FORMULA] <br />Optional: \{\} <br /> |
| `formula` _string_ | Formula is the formula field of Zabbix exports. |  | Optional: \{\} <br /> |
| `conditions` _[ZabbixLLDFilterCondition](#zabbixlldfiltercondition) array_ | Conditions is the conditions field of Zabbix exports. |  | Optional: \{\} <br /> |


#### ZabbixLLDFilterCondition



ZabbixLLDFilterCondition is a condition of a discovery rule filter.



_Appears in:_
- [ZabbixLLDFilter](#zabbixlldfilter)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `macro` _string_ | Macro is the macro field of Zabbix exports. |  | Required: \{\} <br /> |
| `value` _string_ | Value is the value field of Zabbix exports. |  | Optional: \{\} <br /> |
| `operator` _[ZabbixLLDFilterOperator](#zabbixlldfilteroperator)_ | Operator is the operator field of Zabbix exports. |  | Enum: [MATCHES_REGEX NOT_MATCHES_REGEX EXISTS NOT_EXISTS] <br />Optional: \{\} <br /> |
| `formulaid` _string_ | FormulaID is the formulaid field of Zabbix exports. |  | Optional: \{\} <br /> |


#### ZabbixLLDFilterEvalType

_Underlying type:_ _string_

ZabbixLLDFilterEvalType is a value of Zabbix exports.

_Validation:_
- Enum: [AND_OR AND OR FORMULA]

_Appears in:_
- [ZabbixLLDFilter](#zabbixlldfilter)

| Field | Description |
| --- | --- |
| `AND_OR` |  |
| `AND` |  |
| `OR` |  |
| `FORMULA` |  |


#### ZabbixLLDFilterOperator

_Underlying type:_ _string_

ZabbixLLDFilterOperator is a value of Zabbix exports.

_Validation:_
- Enum: [MATCHES_REGEX NOT_MATCHES_REGEX EXISTS NOT_EXISTS]

_Appears in:_
- [ZabbixLLDFilterCondition](#zabbixlldfiltercondition)

| Field | Description |
| --- | --- |
| `MATCHES_REGEX` |  |
| `NOT_MATCHES_REGEX` |  |
| `EXISTS` |  |
| `NOT_EXISTS` |  |


#### ZabbixLLDLifetimeType

_Underlying type:_ _string_

ZabbixLLDLifetimeType is a value of Zabbix exports.

_Validation:_
- Enum: [DELETE_AFTER DELETE_NEVER DELETE_IMMEDIATELY]

_Appears in:_
- [ZabbixDiscoveryRule](#zabbixdiscoveryrule)

| Field | Description |
| --- | --- |
| `DELETE_AFTER` |  |
| `DELETE_NEVER` |  |
| `DELETE_IMMEDIATELY` |  |


#### ZabbixLLDMacroPath



ZabbixLLDMacroPath maps a low-level discovery macro to a JSONPath.



_Appears in:_
- [ZabbixDiscoveryRule](#zabbixdiscoveryrule)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `lld_macro` _string_ | LLDMacro is the lld_macro field of Zabbix exports. |  | Required: \{\} <br /> |
| `path` _string_ | Path is the path field of Zabbix exports. |  | Required: \{\} <br /> |


#### ZabbixLLDOverride



ZabbixLLDOverride changes discovered objects that match a filter.



_Appears in:_
- [ZabbixDiscoveryRule](#zabbixdiscoveryrule)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name field of Zabbix exports. |  | Required: \{\} <br /> |
| `step` _string_ | Step is the step field of Zabbix exports. |  | Required: \{\} <br /> |
| `stop` _[ZabbixLLDOverrideStop](#zabbixlldoverridestop)_ | Stop is the stop field of Zabbix exports. |  | Enum: [NO_STOP STOP] <br />Optional: \{\} <br /> |
| `filter` _[ZabbixLLDFilter](#zabbixlldfilter)_ | Filter is the filter field of Zabbix exports. |  | Optional: \{\} <br /> |
| `operations` _[ZabbixLLDOverrideOperation](#zabbixlldoverrideoperation) array_ | Operations is the operations field of Zabbix exports. |  | Optional: \{\} <br /> |


#### ZabbixLLDOverrideObject

_Underlying type:_ _string_

ZabbixLLDOverrideObject is a value of Zabbix exports.

_Validation:_
- Enum: [ITEM_PROTOTYPE TRIGGER_PROTOTYPE GRAPH_PROTOTYPE HOST_PROTOTYPE LLD_RULE_PROTOTYPE]

_Appears in:_
- [ZabbixLLDOverrideOperation](#zabbixlldoverrideoperation)

| Field | Description |
| --- | --- |
| `ITEM_PROTOTYPE` |  |
| `TRIGGER_PROTOTYPE` |  |
| `GRAPH_PROTOTYPE` |  |
| `HOST_PROTOTYPE` |  |
| `LLD_RULE_PROTOTYPE` |  |


#### ZabbixLLDOverrideOperation



ZabbixLLDOverrideOperation is an operation of a discovery rule override.



_Appears in:_
- [ZabbixLLDOverride](#zabbixlldoverride)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `operationobject` _[ZabbixLLDOverrideObject](#zabbixlldoverrideobject)_ | OperationObject is the operationobject field of Zabbix exports. |  | Enum: [ITEM_PROTOTYPE TRIGGER_PROTOTYPE GRAPH_PROTOTYPE HOST_PROTOTYPE LLD_RULE_PROTOTYPE] <br />Optional: \{\} <br /> |
| `operator` _[ZabbixLLDOverrideOperator](#zabbixlldoverrideoperator)_ | Operator is the operator field of Zabbix exports. |  | Enum: [EQUAL NOT_EQUAL LIKE NOT_LIKE REGEXP NOT_REGEXP] <br />Optional: \{\} <br /> |
| `value` _string_ | Value is the value field of Zabbix exports. |  | Optional: \{\} <br /> |
| `discover` _[ZabbixDiscoverMode](#zabbixdiscovermode)_ | Discover is the discover field of Zabbix exports. |  | Enum: [DISCOVER NO_DISCOVER] <br />Optional: \{\} <br /> |
| `delay` _string_ | Delay is the delay field of Zabbix exports. |  | Optional: \{\} <br /> |
| `history` _string_ | History is the history field of Zabbix exports. |  | Optional: \{\} <br /> |
| `trends` _string_ | Trends is the trends field of Zabbix exports. |  | Optional: \{\} <br /> |
| `severity` _[ZabbixTriggerSeverity](#zabbixtriggerseverity)_ | Severity is the severity field of Zabbix exports. |  | Enum: [NOT_CLASSIFIED INFO WARNING AVERAGE HIGH DISASTER] <br />Optional: \{\} <br /> |
| `tags` _[ZabbixTag](#zabbixtag) array_ | Tags is the tags field of Zabbix exports. |  | Optional: \{\} <br /> |
| `templateRefs` _[ZabbixTemplateReference](#zabbixtemplatereference) array_ | TemplateRefs are the ZabbixTemplate resources linked to the discovered hosts. |  | MaxItems: 100 <br />Optional: \{\} <br /> |
| `inventory_mode` _[ZabbixInventoryMode](#zabbixinventorymode)_ | InventoryMode is the inventory_mode field of Zabbix exports. |  | Enum: [DISABLED MANUAL AUTOMATIC] <br />Optional: \{\} <br /> |


#### ZabbixLLDOverrideOperator

_Underlying type:_ _string_

ZabbixLLDOverrideOperator is a value of Zabbix exports.

_Validation:_
- Enum: [EQUAL NOT_EQUAL LIKE NOT_LIKE REGEXP NOT_REGEXP]

_Appears in:_
- [ZabbixLLDOverrideOperation](#zabbixlldoverrideoperation)

| Field | Description |
| --- | --- |
| `EQUAL` |  |
| `NOT_EQUAL` |  |
| `LIKE` |  |
| `NOT_LIKE` |  |
| `REGEXP` |  |
| `NOT_REGEXP` |  |


#### ZabbixLLDOverrideStop

_Underlying type:_ _string_

ZabbixLLDOverrideStop is a value of Zabbix exports.

_Validation:_
- Enum: [NO_STOP STOP]

_Appears in:_
- [ZabbixLLDOverride](#zabbixlldoverride)

| Field | Description |
| --- | --- |
| `NO_STOP` |  |
| `STOP` |  |


#### ZabbixLLDPreprocessingStep



ZabbixLLDPreprocessingStep is a preprocessing step of a discovery rule.



_Appears in:_
- [ZabbixDiscoveryRule](#zabbixdiscoveryrule)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[ZabbixLLDPreprocessingType](#zabbixlldpreprocessingtype)_ | Type is the type field of Zabbix exports. |  | Enum: [REGEX XMLPATH JSONPATH MATCHES_REGEX NOT_MATCHES_REGEX CHECK_JSON_ERROR CHECK_XML_ERROR DISCARD_UNCHANGED_HEARTBEAT JAVASCRIPT PROMETHEUS_TO_JSON CSV_TO_JSON STR_REPLACE XML_TO_JSON SNMP_WALK_VALUE SNMP_WALK_TO_JSON SNMP_GET_VALUE] <br />Required: \{\} <br /> |
| `parameters` _string array_ | Parameters is the parameters field of Zabbix exports. |  | Optional: \{\} <br /> |
| `error_handler` _[ZabbixPreprocessingErrorHandler](#zabbixpreprocessingerrorhandler)_ | ErrorHandler is the error_handler field of Zabbix exports. |  | Enum: [ORIGINAL_ERROR DISCARD_VALUE CUSTOM_VALUE CUSTOM_ERROR] <br />Optional: \{\} <br /> |
| `error_handler_params` _string_ | ErrorHandlerParams is the error_handler_params field of Zabbix exports. |  | Optional: \{\} <br /> |


#### ZabbixLLDPreprocessingType

_Underlying type:_ _string_

ZabbixLLDPreprocessingType is a value of Zabbix exports.

_Validation:_
- Enum: [REGEX XMLPATH JSONPATH MATCHES_REGEX NOT_MATCHES_REGEX CHECK_JSON_ERROR CHECK_XML_ERROR DISCARD_UNCHANGED_HEARTBEAT JAVASCRIPT PROMETHEUS_TO_JSON CSV_TO_JSON STR_REPLACE XML_TO_JSON SNMP_WALK_VALUE SNMP_WALK_TO_JSON SNMP_GET_VALUE]

_Appears in:_
- [ZabbixLLDPreprocessingStep](#zabbixlldpreprocessingstep)

| Field | Description |
| --- | --- |
| `REGEX` |  |
| `XMLPATH` |  |
| `JSONPATH` |  |
| `MATCHES_REGEX` |  |
| `NOT_MATCHES_REGEX` |  |
| `CHECK_JSON_ERROR` |  |
| `CHECK_XML_ERROR` |  |
| `DISCARD_UNCHANGED_HEARTBEAT` |  |
| `JAVASCRIPT` |  |
| `PROMETHEUS_TO_JSON` |  |
| `CSV_TO_JSON` |  |
| `STR_REPLACE` |  |
| `XML_TO_JSON` |  |
| `SNMP_WALK_VALUE` |  |
| `SNMP_WALK_TO_JSON` |  |
| `SNMP_GET_VALUE` |  |


#### ZabbixLoginForm

_Underlying type:_ _string_

ZabbixLoginForm is the default login form of the frontend.

_Validation:_
- Enum: [Zabbix HTTP]

_Appears in:_
- [ZabbixFrontendHTTPAuthentication](#zabbixfrontendhttpauthentication)

| Field | Description |
| --- | --- |
| `Zabbix` |  |
| `HTTP` |  |


#### ZabbixMFAAuthentication



ZabbixMFAAuthentication configures multi-factor authentication.



_Appears in:_
- [ZabbixAuthentication](#zabbixauthentication)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `defaultMethod` _string_ | DefaultMethod is the name of the default MFA method in Zabbix for user groups with MFA<br />enabled. MFA methods are not managed by the operator and must exist in every instance. |  | MaxLength: 128 <br />MinLength: 1 <br />Required: \{\} <br /> |


#### ZabbixMacro



ZabbixMacro is a user macro definition, shared by global macros and the macros of hosts, host
prototypes and templates. Its fields match the macros of Zabbix exports, except valueFrom.
https://www.zabbix.com/documentation/7.4/en/manual/api/reference/usermacro/object



_Appears in:_
- [ZabbixGlobalMacroSpec](#zabbixglobalmacrospec)
- [ZabbixHostMacro](#zabbixhostmacro)
- [ZabbixHostPrototype](#zabbixhostprototype)
- [ZabbixHostSpec](#zabbixhostspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `macro` _string_ | Macro is the macro name with an optional context, e.g. \{$SNMP_COMMUNITY\},<br />\{$LOW_SPACE_LIMIT:"/tmp"\} or \{$LOW_SPACE_LIMIT:regex:"^/var"\}. Equivalent forms, such as quoted<br />and unquoted contexts, identify the same macro. |  | MaxLength: 255 <br />MinLength: 4 <br />Pattern: `^\\{\$[A-Z0-9_.]+(:.*)?\\}$` <br />Required: \{\} <br /> |
| `type` _[ZabbixMacroType](#zabbixmacrotype)_ | Type is the type of the macro. Secret macros must read their value from a Secret. | TEXT | Enum: [TEXT SECRET_TEXT VAULT] <br />Optional: \{\} <br /> |
| `value` _string_ | Value is the macro value. For vault macros, it is the path to the vault secret, e.g.<br />secret/zabbix/database:password. Mutually exclusive with valueFrom. |  | MaxLength: 2048 <br />Optional: \{\} <br /> |
| `valueFrom` _[ZabbixSecretValueSource](#zabbixsecretvaluesource)_ | ValueFrom reads the macro value from a Secret in the operator namespace. The value must not<br />exceed 2048 characters. Mutually exclusive with value. |  | Optional: \{\} <br /> |
| `description` _string_ | Description is the description of the macro. |  | Optional: \{\} <br /> |


#### ZabbixMacroConfig



ZabbixMacroConfig defines how a template macro is displayed in the Host Wizard. Its fields match
Zabbix exports.
https://www.zabbix.com/documentation/7.4/en/manual/api/reference/usermacro/object#macro-configuration



_Appears in:_
- [ZabbixHostMacro](#zabbixhostmacro)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[ZabbixMacroConfigType](#zabbixmacroconfigtype)_ | Type is the type of the macro input field. | NOCONF | Enum: [NOCONF TEXT LIST CHECKBOX] <br />Optional: \{\} <br /> |
| `priority` _string_ | Priority is the position of the input field in the macro list. When omitted, Zabbix adds the<br />field at the end of the list. |  | Pattern: `^[0-9]\{1,9\}$` <br />Optional: \{\} <br /> |
| `section_name` _string_ | SectionName is the label of the collapsible section grouping the field. When omitted, the<br />field is ungrouped. |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `label` _string_ | Label is the label of the input field. Required unless type is NOCONF. |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `description` _string_ | Description is the help text displayed alongside the input field. Supports Markdown. |  | MaxLength: 65535 <br />Optional: \{\} <br /> |
| `required` _[ZabbixExportBoolean](#zabbixexportboolean)_ | Required marks the field as mandatory. TEXT and LIST fields only. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `regex` _string_ | Regex is the regular expression that validates the input of a TEXT field. |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `options` _[ZabbixMacroConfigOption](#zabbixmacroconfigoption) array_ | Options are the \{value, text\} items of a LIST field or the single \{checked, unchecked\} item<br />of a CHECKBOX field. |  | MaxItems: 100 <br />MinItems: 1 <br />Optional: \{\} <br /> |


#### ZabbixMacroConfigOption



ZabbixMacroConfigOption is an item of a LIST field or the values of a CHECKBOX field.



_Appears in:_
- [ZabbixMacroConfig](#zabbixmacroconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `value` _string_ | Value is the macro value when the LIST item is selected. |  | MaxLength: 2048 <br />Optional: \{\} <br /> |
| `text` _string_ | Text is the displayed text of the LIST item. |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `checked` _string_ | Checked is the macro value when the CHECKBOX is checked. |  | MaxLength: 2048 <br />Optional: \{\} <br /> |
| `unchecked` _string_ | Unchecked is the macro value when the CHECKBOX is unchecked. |  | MaxLength: 2048 <br />Optional: \{\} <br /> |


#### ZabbixMacroConfigType

_Underlying type:_ _string_

ZabbixMacroConfigType is the type of the Host Wizard input field of a macro, named as in Zabbix
exports.

_Validation:_
- Enum: [NOCONF TEXT LIST CHECKBOX]

_Appears in:_
- [ZabbixMacroConfig](#zabbixmacroconfig)

| Field | Description |
| --- | --- |
| `NOCONF` | ZabbixMacroConfigNone means that the macro is not used in the Host Wizard.<br /> |
| `TEXT` | ZabbixMacroConfigTextbox is a text box.<br /> |
| `LIST` | ZabbixMacroConfigList is a list of options.<br /> |
| `CHECKBOX` | ZabbixMacroConfigCheckbox is a checkbox.<br /> |


#### ZabbixMacroType

_Underlying type:_ _string_

ZabbixMacroType is the type of a Zabbix user macro, named as in Zabbix exports.

_Validation:_
- Enum: [TEXT SECRET_TEXT VAULT]

_Appears in:_
- [ZabbixGlobalMacroSpec](#zabbixglobalmacrospec)
- [ZabbixHostMacro](#zabbixhostmacro)
- [ZabbixMacro](#zabbixmacro)

| Field | Description |
| --- | --- |
| `TEXT` | ZabbixMacroText is a macro whose value is displayed as text.<br /> |
| `SECRET_TEXT` | ZabbixMacroSecret is a macro whose value is masked and never returned by the Zabbix API.<br /> |
| `VAULT` | ZabbixMacroVault is a macro whose value is the path to a secret in a vault.<br /> |


#### ZabbixMediaType



ZabbixMediaType is the Schema for the zabbixmediatypes API.
https://www.zabbix.com/documentation/7.4/en/manual/api/reference/mediatype/object



_Appears in:_
- [ZabbixMediaTypeList](#zabbixmediatypelist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `zabbix.swisscom.com/v1` | | |
| `kind` _string_ | `ZabbixMediaType` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[ZabbixMediaTypeSpec](#zabbixmediatypespec)_ |  |  |  |


#### ZabbixMediaTypeList



ZabbixMediaTypeList contains a list of ZabbixMediaType.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `zabbix.swisscom.com/v1` | | |
| `kind` _string_ | `ZabbixMediaTypeList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[ZabbixMediaType](#zabbixmediatype) array_ |  |  |  |


#### ZabbixMediaTypeParameter



ZabbixMediaTypeParameter is a script parameter, identified by sortorder, or a webhook
parameter, identified by name.



_Appears in:_
- [ZabbixMediaTypeSpec](#zabbixmediatypespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name of a webhook parameter. |  | MaxLength: 255 <br />MinLength: 1 <br />Optional: \{\} <br /> |
| `sortorder` _string_ | SortOrder is the position of a script parameter, starting with 0. |  | Pattern: `^[0-9]+$` <br />Optional: \{\} <br /> |
| `value` _string_ | Value is the parameter value. Supports macros. |  | MaxLength: 2048 <br />Optional: \{\} <br /> |


#### ZabbixMediaTypeProvider

_Underlying type:_ _string_

ZabbixMediaTypeProvider is the email provider of a media type in Zabbix exports.

_Validation:_
- Enum: [GENERIC_SMTP GMAIL GMAIL_RELAY OFFICE365 OFFICE365_RELAY]

_Appears in:_
- [ZabbixMediaTypeSpec](#zabbixmediatypespec)



#### ZabbixMediaTypeReference



ZabbixMediaTypeReference refers to a ZabbixMediaType resource.



_Appears in:_
- [ZabbixActionMessage](#zabbixactionmessage)
- [ZabbixProvisionMedia](#zabbixprovisionmedia)
- [ZabbixUserMedia](#zabbixusermedia)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name of the ZabbixMediaType resource. The media type must be reconciled to<br />every ZabbixInstance the referencing object is synchronized to. |  | MinLength: 1 <br />Required: \{\} <br /> |


#### ZabbixMediaTypeSpec



ZabbixMediaTypeSpec defines the desired state of a Zabbix media type. Apart from the operator
fields (zabbixInstanceSelector, resyncPeriod, passwordFrom and clientSecretFrom), the fields
use the format of a media type in Zabbix exports (zabbix_export.media_types[]), so that
exported media types can be used with few changes. The secret password and client_secret
fields of exports are replaced by passwordFrom and clientSecretFrom.



_Appears in:_
- [ZabbixMediaType](#zabbixmediatype)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `resyncPeriod` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#duration-v1-meta)_ | ResyncPeriod controls how often a successfully reconciled object is<br />checked against Zabbix. Zero disables periodic reconciliation.<br />When omitted, the operator-wide default is used. |  |  |
| `fullDriftCheckPeriod` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#duration-v1-meta)_ | FullDriftCheckPeriod limits full exports of unchanged hosts and templates.<br />Omitted or zero checks on every reconciliation. |  |  |
| `zabbixInstanceSelector` _[LabelSelector](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#labelselector-v1-meta)_ | ZabbixInstanceSelector selects all ZabbixInstances that receive this object.<br />Instances are selected in all namespaces. |  | Required: \{\} <br /> |
| `name` _string_ | Name is the name of the media type. Zabbix requires it to be unique; the operator finds<br />existing media types by name. |  | MaxLength: 100 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `type` _[ZabbixMediaTypeType](#zabbixmediatypetype)_ | Type is the transport of the media type. |  | Enum: [EMAIL SCRIPT SMS WEBHOOK] <br />Required: \{\} <br /> |
| `provider` _[ZabbixMediaTypeProvider](#zabbixmediatypeprovider)_ | Provider is the email provider. EMAIL only. |  | Enum: [GENERIC_SMTP GMAIL GMAIL_RELAY OFFICE365 OFFICE365_RELAY] <br />Optional: \{\} <br /> |
| `smtp_server` _string_ | SMTPServer is the SMTP server. EMAIL only. |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `smtp_port` _string_ | SMTPPort is the SMTP server port. EMAIL only. |  | Pattern: `^[0-9]\{1,5\}$` <br />Optional: \{\} <br /> |
| `smtp_helo` _string_ | SMTPHelo is the SMTP HELO. EMAIL only. |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `smtp_email` _string_ | SMTPEmail is the email address from which notifications are sent. EMAIL only. |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `smtp_security` _[ZabbixSMTPSecurity](#zabbixsmtpsecurity)_ | SMTPSecurity is the SMTP connection security. EMAIL only. |  | Enum: [NONE STARTTLS SSL_OR_TLS] <br />Optional: \{\} <br /> |
| `smtp_verify_host` _[ZabbixExportBoolean](#zabbixexportboolean)_ | SMTPVerifyHost enables SSL host verification. EMAIL only. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `smtp_verify_peer` _[ZabbixExportBoolean](#zabbixexportboolean)_ | SMTPVerifyPeer enables SSL peer verification. EMAIL only. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `smtp_authentication` _[ZabbixSMTPAuthentication](#zabbixsmtpauthentication)_ | SMTPAuthentication is the SMTP authentication method. EMAIL only. |  | Enum: [NONE PASSWORD OAUTH] <br />Optional: \{\} <br /> |
| `username` _string_ | Username is the SMTP user name. EMAIL only. |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `passwordFrom` _[ZabbixSecretValueSource](#zabbixsecretvaluesource)_ | PasswordFrom reads the SMTP password from a Secret in the operator namespace. Replaces the<br />password field of Zabbix exports. Requires smtp_authentication PASSWORD. |  | Optional: \{\} <br /> |
| `message_format` _[ZabbixMessageFormat](#zabbixmessageformat)_ | MessageFormat is the message format. EMAIL only. |  | Enum: [TEXT HTML] <br />Optional: \{\} <br /> |
| `script_name` _string_ | ScriptName is the name of the alert script. SCRIPT only. |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `parameters` _[ZabbixMediaTypeParameter](#zabbixmediatypeparameter) array_ | Parameters are the script parameters (SCRIPT, by sortorder) or webhook parameters<br />(WEBHOOK, by name). |  | MaxItems: 256 <br />Optional: \{\} <br /> |
| `gsm_modem` _string_ | GSMModem is the serial device name of the GSM modem. SMS only. |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `redirection_url` _string_ | RedirectionURL is the OAuth redirection URL. EMAIL with OAUTH only. |  | MaxLength: 2048 <br />Optional: \{\} <br /> |
| `client_id` _string_ | ClientID is the OAuth client ID. EMAIL with OAUTH only. |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `clientSecretFrom` _[ZabbixSecretValueSource](#zabbixsecretvaluesource)_ | ClientSecretFrom reads the OAuth client secret from a Secret in the operator namespace.<br />Replaces the client_secret field of Zabbix exports. Requires smtp_authentication OAUTH.<br />OAuth access and refresh tokens are not part of exports and must be authorized in the<br />Zabbix frontend. |  | Optional: \{\} <br /> |
| `authorization_url` _string_ | AuthorizationURL is the OAuth authorization URL. EMAIL with OAUTH only. |  | MaxLength: 2048 <br />Optional: \{\} <br /> |
| `token_url` _string_ | TokenURL is the OAuth token URL. EMAIL with OAUTH only. |  | MaxLength: 2048 <br />Optional: \{\} <br /> |
| `max_sessions` _string_ | MaxSessions is the maximum number of alerts processed in parallel (0 - unlimited). |  | Pattern: `^[0-9]+$` <br />Optional: \{\} <br /> |
| `attempts` _string_ | Attempts is the maximum number of attempts to send an alert (1-100). |  | Pattern: `^[0-9]+$` <br />Optional: \{\} <br /> |
| `attempt_interval` _string_ | AttemptInterval is the interval between retry attempts, e.g. 10s (0-1h). |  | MaxLength: 32 <br />Optional: \{\} <br /> |
| `script` _string_ | Script is the JavaScript code of the webhook. WEBHOOK only. |  | Optional: \{\} <br /> |
| `timeout` _string_ | Timeout is the JavaScript execution timeout of the webhook, e.g. 30s (1-60s). WEBHOOK only. |  | MaxLength: 32 <br />Optional: \{\} <br /> |
| `process_tags` _[ZabbixExportBoolean](#zabbixexportboolean)_ | ProcessTags processes the returned JSON property values as event tags. WEBHOOK only. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `show_event_menu` _[ZabbixExportBoolean](#zabbixexportboolean)_ | ShowEventMenu includes an entry in the event menu. WEBHOOK only. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `event_menu_url` _string_ | EventMenuURL is the URL of the event menu entry. WEBHOOK only. |  | MaxLength: 2048 <br />Optional: \{\} <br /> |
| `event_menu_name` _string_ | EventMenuName is the name of the event menu entry. WEBHOOK only. |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `description` _string_ | Description is the description of the media type. |  | Optional: \{\} <br /> |
| `message_templates` _[ZabbixMessageTemplate](#zabbixmessagetemplate) array_ | MessageTemplates are the default messages of the media type. |  | MaxItems: 15 <br />Optional: \{\} <br /> |




#### ZabbixMediaTypeTargetStatus



ZabbixMediaTypeTargetStatus is the media type state in a single ZabbixInstance.



_Appears in:_
- [ZabbixMediaTypeStatus](#zabbixmediatypestatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ |  |  |  |
| `namespace` _string_ |  |  |  |
| `ready` _boolean_ |  |  |  |
| `message` _string_ |  |  |  |
| `observedGeneration` _integer_ |  |  |  |
| `instanceUID` _string_ |  |  |  |
| `reason` _string_ |  |  |  |
| `lastTransitionTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#time-v1-meta)_ |  |  |  |
| `lastDriftCheck` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#time-v1-meta)_ |  |  |  |
| `lastReconcileRequest` _string_ | LastReconcileRequest identifies the last successfully processed manual request. |  |  |
| `mediaTypeID` _string_ | MediaTypeID is the Zabbix ID of the media type. |  |  |
| `secretChecksum` _string_ | SecretChecksum is a keyed checksum of the password and client secret last written to<br />Zabbix. Zabbix does not return them, so the checksum is used to detect Secret changes. |  | Optional: \{\} <br /> |


#### ZabbixMediaTypeType

_Underlying type:_ _string_

ZabbixMediaTypeType is the type of a media type in Zabbix exports.

_Validation:_
- Enum: [EMAIL SCRIPT SMS WEBHOOK]

_Appears in:_
- [ZabbixMediaTypeSpec](#zabbixmediatypespec)

| Field | Description |
| --- | --- |
| `EMAIL` |  |
| `SCRIPT` |  |
| `SMS` |  |
| `WEBHOOK` |  |


#### ZabbixMessageFormat

_Underlying type:_ _string_

ZabbixMessageFormat is the message format of an email media type in Zabbix exports.

_Validation:_
- Enum: [TEXT HTML]

_Appears in:_
- [ZabbixMediaTypeSpec](#zabbixmediatypespec)



#### ZabbixMessageTemplate



ZabbixMessageTemplate is a default message of a media type.



_Appears in:_
- [ZabbixMediaTypeSpec](#zabbixmediatypespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `event_source` _[ZabbixEventSource](#zabbixeventsource)_ | EventSource is the event source of the message. |  | Enum: [TRIGGERS DISCOVERY AUTOREGISTRATION INTERNAL SERVICE] <br />Required: \{\} <br /> |
| `operation_mode` _[ZabbixOperationMode](#zabbixoperationmode)_ | OperationMode is the operation mode of the message. |  | Enum: [PROBLEM RECOVERY UPDATE] <br />Required: \{\} <br /> |
| `subject` _string_ | Subject is the message subject. |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `message` _string_ | Message is the message text. |  | MaxLength: 65535 <br />Optional: \{\} <br /> |


#### ZabbixMySQL







_Appears in:_
- [ZabbixInstanceSpec](#zabbixinstancespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ |  |  |  |
| `image` _string_ |  | mysql:8.4 | MinLength: 1 <br /> |
| `storageSizeGi` _integer_ |  | 8 | Minimum: 1 <br /> |
| `storageClassName` _string_ |  |  |  |


#### ZabbixNameReference



ZabbixNameReference identifies an object by name.



_Appears in:_
- [ZabbixHostPrototype](#zabbixhostprototype)
- [ZabbixItem](#zabbixitem)
- [ZabbixItemBase](#zabbixitembase)
- [ZabbixItemPrototype](#zabbixitemprototype)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name field of Zabbix exports. |  | Required: \{\} <br /> |


#### ZabbixNameValue



ZabbixNameValue is a name and value pair, such as a query field or a script parameter.



_Appears in:_
- [ZabbixDiscoveryRule](#zabbixdiscoveryrule)
- [ZabbixHTTPTestStep](#zabbixhttpteststep)
- [ZabbixItem](#zabbixitem)
- [ZabbixItemBase](#zabbixitembase)
- [ZabbixItemCheck](#zabbixitemcheck)
- [ZabbixItemPrototype](#zabbixitemprototype)
- [ZabbixScriptSpec](#zabbixscriptspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name field of Zabbix exports. |  | Required: \{\} <br /> |
| `value` _string_ | Value is the value field of Zabbix exports. |  | Optional: \{\} <br /> |


#### ZabbixOperationMode

_Underlying type:_ _string_

ZabbixOperationMode is the operation mode of a message template in Zabbix exports.

_Validation:_
- Enum: [PROBLEM RECOVERY UPDATE]

_Appears in:_
- [ZabbixMessageTemplate](#zabbixmessagetemplate)



#### ZabbixPasswordPolicy



ZabbixPasswordPolicy defines the password requirements of internal users.



_Appears in:_
- [ZabbixAuthentication](#zabbixauthentication)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `minLength` _integer_ | MinLength is the minimum password length. | 8 | Maximum: 70 <br />Minimum: 1 <br />Optional: \{\} <br /> |
| `requireMixedCase` _boolean_ | RequireMixedCase requires uppercase and lowercase Latin letters. |  | Optional: \{\} <br /> |
| `requireDigits` _boolean_ | RequireDigits requires digits. |  | Optional: \{\} <br /> |
| `requireSpecialCharacters` _boolean_ | RequireSpecialCharacters requires special characters. |  | Optional: \{\} <br /> |
| `avoidEasyToGuess` _boolean_ | AvoidEasyToGuess rejects commonly used passwords and derivations of "Zabbix" or of the<br />user's name, surname or username. | true | Optional: \{\} <br /> |


#### ZabbixPermission

_Underlying type:_ _string_

ZabbixPermission is the access of a user group to a host group or template group.

_Validation:_
- Enum: [Deny Read ReadWrite]

_Appears in:_
- [ZabbixHostGroupRight](#zabbixhostgroupright)
- [ZabbixTemplateGroupRight](#zabbixtemplategroupright)

| Field | Description |
| --- | --- |
| `Deny` |  |
| `Read` |  |
| `ReadWrite` |  |


#### ZabbixPreprocessingErrorHandler

_Underlying type:_ _string_

ZabbixPreprocessingErrorHandler is a value of Zabbix exports.

_Validation:_
- Enum: [ORIGINAL_ERROR DISCARD_VALUE CUSTOM_VALUE CUSTOM_ERROR]

_Appears in:_
- [ZabbixLLDPreprocessingStep](#zabbixlldpreprocessingstep)
- [ZabbixPreprocessingStep](#zabbixpreprocessingstep)

| Field | Description |
| --- | --- |
| `ORIGINAL_ERROR` |  |
| `DISCARD_VALUE` |  |
| `CUSTOM_VALUE` |  |
| `CUSTOM_ERROR` |  |


#### ZabbixPreprocessingStep



ZabbixPreprocessingStep is a preprocessing step of an item or item prototype.



_Appears in:_
- [ZabbixItem](#zabbixitem)
- [ZabbixItemBase](#zabbixitembase)
- [ZabbixItemPrototype](#zabbixitemprototype)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[ZabbixPreprocessingType](#zabbixpreprocessingtype)_ | Type is the type field of Zabbix exports. |  | Enum: [MULTIPLIER RTRIM LTRIM TRIM REGEX BOOL_TO_DECIMAL OCTAL_TO_DECIMAL HEX_TO_DECIMAL SIMPLE_CHANGE CHANGE_PER_SECOND XMLPATH JSONPATH IN_RANGE MATCHES_REGEX NOT_MATCHES_REGEX CHECK_JSON_ERROR CHECK_XML_ERROR CHECK_REGEX_ERROR CHECK_NOT_SUPPORTED DISCARD_UNCHANGED DISCARD_UNCHANGED_HEARTBEAT JAVASCRIPT PROMETHEUS_PATTERN PROMETHEUS_TO_JSON CSV_TO_JSON STR_REPLACE XML_TO_JSON SNMP_WALK_VALUE SNMP_WALK_TO_JSON SNMP_GET_VALUE] <br />Required: \{\} <br /> |
| `parameters` _string array_ | Parameters is the parameters field of Zabbix exports. |  | Optional: \{\} <br /> |
| `error_handler` _[ZabbixPreprocessingErrorHandler](#zabbixpreprocessingerrorhandler)_ | ErrorHandler is the error_handler field of Zabbix exports. |  | Enum: [ORIGINAL_ERROR DISCARD_VALUE CUSTOM_VALUE CUSTOM_ERROR] <br />Optional: \{\} <br /> |
| `error_handler_params` _string_ | ErrorHandlerParams is the error_handler_params field of Zabbix exports. |  | Optional: \{\} <br /> |


#### ZabbixPreprocessingType

_Underlying type:_ _string_

ZabbixPreprocessingType is a value of Zabbix exports.

_Validation:_
- Enum: [MULTIPLIER RTRIM LTRIM TRIM REGEX BOOL_TO_DECIMAL OCTAL_TO_DECIMAL HEX_TO_DECIMAL SIMPLE_CHANGE CHANGE_PER_SECOND XMLPATH JSONPATH IN_RANGE MATCHES_REGEX NOT_MATCHES_REGEX CHECK_JSON_ERROR CHECK_XML_ERROR CHECK_REGEX_ERROR CHECK_NOT_SUPPORTED DISCARD_UNCHANGED DISCARD_UNCHANGED_HEARTBEAT JAVASCRIPT PROMETHEUS_PATTERN PROMETHEUS_TO_JSON CSV_TO_JSON STR_REPLACE XML_TO_JSON SNMP_WALK_VALUE SNMP_WALK_TO_JSON SNMP_GET_VALUE]

_Appears in:_
- [ZabbixPreprocessingStep](#zabbixpreprocessingstep)

| Field | Description |
| --- | --- |
| `MULTIPLIER` |  |
| `RTRIM` |  |
| `LTRIM` |  |
| `TRIM` |  |
| `REGEX` |  |
| `BOOL_TO_DECIMAL` |  |
| `OCTAL_TO_DECIMAL` |  |
| `HEX_TO_DECIMAL` |  |
| `SIMPLE_CHANGE` |  |
| `CHANGE_PER_SECOND` |  |
| `XMLPATH` |  |
| `JSONPATH` |  |
| `IN_RANGE` |  |
| `MATCHES_REGEX` |  |
| `NOT_MATCHES_REGEX` |  |
| `CHECK_JSON_ERROR` |  |
| `CHECK_XML_ERROR` |  |
| `CHECK_REGEX_ERROR` |  |
| `CHECK_NOT_SUPPORTED` |  |
| `DISCARD_UNCHANGED` |  |
| `DISCARD_UNCHANGED_HEARTBEAT` |  |
| `JAVASCRIPT` |  |
| `PROMETHEUS_PATTERN` |  |
| `PROMETHEUS_TO_JSON` |  |
| `CSV_TO_JSON` |  |
| `STR_REPLACE` |  |
| `XML_TO_JSON` |  |
| `SNMP_WALK_VALUE` |  |
| `SNMP_WALK_TO_JSON` |  |
| `SNMP_GET_VALUE` |  |


#### ZabbixProvisionGroup



ZabbixProvisionGroup maps identity provider groups to Zabbix user groups and a role.



_Appears in:_
- [ZabbixLDAPProvisioning](#zabbixldapprovisioning)
- [ZabbixProvisioningMapping](#zabbixprovisioningmapping)
- [ZabbixSAMLProvisioning](#zabbixsamlprovisioning)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the identity provider group name. Wildcards (*) are supported. |  | MaxLength: 255 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `roleRef` _[ZabbixRoleReference](#zabbixrolereference)_ | RoleRef refers to the ZabbixRole of the provisioned users. |  | Required: \{\} <br /> |
| `userGroupRefs` _[ZabbixUserGroupReference](#zabbixusergroupreference) array_ | UserGroupRefs refer to the ZabbixUserGroups of the provisioned users. |  | MaxItems: 64 <br />MinItems: 1 <br />Required: \{\} <br /> |


#### ZabbixProvisionMedia



ZabbixProvisionMedia maps an identity provider attribute to a media of provisioned users.



_Appears in:_
- [ZabbixLDAPProvisioning](#zabbixldapprovisioning)
- [ZabbixProvisioningMapping](#zabbixprovisioningmapping)
- [ZabbixSAMLProvisioning](#zabbixsamlprovisioning)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name of the media mapping. |  | MaxLength: 64 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `mediaTypeRef` _[ZabbixMediaTypeReference](#zabbixmediatypereference)_ | MediaTypeRef refers to the ZabbixMediaType of the media. |  | Required: \{\} <br /> |
| `attribute` _string_ | Attribute is the identity provider attribute with the send-to address, e.g. mail. |  | MaxLength: 255 <br />MinLength: 1 <br />Required: \{\} <br /> |


#### ZabbixProvisioningMapping



ZabbixProvisioningMapping maps groups and attributes of the identity provider to Zabbix user
groups, roles and media of provisioned users.



_Appears in:_
- [ZabbixLDAPProvisioning](#zabbixldapprovisioning)
- [ZabbixSAMLProvisioning](#zabbixsamlprovisioning)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `groups` _[ZabbixProvisionGroup](#zabbixprovisiongroup) array_ | Groups map identity provider groups to Zabbix user groups and a role. |  | MaxItems: 64 <br />MinItems: 1 <br />Required: \{\} <br /> |
| `media` _[ZabbixProvisionMedia](#zabbixprovisionmedia) array_ | Media map identity provider attributes to media of provisioned users. |  | MaxItems: 64 <br />Optional: \{\} <br /> |


#### ZabbixProxy



ZabbixProxy is the Schema for the zabbixproxies API.
https://www.zabbix.com/documentation/7.4/en/manual/api/reference/proxy/object



_Appears in:_
- [ZabbixProxyList](#zabbixproxylist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `zabbix.swisscom.com/v1` | | |
| `kind` _string_ | `ZabbixProxy` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[ZabbixProxySpec](#zabbixproxyspec)_ |  |  |  |


#### ZabbixProxyEncryption

_Underlying type:_ _string_

ZabbixProxyEncryption is a Zabbix proxy connection encryption type.

_Validation:_
- Enum: [NoEncryption PSK Certificate]

_Appears in:_
- [ZabbixHostSpec](#zabbixhostspec)
- [ZabbixProxySpec](#zabbixproxyspec)

| Field | Description |
| --- | --- |
| `NoEncryption` | ZabbixProxyNoEncryption is an unencrypted connection.<br /> |
| `PSK` | ZabbixProxyPSK is a connection encrypted with a pre-shared key.<br /> |
| `Certificate` | ZabbixProxyCertificate is a connection encrypted with a certificate.<br /> |


#### ZabbixProxyGroup



ZabbixProxyGroup is the Schema for the zabbixproxygroups API.
https://www.zabbix.com/documentation/current/en/manual/api/reference/proxygroup/object



_Appears in:_
- [ZabbixProxyGroupList](#zabbixproxygrouplist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `zabbix.swisscom.com/v1` | | |
| `kind` _string_ | `ZabbixProxyGroup` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[ZabbixProxyGroupSpec](#zabbixproxygroupspec)_ |  |  |  |


#### ZabbixProxyGroupList



ZabbixProxyGroupList contains a list of ZabbixProxyGroup.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `zabbix.swisscom.com/v1` | | |
| `kind` _string_ | `ZabbixProxyGroupList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[ZabbixProxyGroup](#zabbixproxygroup) array_ |  |  |  |


#### ZabbixProxyGroupReference



ZabbixProxyGroupReference refers to a ZabbixProxyGroup resource.



_Appears in:_
- [ZabbixHostSpec](#zabbixhostspec)
- [ZabbixProxySpec](#zabbixproxyspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name of the ZabbixProxyGroup resource. The proxy group must be reconciled to<br />every ZabbixInstance the proxy is synchronized to. |  | MinLength: 1 <br />Required: \{\} <br /> |


#### ZabbixProxyGroupSpec



ZabbixProxyGroupSpec defines the desired state of a Zabbix proxy group.
Zabbix proxy groups have no UUID; the operator tracks them by ID and falls back to the unique name.



_Appears in:_
- [ZabbixProxyGroup](#zabbixproxygroup)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `resyncPeriod` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#duration-v1-meta)_ | ResyncPeriod controls how often a successfully reconciled object is<br />checked against Zabbix. Zero disables periodic reconciliation.<br />When omitted, the operator-wide default is used. |  |  |
| `fullDriftCheckPeriod` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#duration-v1-meta)_ | FullDriftCheckPeriod limits full exports of unchanged hosts and templates.<br />Omitted or zero checks on every reconciliation. |  |  |
| `zabbixInstanceSelector` _[LabelSelector](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#labelselector-v1-meta)_ | ZabbixInstanceSelector selects all ZabbixInstances that receive this object.<br />Instances are selected in all namespaces. |  | Required: \{\} <br /> |
| `name` _string_ | Name is the proxy group name in Zabbix. Zabbix requires it to be unique. |  | MaxLength: 255 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `description` _string_ | Description is the description of the proxy group. |  | Optional: \{\} <br /> |
| `failoverDelay` _string_ | FailoverDelay is the period during which a proxy in the proxy group must communicate with<br />Zabbix server to be considered online. Accepts seconds with an optional s, m or h suffix<br />(10s-15m) or a user macro. | 1m | MaxLength: 255 <br />Pattern: `^([0-9]+[smh]?\|\\{\$.+\\})$` <br />Optional: \{\} <br /> |
| `minOnline` _string_ | MinOnline is the minimum number of online proxies required to keep the proxy group online.<br />Accepts a number (1-1000) or a user macro. | 1 | MaxLength: 255 <br />Pattern: `^([0-9]+\|\\{\$.+\\})$` <br />Optional: \{\} <br /> |


#### ZabbixProxyList



ZabbixProxyList contains a list of ZabbixProxy.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `zabbix.swisscom.com/v1` | | |
| `kind` _string_ | `ZabbixProxyList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[ZabbixProxy](#zabbixproxy) array_ |  |  |  |


#### ZabbixProxyOperatingMode

_Underlying type:_ _string_

ZabbixProxyOperatingMode is the operating mode of a Zabbix proxy.

_Validation:_
- Enum: [Active Passive]

_Appears in:_
- [ZabbixProxySpec](#zabbixproxyspec)

| Field | Description |
| --- | --- |
| `Active` | ZabbixProxyActive is a proxy that connects to Zabbix server.<br /> |
| `Passive` | ZabbixProxyPassive is a proxy that Zabbix server connects to.<br /> |


#### ZabbixProxyReference



ZabbixProxyReference refers to a ZabbixProxy resource.



_Appears in:_
- [ZabbixActionCondition](#zabbixactioncondition)
- [ZabbixHostSpec](#zabbixhostspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name of the ZabbixProxy resource. The proxy must be reconciled to every<br />ZabbixInstance the referencing object is synchronized to. |  | MinLength: 1 <br />Required: \{\} <br /> |


#### ZabbixProxySpec



ZabbixProxySpec defines the desired state of a Zabbix proxy.
Zabbix proxies have no UUID; the operator tracks them by ID and falls back to the unique name.



_Appears in:_
- [ZabbixProxy](#zabbixproxy)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `resyncPeriod` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#duration-v1-meta)_ | ResyncPeriod controls how often a successfully reconciled object is<br />checked against Zabbix. Zero disables periodic reconciliation.<br />When omitted, the operator-wide default is used. |  |  |
| `fullDriftCheckPeriod` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#duration-v1-meta)_ | FullDriftCheckPeriod limits full exports of unchanged hosts and templates.<br />Omitted or zero checks on every reconciliation. |  |  |
| `zabbixInstanceSelector` _[LabelSelector](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#labelselector-v1-meta)_ | ZabbixInstanceSelector selects all ZabbixInstances that receive this object.<br />Instances are selected in all namespaces. |  | Required: \{\} <br /> |
| `name` _string_ | Name is the proxy name in Zabbix. Zabbix requires it to be unique. |  | MaxLength: 128 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `proxyGroupRef` _[ZabbixProxyGroupReference](#zabbixproxygroupreference)_ | ProxyGroupRef refers to the ZabbixProxyGroup the proxy belongs to. The operator sets the<br />Zabbix ID of the proxy group in each instance. Without it, the proxy belongs to no proxy group. |  | Optional: \{\} <br /> |
| `localAddress` _string_ | LocalAddress is the address for active agents. Required when proxyGroupRef is set and<br />forbidden otherwise. IP address or DNS name. |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `localPort` _string_ | LocalPort is the local proxy port number to connect to for active agents.<br />Used only when proxyGroupRef is set. Accepts a port number or a user macro. | 10051 | MaxLength: 64 <br />Pattern: `^([0-9]\{1,5\}\|\\{\$.+\\})$` <br />Optional: \{\} <br /> |
| `operatingMode` _[ZabbixProxyOperatingMode](#zabbixproxyoperatingmode)_ | OperatingMode is the type of the proxy. |  | Enum: [Active Passive] <br />Required: \{\} <br /> |
| `description` _string_ | Description is the description of the proxy. |  | Optional: \{\} <br /> |
| `allowedAddresses` _string_ | AllowedAddresses is a comma-delimited list of IP addresses or DNS names of active Zabbix proxy.<br />Active proxies only. |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `address` _string_ | Address is the IP address or DNS name to connect to. Required for passive proxies and forbidden<br />for active ones. Accepts user macros. |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `port` _string_ | Port is the port number to connect to. Passive proxies only. Accepts a port number or a user macro. | 10051 | MaxLength: 64 <br />Pattern: `^([0-9]\{1,5\}\|\\{\$.+\\})$` <br />Optional: \{\} <br /> |
| `tlsConnect` _[ZabbixProxyEncryption](#zabbixproxyencryption)_ | TLSConnect is the encryption of connections to the proxy. Passive proxies only. | NoEncryption | Enum: [NoEncryption PSK Certificate] <br />Optional: \{\} <br /> |
| `tlsAccept` _[ZabbixProxyEncryption](#zabbixproxyencryption) array_ | TLSAccept is the set of encryption types accepted from the proxy. Active proxies only. | [NoEncryption] | Enum: [NoEncryption PSK Certificate] <br />MaxItems: 3 <br />MinItems: 1 <br />Optional: \{\} <br /> |
| `tlsIssuer` _string_ | TLSIssuer is the certificate issuer. Used only with certificate encryption. |  | MaxLength: 1024 <br />Optional: \{\} <br /> |
| `tlsSubject` _string_ | TLSSubject is the certificate subject. Used only with certificate encryption. |  | MaxLength: 1024 <br />Optional: \{\} <br /> |
| `tlsPSKIdentity` _[ZabbixSecretValueSource](#zabbixsecretvaluesource)_ | TLSPSKIdentity is the PSK identity, read from a Secret in the operator namespace.<br />Required when PSK encryption is used. The value must not exceed 128 characters. |  | Optional: \{\} <br /> |
| `tlsPSK` _[ZabbixSecretValueSource](#zabbixsecretvaluesource)_ | TLSPSK is the pre-shared key, read from a Secret in the operator namespace. Required when PSK<br />encryption is used. The value must be at least 32 hexadecimal digits. |  | Optional: \{\} <br /> |
| `customTimeouts` _[ZabbixProxyTimeouts](#zabbixproxytimeouts)_ | CustomTimeouts overrides the global item timeouts for the proxy. When omitted, the global<br />timeouts are used. |  | Optional: \{\} <br /> |




#### ZabbixProxyTargetStatus



ZabbixProxyTargetStatus is the proxy state in a single ZabbixInstance.



_Appears in:_
- [ZabbixProxyStatus](#zabbixproxystatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ |  |  |  |
| `namespace` _string_ |  |  |  |
| `ready` _boolean_ |  |  |  |
| `message` _string_ |  |  |  |
| `observedGeneration` _integer_ |  |  |  |
| `instanceUID` _string_ |  |  |  |
| `reason` _string_ |  |  |  |
| `lastTransitionTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#time-v1-meta)_ |  |  |  |
| `lastDriftCheck` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#time-v1-meta)_ |  |  |  |
| `lastReconcileRequest` _string_ | LastReconcileRequest identifies the last successfully processed manual request. |  |  |
| `proxyID` _string_ | ProxyID is the Zabbix ID of the proxy. |  |  |
| `proxyGroupID` _string_ | ProxyGroupID is the Zabbix ID of the proxy group of the proxy ("0" when it has none). |  |  |
| `state` _string_ | State is the proxy state as observed during the last reconciliation (0 - unknown, 1 - offline, 2 - online). |  |  |
| `version` _string_ | Version is the proxy version, e.g. 70400, as observed during the last reconciliation. |  |  |
| `compatibility` _string_ | Compatibility is the version compatibility with Zabbix server<br />(0 - undefined, 1 - current, 2 - outdated, 3 - unsupported). |  |  |
| `lastAccess` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#time-v1-meta)_ | LastAccess is the time the proxy last connected to Zabbix server, as observed during the last reconciliation. |  | Optional: \{\} <br /> |
| `tlsPSKChecksum` _string_ | TLSPSKChecksum is the SHA-256 checksum of the PSK identity and PSK last written to Zabbix.<br />Zabbix does not return PSKs, so the checksum is used to detect Secret changes. |  | Optional: \{\} <br /> |


#### ZabbixProxyTimeout

_Underlying type:_ _string_

ZabbixProxyTimeout is a timeout in seconds with an optional s or m suffix (1s-10m), or a user macro.

_Validation:_
- MaxLength: 255
- MinLength: 1
- Pattern: `^([0-9]+[sm]?|\{\$.+\})$`

_Appears in:_
- [ZabbixProxyTimeouts](#zabbixproxytimeouts)



#### ZabbixProxyTimeouts



ZabbixProxyTimeouts are the proxy-specific item timeouts. Setting them enables custom timeouts,
which override the global timeouts for the items monitored by the proxy.



_Appears in:_
- [ZabbixProxySpec](#zabbixproxyspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `zabbixAgent` _[ZabbixProxyTimeout](#zabbixproxytimeout)_ | ZabbixAgent is the timeout for Zabbix agent checks. |  | MaxLength: 255 <br />MinLength: 1 <br />Pattern: `^([0-9]+[sm]?\|\\{\$.+\\})$` <br />Required: \{\} <br /> |
| `simpleCheck` _[ZabbixProxyTimeout](#zabbixproxytimeout)_ | SimpleCheck is the timeout for simple checks. |  | MaxLength: 255 <br />MinLength: 1 <br />Pattern: `^([0-9]+[sm]?\|\\{\$.+\\})$` <br />Required: \{\} <br /> |
| `snmpAgent` _[ZabbixProxyTimeout](#zabbixproxytimeout)_ | SNMPAgent is the timeout for SNMP agent checks. |  | MaxLength: 255 <br />MinLength: 1 <br />Pattern: `^([0-9]+[sm]?\|\\{\$.+\\})$` <br />Required: \{\} <br /> |
| `externalCheck` _[ZabbixProxyTimeout](#zabbixproxytimeout)_ | ExternalCheck is the timeout for external checks. |  | MaxLength: 255 <br />MinLength: 1 <br />Pattern: `^([0-9]+[sm]?\|\\{\$.+\\})$` <br />Required: \{\} <br /> |
| `dbMonitor` _[ZabbixProxyTimeout](#zabbixproxytimeout)_ | DBMonitor is the timeout for database monitoring checks. |  | MaxLength: 255 <br />MinLength: 1 <br />Pattern: `^([0-9]+[sm]?\|\\{\$.+\\})$` <br />Required: \{\} <br /> |
| `httpAgent` _[ZabbixProxyTimeout](#zabbixproxytimeout)_ | HTTPAgent is the timeout for HTTP agent checks. |  | MaxLength: 255 <br />MinLength: 1 <br />Pattern: `^([0-9]+[sm]?\|\\{\$.+\\})$` <br />Required: \{\} <br /> |
| `sshAgent` _[ZabbixProxyTimeout](#zabbixproxytimeout)_ | SSHAgent is the timeout for SSH agent checks. |  | MaxLength: 255 <br />MinLength: 1 <br />Pattern: `^([0-9]+[sm]?\|\\{\$.+\\})$` <br />Required: \{\} <br /> |
| `telnetAgent` _[ZabbixProxyTimeout](#zabbixproxytimeout)_ | TelnetAgent is the timeout for Telnet agent checks. |  | MaxLength: 255 <br />MinLength: 1 <br />Pattern: `^([0-9]+[sm]?\|\\{\$.+\\})$` <br />Required: \{\} <br /> |
| `script` _[ZabbixProxyTimeout](#zabbixproxytimeout)_ | Script is the timeout for script checks. |  | MaxLength: 255 <br />MinLength: 1 <br />Pattern: `^([0-9]+[sm]?\|\\{\$.+\\})$` <br />Required: \{\} <br /> |
| `browser` _[ZabbixProxyTimeout](#zabbixproxytimeout)_ | Browser is the timeout for browser checks. |  | MaxLength: 255 <br />MinLength: 1 <br />Pattern: `^([0-9]+[sm]?\|\\{\$.+\\})$` <br />Required: \{\} <br /> |


#### ZabbixRole



ZabbixRole is the Schema for the zabbixroles API.
https://www.zabbix.com/documentation/7.4/en/manual/api/reference/role/object



_Appears in:_
- [ZabbixRoleList](#zabbixrolelist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `zabbix.swisscom.com/v1` | | |
| `kind` _string_ | `ZabbixRole` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[ZabbixRoleSpec](#zabbixrolespec)_ |  |  |  |


#### ZabbixRoleAPIMode

_Underlying type:_ _string_

ZabbixRoleAPIMode is the mode of the API method list of a role.

_Validation:_
- Enum: [DenyList AllowList]

_Appears in:_
- [ZabbixRoleSpec](#zabbixrolespec)

| Field | Description |
| --- | --- |
| `DenyList` |  |
| `AllowList` |  |


#### ZabbixRoleList



ZabbixRoleList contains a list of ZabbixRole.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `zabbix.swisscom.com/v1` | | |
| `kind` _string_ | `ZabbixRoleList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[ZabbixRole](#zabbixrole) array_ |  |  |  |


#### ZabbixRoleModule



ZabbixRoleModule enables or disables access to a frontend module.



_Appears in:_
- [ZabbixRoleSpec](#zabbixrolespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | ID is the ID of the module from its manifest, e.g. clock. The operator resolves the Zabbix<br />ID of the module in each instance. |  | MaxLength: 255 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `access` _[ZabbixAccess](#zabbixaccess)_ | Access enables or disables access. | Enabled | Enum: [Enabled Disabled] <br />Optional: \{\} <br /> |


#### ZabbixRoleReference

_Underlying type:_ _[struct{Name string "json:\"name\""}](#struct{name-string-"json:\"name\""})_

ZabbixRoleReference refers to a ZabbixRole resource.



_Appears in:_
- [ZabbixProvisionGroup](#zabbixprovisiongroup)
- [ZabbixUserSpec](#zabbixuserspec)



#### ZabbixRoleRule



ZabbixRoleRule enables or disables access to a UI element or an action.



_Appears in:_
- [ZabbixRoleSpec](#zabbixrolespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name of the UI element, e.g. monitoring.problems, or of the action, e.g.<br />edit_dashboards. |  | MaxLength: 255 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `access` _[ZabbixAccess](#zabbixaccess)_ | Access enables or disables access. | Enabled | Enum: [Enabled Disabled] <br />Optional: \{\} <br /> |


#### ZabbixRoleServiceAccess



ZabbixRoleServiceAccess selects the services a role has read or read-write access to.
Selecting individual services is not supported.



_Appears in:_
- [ZabbixRoleSpec](#zabbixrolespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `mode` _[ZabbixRoleServiceMode](#zabbixroleservicemode)_ | Mode grants access to all services or to the services matched by tag. |  | Enum: [All Tagged] <br />Required: \{\} <br /> |
| `tag` _[ZabbixTag](#zabbixtag)_ | Tag matches the services, including their child services, the role has access to. Without<br />it, no services are matched in Tagged mode. |  | Optional: \{\} <br /> |


#### ZabbixRoleServiceMode

_Underlying type:_ _string_

ZabbixRoleServiceMode selects the services a role has access to.

_Validation:_
- Enum: [All Tagged]

_Appears in:_
- [ZabbixRoleServiceAccess](#zabbixroleserviceaccess)

| Field | Description |
| --- | --- |
| `All` | ZabbixRoleServicesAll grants access to all services.<br /> |
| `Tagged` | ZabbixRoleServicesTagged grants access to the services matched by a tag.<br /> |


#### ZabbixRoleSpec



ZabbixRoleSpec defines the desired state of a Zabbix user role. The operator owns all rules:
UI elements, modules and actions that are not listed get their default access.



_Appears in:_
- [ZabbixRole](#zabbixrole)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `resyncPeriod` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#duration-v1-meta)_ | ResyncPeriod controls how often a successfully reconciled object is<br />checked against Zabbix. Zero disables periodic reconciliation.<br />When omitted, the operator-wide default is used. |  |  |
| `fullDriftCheckPeriod` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#duration-v1-meta)_ | FullDriftCheckPeriod limits full exports of unchanged hosts and templates.<br />Omitted or zero checks on every reconciliation. |  |  |
| `zabbixInstanceSelector` _[LabelSelector](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#labelselector-v1-meta)_ | ZabbixInstanceSelector selects all ZabbixInstances that receive this object.<br />Instances are selected in all namespaces. |  | Required: \{\} <br /> |
| `name` _string_ | Name is the name of the role in Zabbix. Zabbix requires it to be unique. |  | MaxLength: 255 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `type` _[ZabbixUserType](#zabbixusertype)_ | Type is the user type of the users with the role. | User | Enum: [User Admin SuperAdmin] <br />Optional: \{\} <br /> |
| `ui` _[ZabbixRoleRule](#zabbixrolerule) array_ | UI enables or disables access to UI elements. |  | MaxItems: 128 <br />Optional: \{\} <br /> |
| `uiDefaultAccess` _[ZabbixAccess](#zabbixaccess)_ | UIDefaultAccess is the access to UI elements that are not listed in ui, including new ones. | Enabled | Enum: [Enabled Disabled] <br />Optional: \{\} <br /> |
| `servicesRead` _[ZabbixRoleServiceAccess](#zabbixroleserviceaccess)_ | ServicesRead selects the services with read-only access. | \{ mode:All \} | Optional: \{\} <br /> |
| `servicesWrite` _[ZabbixRoleServiceAccess](#zabbixroleserviceaccess)_ | ServicesWrite selects the services with read-write access. | \{ mode:Tagged \} | Optional: \{\} <br /> |
| `modules` _[ZabbixRoleModule](#zabbixrolemodule) array_ | Modules enables or disables access to frontend modules. |  | MaxItems: 256 <br />Optional: \{\} <br /> |
| `modulesDefaultAccess` _[ZabbixAccess](#zabbixaccess)_ | ModulesDefaultAccess is the access to modules that are not listed in modules, including new ones. | Enabled | Enum: [Enabled Disabled] <br />Optional: \{\} <br /> |
| `apiAccess` _[ZabbixAccess](#zabbixaccess)_ | APIAccess enables or disables access to the API. | Enabled | Enum: [Enabled Disabled] <br />Optional: \{\} <br /> |
| `apiMode` _[ZabbixRoleAPIMode](#zabbixroleapimode)_ | APIMode treats apiMethods as a deny list or an allow list. | DenyList | Enum: [DenyList AllowList] <br />Optional: \{\} <br /> |
| `apiMethods` _string array_ | APIMethods are the API methods denied or allowed by apiMode, e.g. host.get or user.*. |  | MaxItems: 512 <br />Optional: \{\} <br /> |
| `actions` _[ZabbixRoleRule](#zabbixrolerule) array_ | Actions enables or disables access to actions, e.g. edit_dashboards. |  | MaxItems: 128 <br />Optional: \{\} <br /> |
| `actionsDefaultAccess` _[ZabbixAccess](#zabbixaccess)_ | ActionsDefaultAccess is the access to actions that are not listed in actions, including new ones. | Enabled | Enum: [Enabled Disabled] <br />Optional: \{\} <br /> |




#### ZabbixRoleTargetStatus



ZabbixRoleTargetStatus is the role state in a single ZabbixInstance.



_Appears in:_
- [ZabbixRoleStatus](#zabbixrolestatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ |  |  |  |
| `namespace` _string_ |  |  |  |
| `ready` _boolean_ |  |  |  |
| `message` _string_ |  |  |  |
| `observedGeneration` _integer_ |  |  |  |
| `instanceUID` _string_ |  |  |  |
| `reason` _string_ |  |  |  |
| `lastTransitionTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#time-v1-meta)_ |  |  |  |
| `lastDriftCheck` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#time-v1-meta)_ |  |  |  |
| `lastReconcileRequest` _string_ | LastReconcileRequest identifies the last successfully processed manual request. |  |  |
| `roleID` _string_ | RoleID is the Zabbix ID of the role. |  |  |


#### ZabbixSAMLAuthentication



ZabbixSAMLAuthentication configures SAML authentication.



_Appears in:_
- [ZabbixAuthentication](#zabbixauthentication)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `userDirectory` _[ZabbixSAMLUserDirectory](#zabbixsamluserdirectory)_ | UserDirectory is the SAML user directory managed by the operator. Zabbix has a single SAML<br />user directory; when it is not set, the SAML user directory is not touched. |  | Optional: \{\} <br /> |
| `caseSensitive` _boolean_ | CaseSensitive enables case-sensitive login. | true | Optional: \{\} <br /> |
| `provisioning` _boolean_ | Provisioning enables just-in-time provisioning for the configured SAML user directories. |  | Optional: \{\} <br /> |


#### ZabbixSAMLProvisioning



ZabbixSAMLProvisioning configures how users of the SAML user directory are provisioned.



_Appears in:_
- [ZabbixSAMLUserDirectory](#zabbixsamluserdirectory)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `groups` _[ZabbixProvisionGroup](#zabbixprovisiongroup) array_ | Groups map identity provider groups to Zabbix user groups and a role. |  | MaxItems: 64 <br />MinItems: 1 <br />Required: \{\} <br /> |
| `media` _[ZabbixProvisionMedia](#zabbixprovisionmedia) array_ | Media map identity provider attributes to media of provisioned users. |  | MaxItems: 64 <br />Optional: \{\} <br /> |
| `groupName` _string_ | GroupName is the SAML attribute with the group names of the user. |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `userName` _string_ | UserName is the SAML attribute with the first name of the user. |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `userLastName` _string_ | UserLastName is the SAML attribute with the last name of the user. |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `scim` _boolean_ | SCIM enables SCIM provisioning. |  | Optional: \{\} <br /> |


#### ZabbixSAMLUserDirectory



ZabbixSAMLUserDirectory is the SAML user directory.
https://www.zabbix.com/documentation/current/en/manual/api/reference/userdirectory/object



_Appears in:_
- [ZabbixSAMLAuthentication](#zabbixsamlauthentication)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `idpEntityID` _string_ | IDPEntityID is the unique identifier of the identity provider. |  | MaxLength: 1024 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `ssoURL` _string_ | SSOURL is the URL users are redirected to for logging in. |  | MaxLength: 2048 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `sloURL` _string_ | SLOURL is the URL users are redirected to for logging out. |  | MaxLength: 2048 <br />Optional: \{\} <br /> |
| `usernameAttribute` _string_ | UsernameAttribute is the SAML attribute with the user name. |  | MaxLength: 128 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `spEntityID` _string_ | SPEntityID is the unique identifier of Zabbix as service provider. |  | MaxLength: 1024 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `nameIDFormat` _string_ | NameIDFormat is the requested name ID format, e.g.<br />urn:oasis:names:tc:SAML:2.0:nameid-format:transient. |  | MaxLength: 2048 <br />Optional: \{\} <br /> |
| `signMessages` _boolean_ | SignMessages signs messages. |  | Optional: \{\} <br /> |
| `signAssertions` _boolean_ | SignAssertions signs assertions. |  | Optional: \{\} <br /> |
| `signAuthnRequests` _boolean_ | SignAuthnRequests signs AuthN requests. |  | Optional: \{\} <br /> |
| `signLogoutRequests` _boolean_ | SignLogoutRequests signs logout requests. |  | Optional: \{\} <br /> |
| `signLogoutResponses` _boolean_ | SignLogoutResponses signs logout responses. |  | Optional: \{\} <br /> |
| `encryptNameID` _boolean_ | EncryptNameID encrypts name IDs. |  | Optional: \{\} <br /> |
| `encryptAssertions` _boolean_ | EncryptAssertions encrypts assertions. |  | Optional: \{\} <br /> |
| `idpCertificateSecretKeyRef` _[SecretKeySelector](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#secretkeyselector-v1-core)_ | IDPCertificateSecretKeyRef selects the PEM certificate of the identity provider in a<br />Secret in the namespace of the ZabbixInstance. Certificates are only accepted by the API<br />when the frontend stores SAML certificates in the database ($SSO['CERT_STORAGE']). |  | Optional: \{\} <br /> |
| `spCertificateSecretKeyRef` _[SecretKeySelector](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#secretkeyselector-v1-core)_ | SPCertificateSecretKeyRef selects the PEM certificate of the service provider. |  | Optional: \{\} <br /> |
| `spPrivateKeySecretKeyRef` _[SecretKeySelector](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#secretkeyselector-v1-core)_ | SPPrivateKeySecretKeyRef selects the PEM private key of the service provider. |  | Optional: \{\} <br /> |
| `provisioning` _[ZabbixSAMLProvisioning](#zabbixsamlprovisioning)_ | Provisioning enables provisioning of users from the SAML user directory. Users are<br />provisioned on login when spec.authentication.saml.provisioning is enabled. Until the<br />referenced roles, user groups and media types are ready, the user directory is kept without<br />provisioning. |  | Optional: \{\} <br /> |


#### ZabbixSMTPAuthentication

_Underlying type:_ _string_

ZabbixSMTPAuthentication is the SMTP authentication method of a media type in Zabbix exports.

_Validation:_
- Enum: [NONE PASSWORD OAUTH]

_Appears in:_
- [ZabbixMediaTypeSpec](#zabbixmediatypespec)

| Field | Description |
| --- | --- |
| `NONE` |  |
| `PASSWORD` |  |
| `OAUTH` |  |


#### ZabbixSMTPSecurity

_Underlying type:_ _string_

ZabbixSMTPSecurity is the SMTP connection security of a media type in Zabbix exports.

_Validation:_
- Enum: [NONE STARTTLS SSL_OR_TLS]

_Appears in:_
- [ZabbixMediaTypeSpec](#zabbixmediatypespec)



#### ZabbixSNMPAuthProtocol

_Underlying type:_ _string_

ZabbixSNMPAuthProtocol is a value of Zabbix exports.

_Validation:_
- Enum: [MD5 SHA1 SHA224 SHA256 SHA384 SHA512]

_Appears in:_
- [ZabbixSNMPInterfaceDetails](#zabbixsnmpinterfacedetails)

| Field | Description |
| --- | --- |
| `MD5` |  |
| `SHA1` |  |
| `SHA224` |  |
| `SHA256` |  |
| `SHA384` |  |
| `SHA512` |  |


#### ZabbixSNMPInterfaceDetails



ZabbixSNMPInterfaceDetails are the details of an SNMP interface.



_Appears in:_
- [ZabbixHostInterface](#zabbixhostinterface)
- [ZabbixHostPrototypeInterface](#zabbixhostprototypeinterface)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `version` _[ZabbixSNMPVersion](#zabbixsnmpversion)_ | Version is the version field of Zabbix exports. |  | Enum: [SNMPV1 SNMPV2 SNMPV3] <br />Optional: \{\} <br /> |
| `bulk` _[ZabbixExportBoolean](#zabbixexportboolean)_ | Bulk is the bulk field of Zabbix exports. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `community` _string_ | Community is the community field of Zabbix exports. |  | Optional: \{\} <br /> |
| `max_repetitions` _string_ | MaxRepetitions is the max_repetitions field of Zabbix exports. |  | Optional: \{\} <br /> |
| `contextname` _string_ | ContextName is the contextname field of Zabbix exports. |  | Optional: \{\} <br /> |
| `securityname` _string_ | SecurityName is the securityname field of Zabbix exports. |  | Optional: \{\} <br /> |
| `securitylevel` _[ZabbixSNMPSecurityLevel](#zabbixsnmpsecuritylevel)_ | SecurityLevel is the securitylevel field of Zabbix exports. |  | Enum: [NOAUTHNOPRIV AUTHNOPRIV AUTHPRIV] <br />Optional: \{\} <br /> |
| `authprotocol` _[ZabbixSNMPAuthProtocol](#zabbixsnmpauthprotocol)_ | AuthProtocol is the authprotocol field of Zabbix exports. |  | Enum: [MD5 SHA1 SHA224 SHA256 SHA384 SHA512] <br />Optional: \{\} <br /> |
| `authpassphrase` _string_ | AuthPassphrase is the authpassphrase field of Zabbix exports. |  | Optional: \{\} <br /> |
| `privprotocol` _[ZabbixSNMPPrivProtocol](#zabbixsnmpprivprotocol)_ | PrivProtocol is the privprotocol field of Zabbix exports. |  | Enum: [DES AES128 AES192 AES256 AES192C AES256C] <br />Optional: \{\} <br /> |
| `privpassphrase` _string_ | PrivPassphrase is the privpassphrase field of Zabbix exports. |  | Optional: \{\} <br /> |


#### ZabbixSNMPPrivProtocol

_Underlying type:_ _string_

ZabbixSNMPPrivProtocol is a value of Zabbix exports.

_Validation:_
- Enum: [DES AES128 AES192 AES256 AES192C AES256C]

_Appears in:_
- [ZabbixSNMPInterfaceDetails](#zabbixsnmpinterfacedetails)

| Field | Description |
| --- | --- |
| `DES` |  |
| `AES128` |  |
| `AES192` |  |
| `AES256` |  |
| `AES192C` |  |
| `AES256C` |  |


#### ZabbixSNMPSecurityLevel

_Underlying type:_ _string_

ZabbixSNMPSecurityLevel is a value of Zabbix exports.

_Validation:_
- Enum: [NOAUTHNOPRIV AUTHNOPRIV AUTHPRIV]

_Appears in:_
- [ZabbixSNMPInterfaceDetails](#zabbixsnmpinterfacedetails)

| Field | Description |
| --- | --- |
| `NOAUTHNOPRIV` |  |
| `AUTHNOPRIV` |  |
| `AUTHPRIV` |  |


#### ZabbixSNMPVersion

_Underlying type:_ _string_

ZabbixSNMPVersion is a value of Zabbix exports.

_Validation:_
- Enum: [SNMPV1 SNMPV2 SNMPV3]

_Appears in:_
- [ZabbixSNMPInterfaceDetails](#zabbixsnmpinterfacedetails)

| Field | Description |
| --- | --- |
| `SNMPV1` |  |
| `SNMPV2` |  |
| `SNMPV3` |  |


#### ZabbixScript



ZabbixScript is the Schema for the zabbixscripts API.
https://www.zabbix.com/documentation/7.4/en/manual/api/reference/script/object



_Appears in:_
- [ZabbixScriptList](#zabbixscriptlist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `zabbix.swisscom.com/v1` | | |
| `kind` _string_ | `ZabbixScript` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[ZabbixScriptSpec](#zabbixscriptspec)_ |  |  |  |


#### ZabbixScriptAuthType

_Underlying type:_ _string_

ZabbixScriptAuthType is the SSH authentication method of a script.

_Validation:_
- Enum: [Password PublicKey]

_Appears in:_
- [ZabbixScriptSpec](#zabbixscriptspec)

| Field | Description |
| --- | --- |
| `Password` |  |
| `PublicKey` |  |


#### ZabbixScriptExecuteOn

_Underlying type:_ _string_

ZabbixScriptExecuteOn is where a script of type Script runs.

_Validation:_
- Enum: [Agent Server ServerOrProxy]

_Appears in:_
- [ZabbixScriptSpec](#zabbixscriptspec)



#### ZabbixScriptHostAccess

_Underlying type:_ _string_

ZabbixScriptHostAccess is the host permission needed to run a manual script.

_Validation:_
- Enum: [Read Write]

_Appears in:_
- [ZabbixScriptSpec](#zabbixscriptspec)



#### ZabbixScriptList



ZabbixScriptList contains a list of ZabbixScript.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `zabbix.swisscom.com/v1` | | |
| `kind` _string_ | `ZabbixScriptList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[ZabbixScript](#zabbixscript) array_ |  |  |  |


#### ZabbixScriptManualInput



ZabbixScriptManualInput enables user-provided input for manual scripts.



_Appears in:_
- [ZabbixScriptSpec](#zabbixscriptspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `prompt` _string_ | Prompt is the manual input prompt text. |  | MaxLength: 255 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `validator` _string_ | Validator is a regular expression (String) or a comma-separated list of values (List)<br />the input is validated with. |  | MaxLength: 2048 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `validatorType` _[ZabbixScriptValidatorType](#zabbixscriptvalidatortype)_ | ValidatorType selects how validator is interpreted. | String | Enum: [String List] <br />Optional: \{\} <br /> |
| `defaultValue` _string_ | DefaultValue is the default input. String validator only. |  | MaxLength: 255 <br />Optional: \{\} <br /> |


#### ZabbixScriptReference



ZabbixScriptReference refers to a ZabbixScript resource.



_Appears in:_
- [ZabbixActionOperation](#zabbixactionoperation)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name of the ZabbixScript resource. The script must be reconciled to every<br />ZabbixInstance the referencing object is synchronized to. |  | MinLength: 1 <br />Required: \{\} <br /> |


#### ZabbixScriptScope

_Underlying type:_ _string_

ZabbixScriptScope is where a global script can be used.

_Validation:_
- Enum: [ActionOperation ManualHostAction ManualEventAction]

_Appears in:_
- [ZabbixScriptSpec](#zabbixscriptspec)

| Field | Description |
| --- | --- |
| `ActionOperation` |  |
| `ManualHostAction` |  |
| `ManualEventAction` |  |


#### ZabbixScriptSpec



ZabbixScriptSpec defines the desired state of a Zabbix global script.



_Appears in:_
- [ZabbixScript](#zabbixscript)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `resyncPeriod` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#duration-v1-meta)_ | ResyncPeriod controls how often a successfully reconciled object is<br />checked against Zabbix. Zero disables periodic reconciliation.<br />When omitted, the operator-wide default is used. |  |  |
| `fullDriftCheckPeriod` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#duration-v1-meta)_ | FullDriftCheckPeriod limits full exports of unchanged hosts and templates.<br />Omitted or zero checks on every reconciliation. |  |  |
| `zabbixInstanceSelector` _[LabelSelector](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#labelselector-v1-meta)_ | ZabbixInstanceSelector selects all ZabbixInstances that receive this object.<br />Instances are selected in all namespaces. |  | Required: \{\} <br /> |
| `name` _string_ | Name is the name of the script. Zabbix requires the name to be unique within its menuPath. |  | MaxLength: 255 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `type` _[ZabbixScriptType](#zabbixscripttype)_ | Type is the type of the script. URL scripts require a manual scope. |  | Enum: [Script IPMI SSH Telnet Webhook URL] <br />Required: \{\} <br /> |
| `scope` _[ZabbixScriptScope](#zabbixscriptscope)_ | Scope is where the script can be used. |  | Enum: [ActionOperation ManualHostAction ManualEventAction] <br />Required: \{\} <br /> |
| `command` _string_ | Command is the command to run. Required for all types except URL. |  | MaxLength: 65535 <br />Optional: \{\} <br /> |
| `executeOn` _[ZabbixScriptExecuteOn](#zabbixscriptexecuteon)_ | ExecuteOn is where a Script script runs. Defaults to ServerOrProxy. |  | Enum: [Agent Server ServerOrProxy] <br />Optional: \{\} <br /> |
| `menuPath` _string_ | MenuPath are folders separated by slashes that form the frontend menu of a manual script. |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `authType` _[ZabbixScriptAuthType](#zabbixscriptauthtype)_ | AuthType is the authentication method of an SSH script. Defaults to Password. |  | Enum: [Password PublicKey] <br />Optional: \{\} <br /> |
| `username` _string_ | Username is the user name of SSH and Telnet scripts. |  | MaxLength: 64 <br />Optional: \{\} <br /> |
| `passwordFrom` _[ZabbixSecretValueSource](#zabbixsecretvaluesource)_ | PasswordFrom reads the password of SSH scripts with Password authentication and Telnet<br />scripts from a Secret in the operator namespace. Zabbix does not return passwords, so the<br />operator rewrites the password whenever the Secret value changes. |  | Optional: \{\} <br /> |
| `publicKey` _string_ | PublicKey is the name of the public key file of SSH scripts with PublicKey authentication. |  | MaxLength: 64 <br />Optional: \{\} <br /> |
| `privateKey` _string_ | PrivateKey is the name of the private key file of SSH scripts with PublicKey authentication. |  | MaxLength: 64 <br />Optional: \{\} <br /> |
| `port` _string_ | Port is the port of SSH and Telnet scripts. |  | MaxLength: 64 <br />Optional: \{\} <br /> |
| `hostGroupRef` _[ZabbixHostGroupReference](#zabbixhostgroupreference)_ | HostGroupRef refers to the ZabbixHostGroup resource whose hosts the script can run on.<br />When omitted, the script is available on all host groups. |  | Optional: \{\} <br /> |
| `userGroupRef` _[ZabbixUserGroupReference](#zabbixusergroupreference)_ | UserGroupRef refers to the ZabbixUserGroup resource allowed to run a manual script. When<br />omitted, the script is available to all user groups. |  | Optional: \{\} <br /> |
| `hostAccess` _[ZabbixScriptHostAccess](#zabbixscripthostaccess)_ | HostAccess is the host permission needed to run a manual script. Defaults to Read. |  | Enum: [Read Write] <br />Optional: \{\} <br /> |
| `confirmation` _string_ | Confirmation is the confirmation pop-up text of a manual script. |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `timeout` _string_ | Timeout is the execution timeout of a Webhook script, e.g. 30s (1-60s). Defaults to 30s. |  | MaxLength: 32 <br />Optional: \{\} <br /> |
| `parameters` _[ZabbixNameValue](#zabbixnamevalue) array_ | Parameters are the input parameters of a Webhook script. |  | MaxItems: 256 <br />Optional: \{\} <br /> |
| `description` _string_ | Description is the description of the script. |  | MaxLength: 65535 <br />Optional: \{\} <br /> |
| `url` _string_ | URL is the URL of a URL script. |  | MaxLength: 2048 <br />Optional: \{\} <br /> |
| `newWindow` _boolean_ | NewWindow opens the URL of a URL script in a new window. Defaults to true. |  | Optional: \{\} <br /> |
| `manualInput` _[ZabbixScriptManualInput](#zabbixscriptmanualinput)_ | ManualInput enables user-provided input for a manual script. |  | Optional: \{\} <br /> |




#### ZabbixScriptTargetStatus



ZabbixScriptTargetStatus is the script state in a single ZabbixInstance.



_Appears in:_
- [ZabbixScriptStatus](#zabbixscriptstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ |  |  |  |
| `namespace` _string_ |  |  |  |
| `ready` _boolean_ |  |  |  |
| `message` _string_ |  |  |  |
| `observedGeneration` _integer_ |  |  |  |
| `instanceUID` _string_ |  |  |  |
| `reason` _string_ |  |  |  |
| `lastTransitionTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#time-v1-meta)_ |  |  |  |
| `lastDriftCheck` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#time-v1-meta)_ |  |  |  |
| `lastReconcileRequest` _string_ | LastReconcileRequest identifies the last successfully processed manual request. |  |  |
| `scriptID` _string_ | ScriptID is the Zabbix ID of the script. |  |  |
| `passwordChecksum` _string_ | PasswordChecksum is a keyed checksum of the password last written to Zabbix. Zabbix does<br />not return passwords, so the checksum is used to detect Secret changes. |  | Optional: \{\} <br /> |


#### ZabbixScriptType

_Underlying type:_ _string_

ZabbixScriptType is the type of a global script.

_Validation:_
- Enum: [Script IPMI SSH Telnet Webhook URL]

_Appears in:_
- [ZabbixScriptSpec](#zabbixscriptspec)

| Field | Description |
| --- | --- |
| `Script` |  |
| `IPMI` |  |
| `SSH` |  |
| `Telnet` |  |
| `Webhook` |  |
| `URL` |  |


#### ZabbixScriptValidatorType

_Underlying type:_ _string_

ZabbixScriptValidatorType is the type of the manual input validator of a script.

_Validation:_
- Enum: [String List]

_Appears in:_
- [ZabbixScriptManualInput](#zabbixscriptmanualinput)



#### ZabbixSecretKeySelector



ZabbixSecretKeySelector selects a key of a Secret in the operator namespace.



_Appears in:_
- [ZabbixSecretValueSource](#zabbixsecretvaluesource)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name of the Secret in the namespace of the operator. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `key` _string_ | Key is the key of the Secret data holding the value. |  | MinLength: 1 <br />Required: \{\} <br /> |


#### ZabbixSecretValueSource



ZabbixSecretValueSource is a value read from a Secret in the operator namespace.



_Appears in:_
- [ZabbixGlobalMacroSpec](#zabbixglobalmacrospec)
- [ZabbixHostMacro](#zabbixhostmacro)
- [ZabbixHostSpec](#zabbixhostspec)
- [ZabbixMacro](#zabbixmacro)
- [ZabbixMediaTypeSpec](#zabbixmediatypespec)
- [ZabbixProxySpec](#zabbixproxyspec)
- [ZabbixScriptSpec](#zabbixscriptspec)
- [ZabbixUserSpec](#zabbixuserspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `secretKeyRef` _[ZabbixSecretKeySelector](#zabbixsecretkeyselector)_ | SecretKeyRef selects the Secret key holding the value. |  | Required: \{\} <br /> |


#### ZabbixServer







_Appears in:_
- [ZabbixInstanceSpec](#zabbixinstancespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `resources` _[ResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#resourcerequirements-v1-core)_ |  | \{  \} |  |
| `service` _[ZabbixService](#zabbixservice)_ |  |  |  |
| `config` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#envvar-v1-core) array_ | config provides container environment variables for this service.<br />Variables override operator-wide configuration with the same name. |  |  |
| `extraEnv` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#envvar-v1-core) array_ |  |  |  |
| `extraVolumeMounts` _[VolumeMount](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#volumemount-v1-core) array_ |  |  |  |
| `extraContainers` _[Container](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#container-v1-core) array_ |  |  |  |
| `extraInitContainers` _[Container](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#container-v1-core) array_ |  |  |  |
| `extraVolumes` _[Volume](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#volume-v1-core) array_ |  |  |  |
| `podSecurityContext` _[PodSecurityContext](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#podsecuritycontext-v1-core)_ |  |  |  |
| `livenessProbe` _[Probe](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#probe-v1-core)_ |  |  |  |
| `readinessProbe` _[Probe](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#probe-v1-core)_ |  |  |  |
| `startupProbe` _[Probe](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#probe-v1-core)_ |  |  |  |
| `nodeSelector` _object (keys:string, values:string)_ |  |  |  |
| `image` _[ZabbixImage](#zabbiximage)_ |  |  |  |


#### ZabbixService







_Appears in:_
- [ZabbixAgent](#zabbixagent)
- [ZabbixBase](#zabbixbase)
- [ZabbixServer](#zabbixserver)
- [ZabbixWebServer](#zabbixwebserver)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[ServiceType](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#servicetype-v1-core)_ |  |  |  |
| `clusterIP` _string_ |  |  |  |
| `externalIPs` _string array_ |  |  |  |
| `loadBalancerIP` _string_ |  |  |  |
| `loadBalancerSourceRanges` _string array_ |  |  |  |
| `loadBalancerClass` _string_ |  |  |  |
| `port` _integer_ |  |  |  |
| `nodePort` _integer_ |  |  |  |
| `annotations` _object (keys:string, values:string)_ |  |  |  |


#### ZabbixSyncSpec



ZabbixSyncSpec selects the ZabbixInstances that receive a Zabbix object and controls its resynchronization.



_Appears in:_
- [ZabbixActionSpec](#zabbixactionspec)
- [ZabbixGlobalMacroSpec](#zabbixglobalmacrospec)
- [ZabbixGroupSpec](#zabbixgroupspec)
- [ZabbixHostSpec](#zabbixhostspec)
- [ZabbixMediaTypeSpec](#zabbixmediatypespec)
- [ZabbixProxyGroupSpec](#zabbixproxygroupspec)
- [ZabbixProxySpec](#zabbixproxyspec)
- [ZabbixRoleSpec](#zabbixrolespec)
- [ZabbixScriptSpec](#zabbixscriptspec)
- [ZabbixTemplateSpec](#zabbixtemplatespec)
- [ZabbixUserGroupSpec](#zabbixusergroupspec)
- [ZabbixUserSpec](#zabbixuserspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `resyncPeriod` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#duration-v1-meta)_ | ResyncPeriod controls how often a successfully reconciled object is<br />checked against Zabbix. Zero disables periodic reconciliation.<br />When omitted, the operator-wide default is used. |  |  |
| `fullDriftCheckPeriod` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#duration-v1-meta)_ | FullDriftCheckPeriod limits full exports of unchanged hosts and templates.<br />Omitted or zero checks on every reconciliation. |  |  |
| `zabbixInstanceSelector` _[LabelSelector](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#labelselector-v1-meta)_ | ZabbixInstanceSelector selects all ZabbixInstances that receive this object.<br />Instances are selected in all namespaces. |  | Required: \{\} <br /> |


#### ZabbixSyncStatus



ZabbixSyncStatus is the observed state shared by resources synchronized to ZabbixInstances.



_Appears in:_
- [ZabbixActionStatus](#zabbixactionstatus)
- [ZabbixGlobalMacroStatus](#zabbixglobalmacrostatus)
- [ZabbixGroupStatus](#zabbixgroupstatus)
- [ZabbixHostStatus](#zabbixhoststatus)
- [ZabbixMediaTypeStatus](#zabbixmediatypestatus)
- [ZabbixProxyStatus](#zabbixproxystatus)
- [ZabbixRoleStatus](#zabbixrolestatus)
- [ZabbixScriptStatus](#zabbixscriptstatus)
- [ZabbixTemplateStatus](#zabbixtemplatestatus)
- [ZabbixUserGroupStatus](#zabbixusergroupstatus)
- [ZabbixUserStatus](#zabbixuserstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ |  |  |  |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#condition-v1-meta) array_ | Conditions represent the current state of the resource. |  |  |


#### ZabbixTag



ZabbixTag is a tag.



_Appears in:_
- [ZabbixActionOperation](#zabbixactionoperation)
- [ZabbixHTTPTest](#zabbixhttptest)
- [ZabbixHostPrototype](#zabbixhostprototype)
- [ZabbixHostSpec](#zabbixhostspec)
- [ZabbixItem](#zabbixitem)
- [ZabbixItemBase](#zabbixitembase)
- [ZabbixItemPrototype](#zabbixitemprototype)
- [ZabbixLLDOverrideOperation](#zabbixlldoverrideoperation)
- [ZabbixRoleServiceAccess](#zabbixroleserviceaccess)
- [ZabbixTemplateSpec](#zabbixtemplatespec)
- [ZabbixTrigger](#zabbixtrigger)
- [ZabbixTriggerPrototype](#zabbixtriggerprototype)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `tag` _string_ | Tag is the tag field of Zabbix exports. |  | Required: \{\} <br /> |
| `value` _string_ | Value is the value field of Zabbix exports. |  | Optional: \{\} <br /> |


#### ZabbixTagFilter



ZabbixTagFilter restricts the problems of a host group a user group can see to the problems
with a tag.



_Appears in:_
- [ZabbixUserGroupSpec](#zabbixusergroupspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `hostGroupRef` _[ZabbixHostGroupReference](#zabbixhostgroupreference)_ | HostGroupRef refers to the ZabbixHostGroup resource. |  | Required: \{\} <br /> |
| `tag` _string_ | Tag is the tag name. Empty matches all problems of the host group. |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `value` _string_ | Value is the tag value. Empty matches all values. |  | MaxLength: 255 <br />Optional: \{\} <br /> |


#### ZabbixTargetStatus



ZabbixTargetStatus is the synchronization result in a single ZabbixInstance.



_Appears in:_
- [ZabbixActionTargetStatus](#zabbixactiontargetstatus)
- [ZabbixGlobalMacroTargetStatus](#zabbixglobalmacrotargetstatus)
- [ZabbixGroupTargetStatus](#zabbixgrouptargetstatus)
- [ZabbixHostTargetStatus](#zabbixhosttargetstatus)
- [ZabbixMediaTypeTargetStatus](#zabbixmediatypetargetstatus)
- [ZabbixProxyTargetStatus](#zabbixproxytargetstatus)
- [ZabbixRoleTargetStatus](#zabbixroletargetstatus)
- [ZabbixScriptTargetStatus](#zabbixscripttargetstatus)
- [ZabbixTemplateTargetStatus](#zabbixtemplatetargetstatus)
- [ZabbixUserGroupTargetStatus](#zabbixusergrouptargetstatus)
- [ZabbixUserTargetStatus](#zabbixusertargetstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ |  |  |  |
| `namespace` _string_ |  |  |  |
| `ready` _boolean_ |  |  |  |
| `message` _string_ |  |  |  |
| `observedGeneration` _integer_ |  |  |  |
| `instanceUID` _string_ |  |  |  |
| `reason` _string_ |  |  |  |
| `lastTransitionTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#time-v1-meta)_ |  |  |  |
| `lastDriftCheck` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#time-v1-meta)_ |  |  |  |
| `lastReconcileRequest` _string_ | LastReconcileRequest identifies the last successfully processed manual request. |  |  |


#### ZabbixTemplate



ZabbixTemplate is the Schema for the zabbixtemplates API.
https://www.zabbix.com/documentation/7.4/en/manual/api/reference/template/object



_Appears in:_
- [ZabbixTemplateList](#zabbixtemplatelist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `zabbix.swisscom.com/v1` | | |
| `kind` _string_ | `ZabbixTemplate` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[ZabbixTemplateSpec](#zabbixtemplatespec)_ |  |  |  |


#### ZabbixTemplateGroup



ZabbixTemplateGroup is the Schema for the zabbixtemplategroups API.
https://www.zabbix.com/documentation/current/en/manual/api/reference/templategroup/object



_Appears in:_
- [ZabbixTemplateGroupList](#zabbixtemplategrouplist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `zabbix.swisscom.com/v1` | | |
| `kind` _string_ | `ZabbixTemplateGroup` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[ZabbixGroupSpec](#zabbixgroupspec)_ |  |  |  |


#### ZabbixTemplateGroupList



ZabbixTemplateGroupList contains a list of ZabbixTemplateGroup.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `zabbix.swisscom.com/v1` | | |
| `kind` _string_ | `ZabbixTemplateGroupList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[ZabbixTemplateGroup](#zabbixtemplategroup) array_ |  |  |  |


#### ZabbixTemplateGroupReference



ZabbixTemplateGroupReference refers to a ZabbixTemplateGroup resource.



_Appears in:_
- [ZabbixTemplateGroupRight](#zabbixtemplategroupright)
- [ZabbixTemplateSpec](#zabbixtemplatespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name of the ZabbixTemplateGroup resource. The template group must be reconciled<br />to every ZabbixInstance the referencing object is synchronized to. |  | MinLength: 1 <br />Required: \{\} <br /> |


#### ZabbixTemplateGroupRight



ZabbixTemplateGroupRight is the permission of a user group to a template group.



_Appears in:_
- [ZabbixUserGroupSpec](#zabbixusergroupspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `templateGroupRef` _[ZabbixTemplateGroupReference](#zabbixtemplategroupreference)_ | TemplateGroupRef refers to the ZabbixTemplateGroup resource. |  | Required: \{\} <br /> |
| `permission` _[ZabbixPermission](#zabbixpermission)_ | Permission is the access level to the template group. |  | Enum: [Deny Read ReadWrite] <br />Required: \{\} <br /> |


#### ZabbixTemplateList



ZabbixTemplateList contains a list of ZabbixTemplate.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `zabbix.swisscom.com/v1` | | |
| `kind` _string_ | `ZabbixTemplateList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[ZabbixTemplate](#zabbixtemplate) array_ |  |  |  |


#### ZabbixTemplateReference



ZabbixTemplateReference refers to a ZabbixTemplate resource.



_Appears in:_
- [ZabbixActionCondition](#zabbixactioncondition)
- [ZabbixActionOperation](#zabbixactionoperation)
- [ZabbixHostPrototype](#zabbixhostprototype)
- [ZabbixHostSpec](#zabbixhostspec)
- [ZabbixLLDOverrideOperation](#zabbixlldoverrideoperation)
- [ZabbixTemplateSpec](#zabbixtemplatespec)
- [ZabbixTriggerReference](#zabbixtriggerreference)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name of the ZabbixTemplate resource. The template must be reconciled to every<br />ZabbixInstance the referencing object is synchronized to. |  | MinLength: 1 <br />Required: \{\} <br /> |


#### ZabbixTemplateSpec



ZabbixTemplateSpec defines the desired state of a Zabbix template. Apart from the operator
fields (zabbixInstanceSelector, resyncPeriod, templateGroupRefs, templateRefs and the valueFrom
of macros), its fields match a template of a Zabbix YAML or JSON export, so that an exported
template can be used as the spec. The groups and templates of the export are replaced by
templateGroupRefs and templateRefs, and the top-level triggers and graphs of the export that
belong to the template are moved into the spec.
https://www.zabbix.com/documentation/7.4/en/manual/api/reference/template/object



_Appears in:_
- [ZabbixTemplate](#zabbixtemplate)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `resyncPeriod` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#duration-v1-meta)_ | ResyncPeriod controls how often a successfully reconciled object is<br />checked against Zabbix. Zero disables periodic reconciliation.<br />When omitted, the operator-wide default is used. |  |  |
| `fullDriftCheckPeriod` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#duration-v1-meta)_ | FullDriftCheckPeriod limits full exports of unchanged hosts and templates.<br />Omitted or zero checks on every reconciliation. |  |  |
| `zabbixInstanceSelector` _[LabelSelector](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#labelselector-v1-meta)_ | ZabbixInstanceSelector selects all ZabbixInstances that receive this object.<br />Instances are selected in all namespaces. |  | Required: \{\} <br /> |
| `templateGroupRefs` _[ZabbixTemplateGroupReference](#zabbixtemplategroupreference) array_ | TemplateGroupRefs are the ZabbixTemplateGroup resources the template belongs to. |  | MaxItems: 100 <br />MinItems: 1 <br />Required: \{\} <br /> |
| `templateRefs` _[ZabbixTemplateReference](#zabbixtemplatereference) array_ | TemplateRefs are the ZabbixTemplate resources linked to the template. |  | MaxItems: 100 <br />Optional: \{\} <br /> |
| `uuid` _string_ | UUID is the universal identifier of the template, 32 lowercase hexadecimal characters. Zabbix<br />identifies the template by it in every instance. When omitted, the operator derives it from<br />the resource name. Immutable. |  | Pattern: `^[0-9a-f]\{32\}$` <br />Optional: \{\} <br /> |
| `template` _string_ | Template is the technical name of the template. Zabbix requires it to be unique. |  | MaxLength: 128 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `name` _string_ | Name is the visible name of the template. Defaults to the technical name. |  | MaxLength: 128 <br />Optional: \{\} <br /> |
| `description` _string_ | Description is the description of the template. |  | Optional: \{\} <br /> |
| `wizard_ready` _[ZabbixExportBoolean](#zabbixexportboolean)_ | WizardReady marks the template as available in the Host Wizard. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `readme` _string_ | Readme is the setup instructions of the template, displayed in the Host Wizard. |  | Optional: \{\} <br /> |
| `vendor` _[ZabbixTemplateVendor](#zabbixtemplatevendor)_ | Vendor identifies the vendor of the template. |  | Optional: \{\} <br /> |
| `tags` _[ZabbixTag](#zabbixtag) array_ | Tags are the tags of the template. |  | Optional: \{\} <br /> |
| `macros` _[ZabbixHostMacro](#zabbixhostmacro) array_ | Macros are the user macros of the template. |  | MaxItems: 1000 <br />Optional: \{\} <br /> |
| `valuemaps` _[ZabbixValueMap](#zabbixvaluemap) array_ | ValueMaps are the value maps of the template. |  | Optional: \{\} <br /> |
| `items` _[ZabbixItem](#zabbixitem) array_ | Items are the items of the template. |  | Optional: \{\} <br /> |
| `discovery_rules` _[ZabbixDiscoveryRule](#zabbixdiscoveryrule) array_ | DiscoveryRules are the low-level discovery rules of the template. |  | MaxItems: 500 <br />Optional: \{\} <br /> |
| `triggers` _[ZabbixTrigger](#zabbixtrigger) array_ | Triggers are the triggers of the template whose expressions reference more than one item.<br />Zabbix exports them at the top level of the export instead of in the template. |  | Optional: \{\} <br /> |
| `graphs` _[ZabbixGraph](#zabbixgraph) array_ | Graphs are the graphs of the template. Zabbix exports them at the top level of the export<br />instead of in the template. |  | Optional: \{\} <br /> |
| `httptests` _[ZabbixHTTPTest](#zabbixhttptest) array_ | HTTPTests are the web scenarios of the template. |  | Optional: \{\} <br /> |
| `dashboards` _[ZabbixDashboard](#zabbixdashboard) array_ | Dashboards are the dashboards of the template. |  | Optional: \{\} <br /> |




#### ZabbixTemplateTargetStatus



ZabbixTemplateTargetStatus is the template state in a single ZabbixInstance.



_Appears in:_
- [ZabbixTemplateStatus](#zabbixtemplatestatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ |  |  |  |
| `namespace` _string_ |  |  |  |
| `ready` _boolean_ |  |  |  |
| `message` _string_ |  |  |  |
| `observedGeneration` _integer_ |  |  |  |
| `instanceUID` _string_ |  |  |  |
| `reason` _string_ |  |  |  |
| `lastTransitionTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#time-v1-meta)_ |  |  |  |
| `lastDriftCheck` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#time-v1-meta)_ |  |  |  |
| `lastReconcileRequest` _string_ | LastReconcileRequest identifies the last successfully processed manual request. |  |  |
| `templateID` _string_ | TemplateID is the Zabbix ID of the template. |  |  |
| `documentChecksum` _string_ | DocumentChecksum identifies the export document last imported. The document contains secret<br />values, which Zabbix does not export, so the checksum is an HMAC-SHA256 keyed with the API<br />token of the operator in the instance. |  | Optional: \{\} <br /> |
| `exportChecksum` _string_ | ExportChecksum is the SHA-256 checksum of the Zabbix export of the object after the last<br />import. A different checksum of the current export means that the object was changed in<br />Zabbix, and the document is imported again. |  | Optional: \{\} <br /> |


#### ZabbixTemplateVendor



ZabbixTemplateVendor identifies the vendor of a template.



_Appears in:_
- [ZabbixTemplateSpec](#zabbixtemplatespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name field of Zabbix exports. |  | Required: \{\} <br /> |
| `version` _string_ | Version is the version field of Zabbix exports. |  | Required: \{\} <br /> |


#### ZabbixTheme

_Underlying type:_ _string_

ZabbixTheme is the frontend theme of a user.

_Validation:_
- Enum: [default blue-theme dark-theme hc-light hc-dark]

_Appears in:_
- [ZabbixUserSpec](#zabbixuserspec)



#### ZabbixTrigger



ZabbixTrigger is a trigger, as in Zabbix exports.
https://www.zabbix.com/documentation/7.4/en/manual/api/reference/trigger/object



_Appears in:_
- [ZabbixHostSpec](#zabbixhostspec)
- [ZabbixItem](#zabbixitem)
- [ZabbixTemplateSpec](#zabbixtemplatespec)
- [ZabbixTriggerPrototype](#zabbixtriggerprototype)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `uuid` _string_ | UUID is the universal identifier of the object, 32 lowercase hexadecimal characters. When<br />omitted, the operator derives a stable UUID from the template UUID and the identity of the object.<br />Not supported in hosts. |  | Optional: \{\} <br /> |
| `expression` _string_ | Expression is the expression field of Zabbix exports. |  | Required: \{\} <br /> |
| `recovery_mode` _[ZabbixTriggerRecoveryMode](#zabbixtriggerrecoverymode)_ | RecoveryMode is the recovery_mode field of Zabbix exports. |  | Enum: [EXPRESSION RECOVERY_EXPRESSION NONE] <br />Optional: \{\} <br /> |
| `recovery_expression` _string_ | RecoveryExpression is the recovery_expression field of Zabbix exports. |  | Optional: \{\} <br /> |
| `correlation_mode` _[ZabbixTriggerCorrelationMode](#zabbixtriggercorrelationmode)_ | CorrelationMode is the correlation_mode field of Zabbix exports. |  | Enum: [DISABLED TAG_VALUE] <br />Optional: \{\} <br /> |
| `correlation_tag` _string_ | CorrelationTag is the correlation_tag field of Zabbix exports. |  | Optional: \{\} <br /> |
| `name` _string_ | Name is the name field of Zabbix exports. |  | Required: \{\} <br /> |
| `event_name` _string_ | EventName is the event_name field of Zabbix exports. |  | Optional: \{\} <br /> |
| `opdata` _string_ | OpData is the opdata field of Zabbix exports. |  | Optional: \{\} <br /> |
| `url_name` _string_ | URLName is the url_name field of Zabbix exports. |  | Optional: \{\} <br /> |
| `url` _string_ | URL is the url field of Zabbix exports. |  | Optional: \{\} <br /> |
| `priority` _[ZabbixTriggerSeverity](#zabbixtriggerseverity)_ | Priority is the priority field of Zabbix exports. |  | Enum: [NOT_CLASSIFIED INFO WARNING AVERAGE HIGH DISASTER] <br />Optional: \{\} <br /> |
| `description` _string_ | Description is the description field of Zabbix exports. |  | Optional: \{\} <br /> |
| `type` _[ZabbixTriggerEventGeneration](#zabbixtriggereventgeneration)_ | Type is the type field of Zabbix exports. |  | Enum: [SINGLE MULTIPLE] <br />Optional: \{\} <br /> |
| `manual_close` _[ZabbixExportBoolean](#zabbixexportboolean)_ | ManualClose is the manual_close field of Zabbix exports. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `dependencies` _[ZabbixTriggerDependency](#zabbixtriggerdependency) array_ | Dependencies is the dependencies field of Zabbix exports. |  | Optional: \{\} <br /> |
| `tags` _[ZabbixTag](#zabbixtag) array_ | Tags is the tags field of Zabbix exports. |  | Optional: \{\} <br /> |


#### ZabbixTriggerCorrelationMode

_Underlying type:_ _string_

ZabbixTriggerCorrelationMode is a value of Zabbix exports.

_Validation:_
- Enum: [DISABLED TAG_VALUE]

_Appears in:_
- [ZabbixTrigger](#zabbixtrigger)
- [ZabbixTriggerPrototype](#zabbixtriggerprototype)

| Field | Description |
| --- | --- |
| `DISABLED` |  |
| `TAG_VALUE` |  |


#### ZabbixTriggerDependency



ZabbixTriggerDependency identifies a trigger that the trigger depends on.



_Appears in:_
- [ZabbixTrigger](#zabbixtrigger)
- [ZabbixTriggerPrototype](#zabbixtriggerprototype)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name field of Zabbix exports. |  | Required: \{\} <br /> |
| `expression` _string_ | Expression is the expression field of Zabbix exports. |  | Required: \{\} <br /> |
| `recovery_expression` _string_ | RecoveryExpression is the recovery_expression field of Zabbix exports. |  | Optional: \{\} <br /> |


#### ZabbixTriggerEventGeneration

_Underlying type:_ _string_

ZabbixTriggerEventGeneration is a value of Zabbix exports.

_Validation:_
- Enum: [SINGLE MULTIPLE]

_Appears in:_
- [ZabbixTrigger](#zabbixtrigger)
- [ZabbixTriggerPrototype](#zabbixtriggerprototype)

| Field | Description |
| --- | --- |
| `SINGLE` |  |
| `MULTIPLE` |  |


#### ZabbixTriggerPrototype



ZabbixTriggerPrototype is a trigger prototype of a discovery rule, as in Zabbix exports.
https://www.zabbix.com/documentation/7.4/en/manual/api/reference/triggerprototype/object



_Appears in:_
- [ZabbixDiscoveryRule](#zabbixdiscoveryrule)
- [ZabbixItemPrototype](#zabbixitemprototype)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `uuid` _string_ | UUID is the universal identifier of the object, 32 lowercase hexadecimal characters. When<br />omitted, the operator derives a stable UUID from the template UUID and the identity of the object.<br />Not supported in hosts. |  | Optional: \{\} <br /> |
| `expression` _string_ | Expression is the expression field of Zabbix exports. |  | Required: \{\} <br /> |
| `recovery_mode` _[ZabbixTriggerRecoveryMode](#zabbixtriggerrecoverymode)_ | RecoveryMode is the recovery_mode field of Zabbix exports. |  | Enum: [EXPRESSION RECOVERY_EXPRESSION NONE] <br />Optional: \{\} <br /> |
| `recovery_expression` _string_ | RecoveryExpression is the recovery_expression field of Zabbix exports. |  | Optional: \{\} <br /> |
| `correlation_mode` _[ZabbixTriggerCorrelationMode](#zabbixtriggercorrelationmode)_ | CorrelationMode is the correlation_mode field of Zabbix exports. |  | Enum: [DISABLED TAG_VALUE] <br />Optional: \{\} <br /> |
| `correlation_tag` _string_ | CorrelationTag is the correlation_tag field of Zabbix exports. |  | Optional: \{\} <br /> |
| `name` _string_ | Name is the name field of Zabbix exports. |  | Required: \{\} <br /> |
| `event_name` _string_ | EventName is the event_name field of Zabbix exports. |  | Optional: \{\} <br /> |
| `opdata` _string_ | OpData is the opdata field of Zabbix exports. |  | Optional: \{\} <br /> |
| `url_name` _string_ | URLName is the url_name field of Zabbix exports. |  | Optional: \{\} <br /> |
| `url` _string_ | URL is the url field of Zabbix exports. |  | Optional: \{\} <br /> |
| `priority` _[ZabbixTriggerSeverity](#zabbixtriggerseverity)_ | Priority is the priority field of Zabbix exports. |  | Enum: [NOT_CLASSIFIED INFO WARNING AVERAGE HIGH DISASTER] <br />Optional: \{\} <br /> |
| `description` _string_ | Description is the description field of Zabbix exports. |  | Optional: \{\} <br /> |
| `type` _[ZabbixTriggerEventGeneration](#zabbixtriggereventgeneration)_ | Type is the type field of Zabbix exports. |  | Enum: [SINGLE MULTIPLE] <br />Optional: \{\} <br /> |
| `manual_close` _[ZabbixExportBoolean](#zabbixexportboolean)_ | ManualClose is the manual_close field of Zabbix exports. |  | Enum: [NO YES] <br />Optional: \{\} <br /> |
| `dependencies` _[ZabbixTriggerDependency](#zabbixtriggerdependency) array_ | Dependencies is the dependencies field of Zabbix exports. |  | Optional: \{\} <br /> |
| `tags` _[ZabbixTag](#zabbixtag) array_ | Tags is the tags field of Zabbix exports. |  | Optional: \{\} <br /> |
| `discover` _[ZabbixDiscoverMode](#zabbixdiscovermode)_ | Discover is the discover field of Zabbix exports. |  | Enum: [DISCOVER NO_DISCOVER] <br />Optional: \{\} <br /> |


#### ZabbixTriggerRecoveryMode

_Underlying type:_ _string_

ZabbixTriggerRecoveryMode is a value of Zabbix exports.

_Validation:_
- Enum: [EXPRESSION RECOVERY_EXPRESSION NONE]

_Appears in:_
- [ZabbixTrigger](#zabbixtrigger)
- [ZabbixTriggerPrototype](#zabbixtriggerprototype)

| Field | Description |
| --- | --- |
| `EXPRESSION` |  |
| `RECOVERY_EXPRESSION` |  |
| `NONE` |  |


#### ZabbixTriggerReference



ZabbixTriggerReference identifies a trigger by its name (description) on a host or template.
The trigger name must be unique on the host or template.



_Appears in:_
- [ZabbixActionCondition](#zabbixactioncondition)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `hostRef` _[ZabbixHostReference](#zabbixhostreference)_ | HostRef refers to the ZabbixHost resource of the trigger. |  | Optional: \{\} <br /> |
| `templateRef` _[ZabbixTemplateReference](#zabbixtemplatereference)_ | TemplateRef refers to the ZabbixTemplate resource of the trigger. |  | Optional: \{\} <br /> |
| `name` _string_ | Name is the name of the trigger (the name field of Zabbix exports). |  | MaxLength: 255 <br />MinLength: 1 <br />Required: \{\} <br /> |


#### ZabbixTriggerSeverity

_Underlying type:_ _string_

ZabbixTriggerSeverity is a value of Zabbix exports.

_Validation:_
- Enum: [NOT_CLASSIFIED INFO WARNING AVERAGE HIGH DISASTER]

_Appears in:_
- [ZabbixLLDOverrideOperation](#zabbixlldoverrideoperation)
- [ZabbixTrigger](#zabbixtrigger)
- [ZabbixTriggerPrototype](#zabbixtriggerprototype)
- [ZabbixUserMedia](#zabbixusermedia)

| Field | Description |
| --- | --- |
| `NOT_CLASSIFIED` |  |
| `INFO` |  |
| `WARNING` |  |
| `AVERAGE` |  |
| `HIGH` |  |
| `DISASTER` |  |


#### ZabbixUser



ZabbixUser is the Schema for the zabbixusers API.
https://www.zabbix.com/documentation/7.4/en/manual/api/reference/user/object



_Appears in:_
- [ZabbixUserList](#zabbixuserlist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `zabbix.swisscom.com/v1` | | |
| `kind` _string_ | `ZabbixUser` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[ZabbixUserSpec](#zabbixuserspec)_ |  |  |  |


#### ZabbixUserAPIToken



ZabbixUserAPIToken is an API token of a user.
https://www.zabbix.com/documentation/7.4/en/manual/api/reference/token/object



_Appears in:_
- [ZabbixUserSpec](#zabbixuserspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name of the token, unique per user. It is also the key of the token in the Secret. |  | MaxLength: 64 <br />MinLength: 1 <br />Pattern: `^[-._a-zA-Z0-9]+$` <br />Required: \{\} <br /> |
| `description` _string_ | Description is the description of the token. |  | MaxLength: 65535 <br />Optional: \{\} <br /> |
| `expiresAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#time-v1-meta)_ | ExpiresAt is the expiry time of the token. The token does not expire when it is not set. |  | Optional: \{\} <br /> |


#### ZabbixUserDirectoryStatus



ZabbixUserDirectoryStatus is the state of a user directory managed by the operator.



_Appears in:_
- [ZabbixInstanceStatus](#zabbixinstancestatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name of the user directory. |  | Required: \{\} <br /> |
| `userDirectoryID` _string_ | UserDirectoryID is the Zabbix ID of the user directory. |  | Optional: \{\} <br /> |
| `secretChecksum` _string_ | SecretChecksum is the keyed checksum of the write-only values last written to Zabbix,<br />e.g. the bind password. It never contains the values. |  | Optional: \{\} <br /> |


#### ZabbixUserGroup



ZabbixUserGroup is the Schema for the zabbixusergroups API.
https://www.zabbix.com/documentation/7.4/en/manual/api/reference/usergroup/object



_Appears in:_
- [ZabbixUserGroupList](#zabbixusergrouplist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `zabbix.swisscom.com/v1` | | |
| `kind` _string_ | `ZabbixUserGroup` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[ZabbixUserGroupSpec](#zabbixusergroupspec)_ |  |  |  |


#### ZabbixUserGroupList



ZabbixUserGroupList contains a list of ZabbixUserGroup.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `zabbix.swisscom.com/v1` | | |
| `kind` _string_ | `ZabbixUserGroupList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[ZabbixUserGroup](#zabbixusergroup) array_ |  |  |  |


#### ZabbixUserGroupReference



ZabbixUserGroupReference refers to a ZabbixUserGroup resource.



_Appears in:_
- [ZabbixActionOperation](#zabbixactionoperation)
- [ZabbixAuthentication](#zabbixauthentication)
- [ZabbixProvisionGroup](#zabbixprovisiongroup)
- [ZabbixScriptSpec](#zabbixscriptspec)
- [ZabbixUserSpec](#zabbixuserspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name of the ZabbixUserGroup resource. The user group must be reconciled to<br />every ZabbixInstance the referencing object is synchronized to. |  | MinLength: 1 <br />Required: \{\} <br /> |


#### ZabbixUserGroupSpec



ZabbixUserGroupSpec defines the desired state of a Zabbix user group. Group membership is
managed by ZabbixUser resources. Multi-factor authentication methods are not supported: groups
use the default method when MFA is enabled.



_Appears in:_
- [ZabbixUserGroup](#zabbixusergroup)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `resyncPeriod` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#duration-v1-meta)_ | ResyncPeriod controls how often a successfully reconciled object is<br />checked against Zabbix. Zero disables periodic reconciliation.<br />When omitted, the operator-wide default is used. |  |  |
| `fullDriftCheckPeriod` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#duration-v1-meta)_ | FullDriftCheckPeriod limits full exports of unchanged hosts and templates.<br />Omitted or zero checks on every reconciliation. |  |  |
| `zabbixInstanceSelector` _[LabelSelector](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#labelselector-v1-meta)_ | ZabbixInstanceSelector selects all ZabbixInstances that receive this object.<br />Instances are selected in all namespaces. |  | Required: \{\} <br /> |
| `name` _string_ | Name is the name of the user group in Zabbix. Zabbix requires it to be unique. |  | MaxLength: 64 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `debugMode` _boolean_ | DebugMode enables debug mode for the users of the group. |  | Optional: \{\} <br /> |
| `guiAccess` _[ZabbixGUIAccess](#zabbixguiaccess)_ | GUIAccess is the frontend authentication method of the users of the group. | SystemDefault | Enum: [SystemDefault Internal LDAP Disabled] <br />Optional: \{\} <br /> |
| `userDirectoryName` _string_ | UserDirectoryName is the name of the LDAP user directory in Zabbix that authenticates the<br />users of the group, e.g. one of spec.authentication.ldap.userDirectories of the instance.<br />The default LDAP user directory is used when it is empty. This field requires guiAccess LDAP. |  | MaxLength: 128 <br />MinLength: 1 <br />Optional: \{\} <br /> |
| `mfa` _[ZabbixAccess](#zabbixaccess)_ | MFA enables multi-factor authentication with the default method for the users of the group. | Disabled | Enum: [Enabled Disabled] <br />Optional: \{\} <br /> |
| `hostGroupRights` _[ZabbixHostGroupRight](#zabbixhostgroupright) array_ | HostGroupRights are the permissions to host groups. |  | MaxItems: 1024 <br />Optional: \{\} <br /> |
| `templateGroupRights` _[ZabbixTemplateGroupRight](#zabbixtemplategroupright) array_ | TemplateGroupRights are the permissions to template groups. |  | MaxItems: 1024 <br />Optional: \{\} <br /> |
| `tagFilters` _[ZabbixTagFilter](#zabbixtagfilter) array_ | TagFilters restrict the visible problems of host groups by tag. |  | MaxItems: 1024 <br />Optional: \{\} <br /> |




#### ZabbixUserGroupTargetStatus



ZabbixUserGroupTargetStatus is the user group state in a single ZabbixInstance.



_Appears in:_
- [ZabbixUserGroupStatus](#zabbixusergroupstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ |  |  |  |
| `namespace` _string_ |  |  |  |
| `ready` _boolean_ |  |  |  |
| `message` _string_ |  |  |  |
| `observedGeneration` _integer_ |  |  |  |
| `instanceUID` _string_ |  |  |  |
| `reason` _string_ |  |  |  |
| `lastTransitionTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#time-v1-meta)_ |  |  |  |
| `lastDriftCheck` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#time-v1-meta)_ |  |  |  |
| `lastReconcileRequest` _string_ | LastReconcileRequest identifies the last successfully processed manual request. |  |  |
| `userGroupID` _string_ | UserGroupID is the Zabbix ID of the user group. |  |  |


#### ZabbixUserList



ZabbixUserList contains a list of ZabbixUser.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `zabbix.swisscom.com/v1` | | |
| `kind` _string_ | `ZabbixUserList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[ZabbixUser](#zabbixuser) array_ |  |  |  |


#### ZabbixUserMedia



ZabbixUserMedia is a notification target of a user.



_Appears in:_
- [ZabbixUserSpec](#zabbixuserspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `mediaTypeRef` _[ZabbixMediaTypeReference](#zabbixmediatypereference)_ | MediaTypeRef refers to the ZabbixMediaType resource used to send notifications. |  | Required: \{\} <br /> |
| `sendTo` _string array_ | SendTo are the recipients. Email media types accept several addresses, other media types<br />exactly one recipient. |  | MaxItems: 64 <br />MinItems: 1 <br />items:MaxLength: 1024 <br />items:MinLength: 1 <br />Required: \{\} <br /> |
| `severities` _[ZabbixTriggerSeverity](#zabbixtriggerseverity) array_ | Severities are the trigger severities to send notifications about. Defaults to all severities. | [NOT_CLASSIFIED INFO WARNING AVERAGE HIGH DISASTER] | Enum: [NOT_CLASSIFIED INFO WARNING AVERAGE HIGH DISASTER] <br />MaxItems: 6 <br />Optional: \{\} <br /> |
| `period` _string_ | Period is the time when notifications can be sent, as time periods or user macros separated<br />by semicolons. | 1-7,00:00-24:00 | MaxLength: 1024 <br />MinLength: 1 <br />Optional: \{\} <br /> |


#### ZabbixUserReference



ZabbixUserReference refers to a ZabbixUser resource.



_Appears in:_
- [ZabbixActionOperation](#zabbixactionoperation)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name of the ZabbixUser resource. The user must be reconciled to every<br />ZabbixInstance the referencing object is synchronized to. |  | MinLength: 1 <br />Required: \{\} <br /> |


#### ZabbixUserSpec



ZabbixUserSpec defines the desired state of a Zabbix user. The operator owns the group
membership of the user. Linking users to user directories is not supported.



_Appears in:_
- [ZabbixUser](#zabbixuser)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `resyncPeriod` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#duration-v1-meta)_ | ResyncPeriod controls how often a successfully reconciled object is<br />checked against Zabbix. Zero disables periodic reconciliation.<br />When omitted, the operator-wide default is used. |  |  |
| `fullDriftCheckPeriod` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#duration-v1-meta)_ | FullDriftCheckPeriod limits full exports of unchanged hosts and templates.<br />Omitted or zero checks on every reconciliation. |  |  |
| `zabbixInstanceSelector` _[LabelSelector](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#labelselector-v1-meta)_ | ZabbixInstanceSelector selects all ZabbixInstances that receive this object.<br />Instances are selected in all namespaces. |  | Required: \{\} <br /> |
| `username` _string_ | Username is the login name of the user. Zabbix requires it to be unique. The user of the<br />operator, zabbix-operator, cannot be managed. |  | MaxLength: 100 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `passwordFrom` _[ZabbixSecretValueSource](#zabbixsecretvaluesource)_ | PasswordFrom reads the password from a Secret in the operator namespace. Zabbix does not<br />return passwords, so the operator rewrites the password whenever the Secret value changes.<br />Required for users of groups with internal frontend authentication. |  | Optional: \{\} <br /> |
| `roleRef` _[ZabbixRoleReference](#zabbixrolereference)_ | RoleRef refers to the ZabbixRole resource of the user. |  | Required: \{\} <br /> |
| `userGroupRefs` _[ZabbixUserGroupReference](#zabbixusergroupreference) array_ | UserGroupRefs refer to the ZabbixUserGroup resources the user is a member of. |  | MaxItems: 256 <br />MinItems: 1 <br />Required: \{\} <br /> |
| `medias` _[ZabbixUserMedia](#zabbixusermedia) array_ | Medias are the notification targets of the user. |  | MaxItems: 256 <br />Optional: \{\} <br /> |
| `apiTokens` _[ZabbixUserAPIToken](#zabbixuserapitoken) array_ | APITokens are the API tokens of the user. The operator owns all tokens of the user, so<br />tokens that are not listed are deleted. The generated tokens are written to the Secret<br /><instance name>-<resource name>-api-tokens in the instance namespace, with one key per token.<br />Delete a key from the Secret to regenerate the token. |  | MaxItems: 64 <br />Optional: \{\} <br /> |
| `name` _string_ | Name is the first name of the user. |  | MaxLength: 100 <br />Optional: \{\} <br /> |
| `surname` _string_ | Surname is the surname of the user. |  | MaxLength: 100 <br />Optional: \{\} <br /> |
| `url` _string_ | URL is the page the user is redirected to after logging in. |  | MaxLength: 2048 <br />Optional: \{\} <br /> |
| `autoLogin` _boolean_ | AutoLogin enables auto-login. |  | Optional: \{\} <br /> |
| `autoLogout` _string_ | AutoLogout is the session life time, e.g. 15m. 0s disables session expiry. | 15m | MaxLength: 32 <br />Optional: \{\} <br /> |
| `lang` _string_ | Lang is the language code of the user, e.g. en_US, or default for the system default. | default | MaxLength: 7 <br />Optional: \{\} <br /> |
| `refresh` _string_ | Refresh is the automatic refresh period, e.g. 30s. | 30s | MaxLength: 32 <br />Optional: \{\} <br /> |
| `rowsPerPage` _integer_ | RowsPerPage is the number of object rows shown per page. | 50 | Maximum: 999999 <br />Minimum: 1 <br />Optional: \{\} <br /> |
| `theme` _[ZabbixTheme](#zabbixtheme)_ | Theme is the frontend theme of the user. | default | Enum: [default blue-theme dark-theme hc-light hc-dark] <br />Optional: \{\} <br /> |
| `timezone` _string_ | Timezone is the time zone of the user, e.g. Europe/London, or default for the system default. | default | MaxLength: 50 <br />Optional: \{\} <br /> |




#### ZabbixUserTargetStatus



ZabbixUserTargetStatus is the user state in a single ZabbixInstance.



_Appears in:_
- [ZabbixUserStatus](#zabbixuserstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ |  |  |  |
| `namespace` _string_ |  |  |  |
| `ready` _boolean_ |  |  |  |
| `message` _string_ |  |  |  |
| `observedGeneration` _integer_ |  |  |  |
| `instanceUID` _string_ |  |  |  |
| `reason` _string_ |  |  |  |
| `lastTransitionTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#time-v1-meta)_ |  |  |  |
| `lastDriftCheck` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#time-v1-meta)_ |  |  |  |
| `lastReconcileRequest` _string_ | LastReconcileRequest identifies the last successfully processed manual request. |  |  |
| `userID` _string_ | UserID is the Zabbix ID of the user. |  |  |
| `passwordChecksum` _string_ | PasswordChecksum is a keyed checksum of the password last written to Zabbix. Zabbix does<br />not return passwords, so the checksum is used to detect Secret changes. |  | Optional: \{\} <br /> |


#### ZabbixUserType

_Underlying type:_ _string_

ZabbixUserType is the user type granted by a role.

_Validation:_
- Enum: [User Admin SuperAdmin]

_Appears in:_
- [ZabbixRoleSpec](#zabbixrolespec)

| Field | Description |
| --- | --- |
| `User` |  |
| `Admin` |  |
| `SuperAdmin` |  |


#### ZabbixValueMap



ZabbixValueMap is a value map, as in Zabbix exports.
https://www.zabbix.com/documentation/7.4/en/manual/api/reference/valuemap/object



_Appears in:_
- [ZabbixHostSpec](#zabbixhostspec)
- [ZabbixTemplateSpec](#zabbixtemplatespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `uuid` _string_ | UUID is the universal identifier of the object, 32 lowercase hexadecimal characters. When<br />omitted, the operator derives a stable UUID from the template UUID and the identity of the object.<br />Not supported in hosts. |  | Optional: \{\} <br /> |
| `name` _string_ | Name is the name field of Zabbix exports. |  | Required: \{\} <br /> |
| `mappings` _[ZabbixValueMapMapping](#zabbixvaluemapmapping) array_ | Mappings is the mappings field of Zabbix exports. |  | MinItems: 1 <br />Required: \{\} <br /> |


#### ZabbixValueMapMapping



ZabbixValueMapMapping maps a value to a new value.



_Appears in:_
- [ZabbixValueMap](#zabbixvaluemap)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[ZabbixValueMapMappingType](#zabbixvaluemapmappingtype)_ | Type is the type field of Zabbix exports. |  | Enum: [EQUAL GREATER_OR_EQUAL LESS_OR_EQUAL IN_RANGE REGEXP DEFAULT] <br />Optional: \{\} <br /> |
| `value` _string_ | Value is the value field of Zabbix exports. |  | Optional: \{\} <br /> |
| `newvalue` _string_ | NewValue is the newvalue field of Zabbix exports. |  | Required: \{\} <br /> |


#### ZabbixValueMapMappingType

_Underlying type:_ _string_

ZabbixValueMapMappingType is a value of Zabbix exports.

_Validation:_
- Enum: [EQUAL GREATER_OR_EQUAL LESS_OR_EQUAL IN_RANGE REGEXP DEFAULT]

_Appears in:_
- [ZabbixValueMapMapping](#zabbixvaluemapmapping)

| Field | Description |
| --- | --- |
| `EQUAL` |  |
| `GREATER_OR_EQUAL` |  |
| `LESS_OR_EQUAL` |  |
| `IN_RANGE` |  |
| `REGEXP` |  |
| `DEFAULT` |  |


#### ZabbixWebServer







_Appears in:_
- [ZabbixInstanceSpec](#zabbixinstancespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `resources` _[ResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#resourcerequirements-v1-core)_ |  | \{  \} |  |
| `service` _[ZabbixService](#zabbixservice)_ |  |  |  |
| `config` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#envvar-v1-core) array_ | config provides container environment variables for this service.<br />Variables override operator-wide configuration with the same name. |  |  |
| `extraEnv` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#envvar-v1-core) array_ |  |  |  |
| `extraVolumeMounts` _[VolumeMount](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#volumemount-v1-core) array_ |  |  |  |
| `extraContainers` _[Container](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#container-v1-core) array_ |  |  |  |
| `extraInitContainers` _[Container](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#container-v1-core) array_ |  |  |  |
| `extraVolumes` _[Volume](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#volume-v1-core) array_ |  |  |  |
| `podSecurityContext` _[PodSecurityContext](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#podsecuritycontext-v1-core)_ |  |  |  |
| `livenessProbe` _[Probe](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#probe-v1-core)_ |  |  |  |
| `readinessProbe` _[Probe](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#probe-v1-core)_ |  |  |  |
| `startupProbe` _[Probe](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.22/#probe-v1-core)_ |  |  |  |
| `nodeSelector` _object (keys:string, values:string)_ |  |  |  |
| `image` _[ZabbixImage](#zabbiximage)_ |  |  |  |
| `ingress` _[ZabbixIngress](#zabbixingress)_ |  |  |  |


