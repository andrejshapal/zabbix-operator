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

package zabbixmediatype

import (
	"context"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixobject"
)

var kind = zabbixobject.Kind{
	Method:      "mediatype",
	Description: "media type",
	IDField:     "mediatypeid",
	NameField:   zabbixobject.NameProperty,
	GetParams:   map[string]any{"selectMessageTemplates": zabbixobject.Extend},
}

// Types maps media types to their Zabbix values.
var Types = map[zabbixv1.ZabbixMediaTypeType]int{
	zabbixv1.ZabbixMediaTypeEmail:   0,
	zabbixv1.ZabbixMediaTypeScript:  1,
	zabbixv1.ZabbixMediaTypeSMS:     2,
	zabbixv1.ZabbixMediaTypeWebhook: 4,
}

var providers = map[zabbixv1.ZabbixMediaTypeProvider]int{
	"GENERIC_SMTP": 0, "GMAIL": 1, "GMAIL_RELAY": 2, "OFFICE365": 3, "OFFICE365_RELAY": 4,
}

var smtpSecurity = map[zabbixv1.ZabbixSMTPSecurity]int{"NONE": 0, "STARTTLS": 1, "SSL_OR_TLS": 2}

var smtpAuthentication = map[zabbixv1.ZabbixSMTPAuthentication]int{
	zabbixv1.ZabbixSMTPAuthenticationNone:     0,
	zabbixv1.ZabbixSMTPAuthenticationPassword: 1,
	zabbixv1.ZabbixSMTPAuthenticationOAuth:    2,
}

var eventSources = map[zabbixv1.ZabbixEventSource]int{
	"TRIGGERS": 0, "DISCOVERY": 1, "AUTOREGISTRATION": 2, "INTERNAL": 3, "SERVICE": 4,
}

var operationModes = map[zabbixv1.ZabbixOperationMode]int{"PROBLEM": 0, "RECOVERY": 1, "UPDATE": 2}

func yes(value zabbixv1.ZabbixExportBoolean) int {
	return zabbixobject.Flag(value == zabbixv1.ZabbixExportBooleanYes)
}

// desired maps the export format of a media type to the media type API. Properties that do not
// apply to the type are not sent, because Zabbix rejects them.
func desired(ctx context.Context, c *zabbixobject.Context, mediaType *zabbixv1.ZabbixMediaType) (*zabbixobject.Desired, error) {
	spec := &mediaType.Spec
	params := zabbixobject.Object{
		zabbixobject.NameProperty:        spec.Name,
		"type":                           Types[spec.Type],
		zabbixobject.StatusProperty:      zabbixobject.Flag(spec.Status == zabbixv1.ZabbixExportStatusDisabled),
		"maxsessions":                    zabbixobject.Or(spec.MaxSessions, "1"),
		"maxattempts":                    zabbixobject.Or(spec.Attempts, "3"),
		"attempt_interval":               zabbixobject.Or(spec.AttemptInterval, "10s"),
		zabbixobject.DescriptionProperty: spec.Description,
		"message_templates":              messageTemplates(spec.MessageTemplates),
	}
	secrets := zabbixobject.Object{}
	switch spec.Type {
	case zabbixv1.ZabbixMediaTypeEmail:
		if err := emailParams(ctx, c, spec, params, secrets); err != nil {
			return nil, err
		}
	case zabbixv1.ZabbixMediaTypeScript:
		params["exec_path"] = spec.ScriptName
		parameters := make([]any, 0, len(spec.Parameters))
		for _, parameter := range spec.Parameters {
			parameters = append(parameters, zabbixobject.Object{"sortorder": parameter.SortOrder, zabbixobject.ValueProperty: parameter.Value})
		}
		params["parameters"] = parameters
	case zabbixv1.ZabbixMediaTypeSMS:
		params["gsm_modem"] = spec.GSMModem
	case zabbixv1.ZabbixMediaTypeWebhook:
		params["script"] = spec.Script
		params["timeout"] = zabbixobject.Or(spec.Timeout, "30s")
		params["process_tags"] = yes(spec.ProcessTags)
		params["show_event_menu"] = yes(spec.ShowEventMenu)
		if spec.ShowEventMenu == zabbixv1.ZabbixExportBooleanYes {
			params["event_menu_url"] = spec.EventMenuURL
			params["event_menu_name"] = spec.EventMenuName
		}
		parameters := make([]any, 0, len(spec.Parameters))
		for _, parameter := range spec.Parameters {
			parameters = append(parameters, zabbixobject.Object{zabbixobject.NameProperty: parameter.Name, zabbixobject.ValueProperty: parameter.Value})
		}
		params["parameters"] = parameters
	}
	return &zabbixobject.Desired{Name: spec.Name, Params: params, Secrets: secrets}, nil
}

func emailParams(
	ctx context.Context, c *zabbixobject.Context, spec *zabbixv1.ZabbixMediaTypeSpec, params, secrets zabbixobject.Object,
) error {
	security := zabbixobject.Or(spec.SMTPSecurity, "NONE")
	authentication := zabbixobject.Or(spec.SMTPAuthentication, zabbixv1.ZabbixSMTPAuthenticationNone)
	params["provider"] = providers[zabbixobject.Or(spec.Provider, "GENERIC_SMTP")]
	params["smtp_server"] = spec.SMTPServer
	params["smtp_port"] = zabbixobject.Or(spec.SMTPPort, "25")
	params["smtp_helo"] = spec.SMTPHelo
	params["smtp_email"] = spec.SMTPEmail
	params["smtp_security"] = smtpSecurity[security]
	if security != "NONE" {
		params["smtp_verify_host"] = yes(spec.SMTPVerifyHost)
		params["smtp_verify_peer"] = yes(spec.SMTPVerifyPeer)
	}
	params["smtp_authentication"] = smtpAuthentication[authentication]
	params["message_format"] = zabbixobject.Flag(spec.MessageFormat != "TEXT")
	switch authentication {
	case zabbixv1.ZabbixSMTPAuthenticationPassword:
		params["username"] = spec.Username
		if spec.PasswordFrom != nil {
			password, err := c.SecretValue(ctx, spec.PasswordFrom)
			if err != nil {
				return err
			}
			secrets["passwd"] = password
		}
	case zabbixv1.ZabbixSMTPAuthenticationOAuth:
		params["redirection_url"] = spec.RedirectionURL
		params["client_id"] = spec.ClientID
		params["authorization_url"] = spec.AuthorizationURL
		params["token_url"] = spec.TokenURL
		if spec.ClientSecretFrom != nil {
			secret, err := c.SecretValue(ctx, spec.ClientSecretFrom)
			if err != nil {
				return err
			}
			secrets["client_secret"] = secret
		}
	}
	return nil
}

func messageTemplates(templates []zabbixv1.ZabbixMessageTemplate) []any {
	list := make([]any, 0, len(templates))
	for _, template := range templates {
		list = append(list, zabbixobject.Object{
			"eventsource": eventSources[template.EventSource],
			"recovery":    operationModes[template.OperationMode],
			"subject":     template.Subject,
			"message":     template.Message,
		})
	}
	return list
}
