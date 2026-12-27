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

package zabbixuser

import (
	"context"
	"errors"
	"strconv"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixobject"
)

// operatorUsername is the user of the operator, which is managed by the ZabbixInstance controller.
const operatorUsername = "zabbix-operator"

var kind = zabbixobject.Kind{
	Method:      "user",
	Description: "user",
	IDField:     zabbixobject.UserIDProperty,
	NameField:   "username",
	GetParams:   map[string]any{"selectUsrgrps": []string{"usrgrpid"}, "selectMedias": "extend"},
}

var severities = map[zabbixv1.ZabbixTriggerSeverity]int{
	zabbixv1.ZabbixTriggerSeverityNotClassified: 1,
	zabbixv1.ZabbixTriggerSeverityInfo:          2,
	zabbixv1.ZabbixTriggerSeverityWarning:       4,
	zabbixv1.ZabbixTriggerSeverityAverage:       8,
	zabbixv1.ZabbixTriggerSeverityHigh:          16,
	zabbixv1.ZabbixTriggerSeverityDisaster:      32,
}

// allSeverities is the severity bitmask of all severities.
const allSeverities = 63

func validate(user *zabbixv1.ZabbixUser) error {
	if user.Spec.Username == operatorUsername {
		return errors.New("the zabbix-operator user is managed by the operator")
	}
	return nil
}

func desired(ctx context.Context, c *zabbixobject.Context, user *zabbixv1.ZabbixUser) (*zabbixobject.Desired, error) {
	spec := &user.Spec
	roleID, err := c.Resolver.RoleID(ctx, spec.RoleRef.Name)
	if err != nil {
		return nil, err
	}
	groups := make([]any, 0, len(spec.UserGroupRefs))
	for _, ref := range spec.UserGroupRefs {
		id, err := c.Resolver.UserGroupID(ctx, ref.Name)
		if err != nil {
			return nil, err
		}
		groups = append(groups, zabbixobject.Object{"usrgrpid": id})
	}
	medias := make([]any, 0, len(spec.Medias))
	for _, media := range spec.Medias {
		mediaType, id, err := c.Resolver.MediaType(ctx, media.MediaTypeRef.Name)
		if err != nil {
			return nil, err
		}
		var sendTo any = media.SendTo
		if mediaType.Spec.Type != zabbixv1.ZabbixMediaTypeEmail && len(media.SendTo) > 0 {
			// Only email media accept multiple recipients.
			sendTo = media.SendTo[0]
		}
		medias = append(medias, zabbixobject.Object{
			"mediatypeid": id,
			"sendto":      sendTo,
			"active":      zabbixobject.Status(media.Status, zabbixv1.ZabbixAccessEnabled),
			"severity":    severityMask(media.Severities),
			"period":      zabbixobject.Or(media.Period, "1-7,00:00-24:00"),
		})
	}
	desired := &zabbixobject.Desired{
		Name: spec.Username,
		Params: zabbixobject.Object{
			"username":      spec.Username,
			"roleid":        roleID,
			"usrgrps":       groups,
			"medias":        medias,
			"name":          spec.Name,
			"surname":       spec.Surname,
			"url":           spec.URL,
			"autologin":     zabbixobject.Flag(spec.AutoLogin),
			"autologout":    zabbixobject.Or(spec.AutoLogout, "15m"),
			"lang":          zabbixobject.Or(spec.Lang, "default"),
			"refresh":       zabbixobject.Or(spec.Refresh, "30s"),
			"rows_per_page": strconv.Itoa(int(zabbixobject.Or(spec.RowsPerPage, 50))),
			"theme":         string(zabbixobject.Or(spec.Theme, "default")),
			"timezone":      zabbixobject.Or(spec.Timezone, "default"),
		},
	}
	if spec.PasswordFrom != nil {
		password, err := c.SecretValue(ctx, spec.PasswordFrom)
		if err != nil {
			return nil, err
		}
		desired.Secrets = zabbixobject.Object{"passwd": password}
	}
	return desired, nil
}

func severityMask(list []zabbixv1.ZabbixTriggerSeverity) int {
	if list == nil {
		return allSeverities
	}
	mask := 0
	for _, severity := range list {
		mask |= severities[severity]
	}
	return mask
}
