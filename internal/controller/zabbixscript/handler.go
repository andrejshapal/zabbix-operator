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

package zabbixscript

import (
	"context"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixobject"
)

var kind = zabbixobject.Kind{
	Method:      "script",
	Description: "script",
	IDField:     "scriptid",
	NameField:   zabbixobject.NameProperty,
}

var types = map[zabbixv1.ZabbixScriptType]int{
	zabbixv1.ZabbixScriptTypeScript:  0,
	zabbixv1.ZabbixScriptTypeIPMI:    1,
	zabbixv1.ZabbixScriptTypeSSH:     2,
	zabbixv1.ZabbixScriptTypeTelnet:  3,
	zabbixv1.ZabbixScriptTypeWebhook: 5,
	zabbixv1.ZabbixScriptTypeURL:     6,
}

var scopes = map[zabbixv1.ZabbixScriptScope]int{
	zabbixv1.ZabbixScriptScopeActionOperation:   1,
	zabbixv1.ZabbixScriptScopeManualHostAction:  2,
	zabbixv1.ZabbixScriptScopeManualEventAction: 4,
}

var executeOn = map[zabbixv1.ZabbixScriptExecuteOn]int{"Agent": 0, "Server": 1, "ServerOrProxy": 2}

// desired returns the desired script. Properties that do not apply to the type and scope are
// not sent, because Zabbix rejects them.
func desired(ctx context.Context, c *zabbixobject.Context, script *zabbixv1.ZabbixScript) (*zabbixobject.Desired, error) {
	spec := &script.Spec
	params := zabbixobject.Object{
		zabbixobject.NameProperty:        spec.Name,
		"type":                           types[spec.Type],
		"scope":                          scopes[spec.Scope],
		"groupid":                        "0",
		zabbixobject.DescriptionProperty: spec.Description,
	}
	if spec.HostGroupRef != nil {
		id, err := c.Resolver.HostGroupID(ctx, spec.HostGroupRef.Name)
		if err != nil {
			return nil, err
		}
		params["groupid"] = id
	}
	if spec.Scope != zabbixv1.ZabbixScriptScopeActionOperation {
		if err := manualParams(ctx, c, spec, params); err != nil {
			return nil, err
		}
	}
	secrets := zabbixobject.Object{}
	switch spec.Type {
	case zabbixv1.ZabbixScriptTypeURL:
		params["url"] = spec.URL
		params["new_window"] = zabbixobject.FlagOr(spec.NewWindow, true)
	case zabbixv1.ZabbixScriptTypeScript:
		params["command"] = spec.Command
		params["execute_on"] = executeOn[zabbixobject.Or(spec.ExecuteOn, "ServerOrProxy")]
	case zabbixv1.ZabbixScriptTypeWebhook:
		params["command"] = spec.Command
		params["timeout"] = zabbixobject.Or(spec.Timeout, "30s")
		parameters := make([]any, 0, len(spec.Parameters))
		for _, parameter := range spec.Parameters {
			parameters = append(parameters, zabbixobject.Object{zabbixobject.NameProperty: parameter.Name, zabbixobject.ValueProperty: parameter.Value})
		}
		params["parameters"] = parameters
	case zabbixv1.ZabbixScriptTypeSSH, zabbixv1.ZabbixScriptTypeTelnet:
		params["command"] = spec.Command
		params["username"] = spec.Username
		params["port"] = spec.Port
		publicKey := spec.Type == zabbixv1.ZabbixScriptTypeSSH && spec.AuthType == zabbixv1.ZabbixScriptAuthPublicKey
		if spec.Type == zabbixv1.ZabbixScriptTypeSSH {
			params["authtype"] = zabbixobject.Flag(publicKey)
		}
		if publicKey {
			params["publickey"] = spec.PublicKey
			params["privatekey"] = spec.PrivateKey
		} else if spec.PasswordFrom != nil {
			password, err := c.SecretValue(ctx, spec.PasswordFrom)
			if err != nil {
				return nil, err
			}
			secrets["password"] = password
		}
	default:
		params["command"] = spec.Command
	}
	return &zabbixobject.Desired{Name: spec.Name, Params: params, Secrets: secrets}, nil
}

func manualParams(ctx context.Context, c *zabbixobject.Context, spec *zabbixv1.ZabbixScriptSpec, params zabbixobject.Object) error {
	params["menu_path"] = spec.MenuPath
	params["usrgrpid"] = "0"
	if spec.UserGroupRef != nil {
		id, err := c.Resolver.UserGroupID(ctx, spec.UserGroupRef.Name)
		if err != nil {
			return err
		}
		params["usrgrpid"] = id
	}
	params["host_access"] = 2
	if spec.HostAccess == "Write" {
		params["host_access"] = 3
	}
	params["confirmation"] = spec.Confirmation
	params["manualinput"] = zabbixobject.Flag(spec.ManualInput != nil)
	if input := spec.ManualInput; input != nil {
		params["manualinput_prompt"] = input.Prompt
		params["manualinput_validator"] = input.Validator
		list := input.ValidatorType == "List"
		params["manualinput_validator_type"] = zabbixobject.Flag(list)
		if !list {
			params["manualinput_default_value"] = input.DefaultValue
		}
	}
	return nil
}
