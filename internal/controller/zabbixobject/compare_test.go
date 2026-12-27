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
	"slices"
	"testing"
)

func TestMatches(t *testing.T) {
	tests := []struct {
		name      string
		want, got any
		matches   bool
	}{
		{name: "numbers match their string form", want: 3, got: "3", matches: true},
		{name: "booleans match flags", want: true, got: "1", matches: true},
		{name: "different scalars", want: "a", got: "b"},
		{name: "scalar does not match object", want: "a", got: map[string]any{}},
		{name: "extra observed properties are ignored",
			want: Object{"a": 1}, got: map[string]any{"a": "1", "id": "5"}, matches: true},
		{name: "missing property matches empty value",
			want: Object{"a": ""}, got: map[string]any{}, matches: true},
		{name: "missing property does not match value", want: Object{"a": "x"}, got: map[string]any{}},
		{name: "empty object matches empty array", want: Object{}, got: []any{}, matches: true},
		{name: "arrays match in any order",
			want: []any{Object{"id": 1}, Object{"id": 2}},
			got:  []any{map[string]any{"id": "2"}, map[string]any{"id": "1"}}, matches: true},
		{name: "arrays of different length", want: []any{"a"}, got: []any{"a", "a"}},
		{name: "duplicate elements are paired once", want: []any{"a", "a"}, got: []any{"a", "b"}},
		{name: "string slices", want: []string{"b", "a"}, got: []any{"a", "b"}, matches: true},
		{name: "nil array matches empty array", want: []any{}, got: nil, matches: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Matches(tt.want, tt.got); got != tt.matches {
				t.Fatalf("Matches(%v, %v) = %v, want %v", tt.want, tt.got, got, tt.matches)
			}
		})
	}
}

func TestDiff(t *testing.T) {
	want := Object{"a": "1", "b": []any{Object{"x": 1}}, "c": "", "d": "new"}
	got := Object{"a": "1", "b": []any{map[string]any{"x": "2"}}, "d": "old", "id": "7"}
	if diff := Diff(want, got); !slices.Equal(diff, []string{"b", "d"}) {
		t.Fatalf("Diff = %v, want [b d]", diff)
	}
}
