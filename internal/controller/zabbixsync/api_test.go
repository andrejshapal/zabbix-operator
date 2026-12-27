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

package zabbixsync

import (
	"context"
	"encoding/json"
	"testing"
)

// recordingCaller records JSON-RPC calls and answers with a fixed JSON result.
type recordingCaller struct {
	method string
	params string
	result string
}

func (c *recordingCaller) Call(_ context.Context, method string, params, out any) error {
	encoded, err := json.Marshal(params)
	if err != nil {
		return err
	}
	c.method, c.params = method, string(encoded)
	return json.Unmarshal([]byte(c.result), out)
}

func TestJSONRPCAPI(t *testing.T) {
	const returnedIDs = `{"groupids":["7"]}`
	ctx := context.Background()
	tests := []struct {
		name       string
		kind       Kind
		call       func(API) error
		result     string
		wantMethod string
		wantParams string
	}{
		{
			name: "create sends the UUID",
			kind: TemplateGroups,
			call: func(api API) error {
				id, err := api.Create(ctx, "Linux templates", testUUID)
				if err == nil && id != "7" {
					t.Errorf("Create() = %q, want 7", id)
				}
				return err
			},
			result:     returnedIDs,
			wantMethod: "templategroup.create",
			wantParams: `[{"name":"Linux templates","uuid":"` + testUUID + `"}]`,
		},
		{
			name:       "rename does not send the UUID",
			kind:       HostGroups,
			call:       func(api API) error { return api.Rename(ctx, "7", "Linux servers") },
			result:     returnedIDs,
			wantMethod: "hostgroup.update",
			wantParams: `[{"groupid":"7","name":"Linux servers"}]`,
		},
		{
			name: "template groups are read without flags",
			kind: TemplateGroups,
			call: func(api API) error {
				group, err := api.GetByUUID(ctx, testUUID)
				if err == nil && (group == nil || group.GroupID != "7") {
					t.Errorf("GetByUUID() = %+v, want group 7", group)
				}
				return err
			},
			result:     `[{"groupid":"7","name":"Linux templates","uuid":"` + testUUID + `"}]`,
			wantMethod: "templategroup.get",
			wantParams: `{"filter":{"uuid":["` + testUUID + `"]},"output":["groupid","name","uuid"]}`,
		},
		{
			name:       "host groups are read with flags",
			kind:       HostGroups,
			call:       func(api API) error { _, err := api.Get(ctx, "7"); return err },
			result:     `[]`,
			wantMethod: "hostgroup.get",
			wantParams: `{"groupids":["7"],"output":["groupid","name","uuid","flags"]}`,
		},
		{
			name:       "delete",
			kind:       HostGroups,
			call:       func(api API) error { return api.Delete(ctx, "7") },
			result:     returnedIDs,
			wantMethod: "hostgroup.delete",
			wantParams: `["7"]`,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			caller := &recordingCaller{result: test.result}
			if err := test.call(NewAPI(caller, test.kind)); err != nil {
				t.Fatal(err)
			}
			if caller.method != test.wantMethod || caller.params != test.wantParams {
				t.Errorf("got %s %s, want %s %s", caller.method, caller.params, test.wantMethod, test.wantParams)
			}
		})
	}
}

func TestJSONRPCAPIGetRejectsAmbiguousResults(t *testing.T) {
	caller := &recordingCaller{result: `[{"groupid":"1"},{"groupid":"2"}]`}
	if _, err := NewAPI(caller, HostGroups).GetByUUID(context.Background(), testUUID); err == nil {
		t.Error("GetByUUID() returned no error for two matching groups")
	}
}
