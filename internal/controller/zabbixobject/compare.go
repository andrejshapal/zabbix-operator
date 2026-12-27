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
	"encoding/json"
	"maps"
	"slices"
	"strconv"
)

// String returns the Zabbix API representation of a scalar decoded from JSON. Zabbix returns
// numbers as strings, but accepts both.
func String(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return v
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case int:
		return strconv.Itoa(v)
	case int32:
		return strconv.FormatInt(int64(v), 10)
	case int64:
		return strconv.FormatInt(v, 10)
	case bool:
		if v {
			return "1"
		}
		return "0"
	case json.Number:
		return v.String()
	default:
		encoded, _ := json.Marshal(v)
		return string(encoded)
	}
}

// Matches reports whether got, an object or value read from Zabbix, has every property of want.
// Objects match when each property of want matches the property of got; properties missing in
// got match empty values only, and properties only in got, such as IDs, are ignored. Arrays
// match when they have the same length and their elements can be paired in any order. Scalars
// are compared in their string representation.
func Matches(want, got any) bool {
	switch w := want.(type) {
	case nil:
		return true
	case Object:
		return matchesMap(w, got)
	case map[string]any:
		return matchesMap(w, got)
	case []Object:
		return matchesSlice(toAny(w), got)
	case []map[string]any:
		return matchesSlice(toAny(w), got)
	case []string:
		return matchesSlice(toAny(w), got)
	case []any:
		return matchesSlice(w, got)
	default:
		if _, ok := got.(map[string]any); ok {
			return false
		}
		if _, ok := got.([]any); ok {
			return false
		}
		return String(want) == String(got)
	}
}

// Diff lists the properties of want that do not match got, see Matches.
func Diff(want, got Object) []string {
	var changed []string
	for _, key := range slices.Sorted(maps.Keys(want)) {
		value, ok := got[key]
		if !ok && isEmpty(want[key]) {
			continue
		}
		if !ok || !Matches(want[key], value) {
			changed = append(changed, key)
		}
	}
	return changed
}

func toAny[E any](values []E) []any {
	converted := make([]any, len(values))
	for i, value := range values {
		converted[i] = value
	}
	return converted
}

func matchesMap(want map[string]any, got any) bool {
	var observed map[string]any
	switch g := got.(type) {
	case map[string]any:
		observed = g
	case Object:
		observed = g
	case nil, []any:
		// Zabbix returns empty objects as empty arrays.
	default:
		return false
	}
	return len(Diff(want, observed)) == 0
}

func matchesSlice(want []any, got any) bool {
	var observed []any
	switch g := got.(type) {
	case []any:
		observed = g
	case nil:
	default:
		return false
	}
	if len(want) != len(observed) {
		return false
	}
	return pair(want, observed, make([]bool, len(observed)))
}

// pair matches the elements of want to unused elements of got, backtracking on conflicts.
func pair(want, got []any, used []bool) bool {
	if len(want) == 0 {
		return true
	}
	for i := range got {
		if !used[i] && Matches(want[0], got[i]) {
			used[i] = true
			if pair(want[1:], got, used) {
				return true
			}
			used[i] = false
		}
	}
	return false
}

func isEmpty(value any) bool {
	switch v := value.(type) {
	case nil:
		return true
	case string:
		return v == ""
	case []any:
		return len(v) == 0
	case []string:
		return len(v) == 0
	case []Object:
		return len(v) == 0
	case []map[string]any:
		return len(v) == 0
	default:
		return false
	}
}
