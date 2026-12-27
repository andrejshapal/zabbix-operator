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

package zabbixobject_test

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
)

const (
	sshUser = "root"
	linux   = "linux"
)

var (
	syncSpec = zabbixv1.ZabbixSyncSpec{
		ZabbixInstanceSelector: metav1.LabelSelector{MatchLabels: map[string]string{"test": "no-matching-instance"}},
	}
	validationMeta = metav1.ObjectMeta{GenerateName: "validation-"}
	secretRef      = &zabbixv1.ZabbixSecretValueSource{
		SecretKeyRef: zabbixv1.ZabbixSecretKeySelector{Name: "credentials", Key: "password"},
	}
)

func expectValid(object client.Object, valid bool) {
	err := k8sClient.Create(ctx, object)
	if valid {
		Expect(err).NotTo(HaveOccurred())
		Expect(k8sClient.Delete(ctx, object)).To(Succeed())
	} else {
		Expect(apierrors.IsInvalid(err)).To(BeTrue(), "got %v", err)
	}
}

var _ = DescribeTable("ZabbixMediaType validation",
	func(mutate func(*zabbixv1.ZabbixMediaTypeSpec), valid bool) {
		object := &zabbixv1.ZabbixMediaType{ObjectMeta: validationMeta, Spec: zabbixv1.ZabbixMediaTypeSpec{
			ZabbixSyncSpec: syncSpec, Name: "Email", Type: zabbixv1.ZabbixMediaTypeEmail,
		}}
		mutate(&object.Spec)
		expectValid(object, valid)
	},
	Entry("email", func(*zabbixv1.ZabbixMediaTypeSpec) {}, true),
	Entry("email with password", func(s *zabbixv1.ZabbixMediaTypeSpec) {
		s.SMTPAuthentication, s.Username, s.PasswordFrom = zabbixv1.ZabbixSMTPAuthenticationPassword, "zabbix", secretRef
	}, true),
	Entry("password without password authentication", func(s *zabbixv1.ZabbixMediaTypeSpec) {
		s.PasswordFrom = secretRef
	}, false),
	Entry("SMS without gsm_modem", func(s *zabbixv1.ZabbixMediaTypeSpec) { s.Type = zabbixv1.ZabbixMediaTypeSMS }, false),
	Entry("SMS with SMTP server", func(s *zabbixv1.ZabbixMediaTypeSpec) {
		s.Type, s.GSMModem, s.SMTPServer = zabbixv1.ZabbixMediaTypeSMS, "/dev/ttyS0", "mail.example.com"
	}, false),
	Entry("webhook with named parameters", func(s *zabbixv1.ZabbixMediaTypeSpec) {
		s.Type, s.Script = zabbixv1.ZabbixMediaTypeWebhook, "return 'OK';"
		s.Parameters = []zabbixv1.ZabbixMediaTypeParameter{{Name: "url"}}
	}, true),
	Entry("webhook without script", func(s *zabbixv1.ZabbixMediaTypeSpec) { s.Type = zabbixv1.ZabbixMediaTypeWebhook }, false),
	Entry("webhook with script parameters", func(s *zabbixv1.ZabbixMediaTypeSpec) {
		s.Type, s.Script = zabbixv1.ZabbixMediaTypeWebhook, "return 'OK';"
		s.Parameters = []zabbixv1.ZabbixMediaTypeParameter{{SortOrder: "0"}}
	}, false),
	Entry("parameter with name and sortorder", func(s *zabbixv1.ZabbixMediaTypeSpec) {
		s.Type, s.ScriptName = zabbixv1.ZabbixMediaTypeScript, "notify.sh"
		s.Parameters = []zabbixv1.ZabbixMediaTypeParameter{{Name: "url", SortOrder: "0"}}
	}, false),
)

var _ = DescribeTable("ZabbixScript validation",
	func(mutate func(*zabbixv1.ZabbixScriptSpec), valid bool) {
		object := &zabbixv1.ZabbixScript{ObjectMeta: validationMeta, Spec: zabbixv1.ZabbixScriptSpec{
			ZabbixSyncSpec: syncSpec, Name: "Ping", Type: zabbixv1.ZabbixScriptTypeScript,
			Scope: zabbixv1.ZabbixScriptScopeManualHostAction, Command: "ping {HOST.CONN}",
		}}
		mutate(&object.Spec)
		expectValid(object, valid)
	},
	Entry("script", func(*zabbixv1.ZabbixScriptSpec) {}, true),
	Entry("SSH with password", func(s *zabbixv1.ZabbixScriptSpec) {
		s.Type, s.Username, s.PasswordFrom = zabbixv1.ZabbixScriptTypeSSH, sshUser, secretRef
	}, true),
	Entry("SSH without username", func(s *zabbixv1.ZabbixScriptSpec) { s.Type = zabbixv1.ZabbixScriptTypeSSH }, false),
	Entry("SSH public key without keys", func(s *zabbixv1.ZabbixScriptSpec) {
		s.Type, s.Username, s.AuthType = zabbixv1.ZabbixScriptTypeSSH, sshUser, zabbixv1.ZabbixScriptAuthPublicKey
	}, false),
	Entry("SSH public key with password", func(s *zabbixv1.ZabbixScriptSpec) {
		s.Type, s.Username, s.AuthType = zabbixv1.ZabbixScriptTypeSSH, sshUser, zabbixv1.ZabbixScriptAuthPublicKey
		s.PublicKey, s.PrivateKey, s.PasswordFrom = "id_rsa.pub", "id_rsa", secretRef
	}, false),
	Entry("URL with command", func(s *zabbixv1.ZabbixScriptSpec) {
		s.Type, s.URL = zabbixv1.ZabbixScriptTypeURL, "https://example.com"
	}, false),
	Entry("URL for action operations", func(s *zabbixv1.ZabbixScriptSpec) {
		s.Type, s.URL, s.Command = zabbixv1.ZabbixScriptTypeURL, "https://example.com", ""
		s.Scope = zabbixv1.ZabbixScriptScopeActionOperation
	}, false),
	Entry("action operation with menu path", func(s *zabbixv1.ZabbixScriptSpec) {
		s.Scope, s.MenuPath = zabbixv1.ZabbixScriptScopeActionOperation, "Tools"
	}, false),
	Entry("script with webhook parameters", func(s *zabbixv1.ZabbixScriptSpec) { s.Timeout = "30s" }, false),
	Entry("manual input default with list validator", func(s *zabbixv1.ZabbixScriptSpec) {
		s.ManualInput = &zabbixv1.ZabbixScriptManualInput{
			Prompt: "Port", Validator: "80,443", ValidatorType: "List", DefaultValue: "80",
		}
	}, false),
)

var _ = DescribeTable("ZabbixRole validation",
	func(mutate func(*zabbixv1.ZabbixRoleSpec), valid bool) {
		object := &zabbixv1.ZabbixRole{ObjectMeta: validationMeta, Spec: zabbixv1.ZabbixRoleSpec{
			ZabbixSyncSpec: syncSpec, Name: "Operators",
		}}
		mutate(&object.Spec)
		expectValid(object, valid)
	},
	Entry("role", func(*zabbixv1.ZabbixRoleSpec) {}, true),
	Entry("tagged service access", func(s *zabbixv1.ZabbixRoleSpec) {
		s.ServicesRead = &zabbixv1.ZabbixRoleServiceAccess{
			Mode: zabbixv1.ZabbixRoleServicesTagged, Tag: &zabbixv1.ZabbixTag{Tag: "team"},
		}
	}, true),
	Entry("service tag with All mode", func(s *zabbixv1.ZabbixRoleSpec) {
		s.ServicesWrite = &zabbixv1.ZabbixRoleServiceAccess{
			Mode: zabbixv1.ZabbixRoleServicesAll, Tag: &zabbixv1.ZabbixTag{Tag: "team"},
		}
	}, false),
)

var _ = DescribeTable("ZabbixUser validation",
	func(username string, valid bool) {
		expectValid(&zabbixv1.ZabbixUser{ObjectMeta: validationMeta, Spec: zabbixv1.ZabbixUserSpec{
			ZabbixSyncSpec: syncSpec, Username: username, RoleRef: zabbixv1.ZabbixRoleReference{Name: "operators"},
			UserGroupRefs: []zabbixv1.ZabbixUserGroupReference{{Name: opsGroup}},
		}}, valid)
	},
	Entry("user", "alice", true),
	Entry("operator user", "zabbix-operator", false),
)

const opsGroup = "ops"

var _ = DescribeTable("ZabbixUser API token validation",
	func(name string, tokens []zabbixv1.ZabbixUserAPIToken, valid bool) {
		expectValid(&zabbixv1.ZabbixUser{ObjectMeta: metav1.ObjectMeta{Name: name}, Spec: zabbixv1.ZabbixUserSpec{
			ZabbixSyncSpec: syncSpec, Username: "alice", RoleRef: zabbixv1.ZabbixRoleReference{Name: "operators"},
			UserGroupRefs: []zabbixv1.ZabbixUserGroupReference{{Name: opsGroup}}, APITokens: tokens,
		}}, valid)
	},
	Entry("tokens", "alice", []zabbixv1.ZabbixUserAPIToken{{Name: "ci"}, {Name: "grafana.read-only_1"}}, true),
	Entry("duplicate token names", "alice", []zabbixv1.ZabbixUserAPIToken{{Name: "ci"}, {Name: "ci"}}, false),
	Entry("token name that is not a Secret key", "alice", []zabbixv1.ZabbixUserAPIToken{{Name: "ci token"}}, false),
	Entry("resource name too long for the Secret", strings.Repeat("a", 243), []zabbixv1.ZabbixUserAPIToken{{Name: "ci"}}, false),
)

var _ = Describe("ZabbixUserGroup validation", func() {
	It("accepts a user group", func() {
		expectValid(&zabbixv1.ZabbixUserGroup{ObjectMeta: validationMeta, Spec: zabbixv1.ZabbixUserGroupSpec{
			ZabbixSyncSpec: syncSpec, Name: "Operators",
		}}, true)
	})
})

func message() *zabbixv1.ZabbixActionMessage { return &zabbixv1.ZabbixActionMessage{} }

var _ = DescribeTable("ZabbixAction validation",
	func(mutate func(*zabbixv1.ZabbixActionSpec), valid bool) {
		object := &zabbixv1.ZabbixAction{ObjectMeta: validationMeta, Spec: zabbixv1.ZabbixActionSpec{
			ZabbixSyncSpec: syncSpec, Name: "Notify", EventSource: zabbixv1.ZabbixActionEventSourceTrigger,
			Operations: []zabbixv1.ZabbixActionOperation{{
				Type: zabbixv1.ZabbixActionOperationSendMessage, Message: message(),
				UserGroupRefs: []zabbixv1.ZabbixUserGroupReference{{Name: opsGroup}},
			}},
		}}
		mutate(&object.Spec)
		expectValid(object, valid)
	},
	Entry("trigger action", func(*zabbixv1.ZabbixActionSpec) {}, true),
	Entry("send message without recipients", func(s *zabbixv1.ZabbixActionSpec) {
		s.Operations[0].UserGroupRefs = nil
	}, false),
	Entry("send message without message", func(s *zabbixv1.ZabbixActionSpec) { s.Operations[0].Message = nil }, false),
	Entry("global script without targets", func(s *zabbixv1.ZabbixActionSpec) {
		s.Operations = []zabbixv1.ZabbixActionOperation{{
			Type: zabbixv1.ZabbixActionOperationGlobalScript, ScriptRef: &zabbixv1.ZabbixScriptReference{Name: "restart"},
		}}
	}, false),
	Entry("escalation step to before step from", func(s *zabbixv1.ZabbixActionSpec) {
		stepTo := int32(1)
		s.Operations[0].EscStepFrom, s.Operations[0].EscStepTo = 2, &stepTo
	}, false),
	Entry("host group condition with reference", func(s *zabbixv1.ZabbixActionSpec) {
		s.Filter = &zabbixv1.ZabbixActionFilter{Conditions: []zabbixv1.ZabbixActionCondition{{
			Type: zabbixv1.ZabbixActionConditionHostGroup, HostGroupRef: &zabbixv1.ZabbixHostGroupReference{Name: linux},
		}}}
	}, true),
	Entry("host group condition with value", func(s *zabbixv1.ZabbixActionSpec) {
		s.Filter = &zabbixv1.ZabbixActionFilter{Conditions: []zabbixv1.ZabbixActionCondition{{
			Type: zabbixv1.ZabbixActionConditionHostGroup, Value: "11",
		}}}
	}, false),
	Entry("trigger condition with host and template", func(s *zabbixv1.ZabbixActionSpec) {
		s.Filter = &zabbixv1.ZabbixActionFilter{Conditions: []zabbixv1.ZabbixActionCondition{{
			Type: zabbixv1.ZabbixActionConditionTrigger, Trigger: &zabbixv1.ZabbixTriggerReference{
				Name:        "High CPU",
				HostRef:     &zabbixv1.ZabbixHostReference{Name: "web"},
				TemplateRef: &zabbixv1.ZabbixTemplateReference{Name: linux},
			},
		}}}
	}, false),
	Entry("custom expression without formula IDs", func(s *zabbixv1.ZabbixActionSpec) {
		s.Filter = &zabbixv1.ZabbixActionFilter{EvalType: zabbixv1.ZabbixActionEvalCustom, Formula: "A",
			Conditions: []zabbixv1.ZabbixActionCondition{{
				Type: zabbixv1.ZabbixActionConditionEventName, Operator: "Contains", Value: "CPU",
			}}}
	}, false),
	Entry("condition not supported by the event source", func(s *zabbixv1.ZabbixActionSpec) {
		s.Filter = &zabbixv1.ZabbixActionFilter{Conditions: []zabbixv1.ZabbixActionCondition{{
			Type: zabbixv1.ZabbixActionConditionHostMetadata, Operator: "Contains", Value: linux,
		}}}
	}, false),
	Entry("autoregistration action with add host", func(s *zabbixv1.ZabbixActionSpec) {
		s.EventSource = zabbixv1.ZabbixActionEventSourceAutoregistration
		s.Operations = []zabbixv1.ZabbixActionOperation{{Type: zabbixv1.ZabbixActionOperationAddHost}}
	}, true),
	Entry("trigger action with add host", func(s *zabbixv1.ZabbixActionSpec) {
		s.Operations = []zabbixv1.ZabbixActionOperation{{Type: zabbixv1.ZabbixActionOperationAddHost}}
	}, false),
	Entry("autoregistration action with escalation", func(s *zabbixv1.ZabbixActionSpec) {
		s.EventSource, s.EscPeriod = zabbixv1.ZabbixActionEventSourceAutoregistration, "1h"
		s.Operations = []zabbixv1.ZabbixActionOperation{{Type: zabbixv1.ZabbixActionOperationAddHost}}
	}, false),
	Entry("internal action with update operations", func(s *zabbixv1.ZabbixActionSpec) {
		s.EventSource = zabbixv1.ZabbixActionEventSourceInternal
		s.UpdateOperations = []zabbixv1.ZabbixActionOperation{{
			Type: zabbixv1.ZabbixActionOperationNotifyAllInvolved, Message: message(),
		}}
	}, false),
	Entry("recovery operation with escalation", func(s *zabbixv1.ZabbixActionSpec) {
		s.RecoveryOperations = []zabbixv1.ZabbixActionOperation{{
			Type: zabbixv1.ZabbixActionOperationNotifyAllInvolved, Message: message(), EscPeriod: "1h",
		}}
	}, false),
)

var _ = Describe("ZabbixAction eventSource", func() {
	It("cannot be changed", func() {
		action := &zabbixv1.ZabbixAction{ObjectMeta: validationMeta, Spec: zabbixv1.ZabbixActionSpec{
			ZabbixSyncSpec: syncSpec, Name: "Register", EventSource: zabbixv1.ZabbixActionEventSourceAutoregistration,
		}}
		Expect(k8sClient.Create(ctx, action)).To(Succeed())
		DeferCleanup(func() { Expect(k8sClient.Delete(ctx, action)).To(Succeed()) })
		action.Spec.EventSource = zabbixv1.ZabbixActionEventSourceInternal
		Expect(apierrors.IsInvalid(k8sClient.Update(ctx, action))).To(BeTrue())
	})
})

var _ = DescribeTable("ZabbixInstance authentication validation",
	func(authentication *zabbixv1.ZabbixAuthentication, valid bool) {
		object := &zabbixv1.ZabbixInstance{
			ObjectMeta: metav1.ObjectMeta{GenerateName: "validation-", Namespace: "default"},
			Spec:       zabbixv1.ZabbixInstanceSpec{Authentication: authentication},
		}
		expectValid(object, valid)
	},
	Entry("defaults", &zabbixv1.ZabbixAuthentication{}, true),
	Entry("LDAP default authentication", &zabbixv1.ZabbixAuthentication{
		DefaultAuthentication: zabbixv1.ZabbixAuthenticationLDAP,
		LDAP:                  &zabbixv1.ZabbixLDAPAuthentication{UserDirectory: "LDAP"},
	}, true),
	Entry("LDAP default authentication without LDAP", &zabbixv1.ZabbixAuthentication{
		DefaultAuthentication: zabbixv1.ZabbixAuthenticationLDAP,
	}, false),
	Entry("LDAP without user directory", &zabbixv1.ZabbixAuthentication{LDAP: &zabbixv1.ZabbixLDAPAuthentication{}}, false),
	Entry("provisioning with deprovisioned user group", &zabbixv1.ZabbixAuthentication{
		SAML:                      &zabbixv1.ZabbixSAMLAuthentication{Provisioning: true},
		DeprovisionedUserGroupRef: &zabbixv1.ZabbixUserGroupReference{Name: "disabled"},
	}, true),
	Entry("LDAP provisioning without deprovisioned user group", &zabbixv1.ZabbixAuthentication{
		LDAP: &zabbixv1.ZabbixLDAPAuthentication{UserDirectory: "LDAP", Provisioning: true},
	}, false),
	Entry("SAML provisioning without deprovisioned user group", &zabbixv1.ZabbixAuthentication{
		SAML: &zabbixv1.ZabbixSAMLAuthentication{Provisioning: true},
	}, false),
	Entry("password longer than 70", &zabbixv1.ZabbixAuthentication{
		PasswordPolicy: &zabbixv1.ZabbixPasswordPolicy{MinLength: 71},
	}, false),
	Entry("strip domain with comma", &zabbixv1.ZabbixAuthentication{
		HTTP: &zabbixv1.ZabbixFrontendHTTPAuthentication{StripDomains: []string{"a,b"}},
	}, false),
	Entry("MFA without method", &zabbixv1.ZabbixAuthentication{MFA: &zabbixv1.ZabbixMFAAuthentication{}}, false),
)
