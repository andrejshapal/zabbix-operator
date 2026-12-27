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
	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
)

// Flag returns the Zabbix integer of a boolean.
func Flag(value bool) int {
	if value {
		return 1
	}
	return 0
}

// FlagOr returns the Zabbix integer of an optional boolean, or fallback when it is unset.
func FlagOr(value *bool, fallback bool) int {
	if value == nil {
		return Flag(fallback)
	}
	return Flag(*value)
}

// Access returns 1 for Enabled and 0 for Disabled, or the integer of fallback when access is unset.
func Access(access zabbixv1.ZabbixAccess, fallback zabbixv1.ZabbixAccess) int {
	if access == "" {
		access = fallback
	}
	return Flag(access == zabbixv1.ZabbixAccessEnabled)
}

// Status returns 0 for Enabled and 1 for Disabled, the convention of Zabbix status properties,
// or the integer of fallback when access is unset.
func Status(access zabbixv1.ZabbixAccess, fallback zabbixv1.ZabbixAccess) int {
	return 1 - Access(access, fallback)
}

// Or returns value, or fallback when value is empty.
func Or[T comparable](value, fallback T) T {
	var zero T
	if value == zero {
		return fallback
	}
	return value
}
