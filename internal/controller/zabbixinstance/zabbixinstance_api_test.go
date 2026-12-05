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

package zabbixinstance

import (
	"context"
	"errors"
	"testing"
)

type fakeZabbixAPICaller struct {
	method string
	params any
	err    error
}

func (f *fakeZabbixAPICaller) Call(_ context.Context, method string, params, out any) error {
	f.method = method
	f.params = params
	if f.err != nil {
		return f.err
	}
	version, ok := out.(*string)
	if !ok {
		return errors.New("unexpected API response type")
	}
	*version = "7.4.0"
	return nil
}

func TestCheckZabbixAPIReady(t *testing.T) {
	api := &fakeZabbixAPICaller{}
	version, err := checkZabbixAPIReady(context.Background(), api)
	if err != nil {
		t.Fatalf("checkZabbixAPIReady returned an error: %v", err)
	}
	if version != "7.4.0" {
		t.Errorf("got version %q, want %q", version, "7.4.0")
	}
	if api.method != "apiinfo.version" {
		t.Errorf("called method %q, want apiinfo.version", api.method)
	}
}

func TestCheckZabbixAPIReadyReturnsAPIError(t *testing.T) {
	wantErr := errors.New("Unable to select configuration")
	api := &fakeZabbixAPICaller{err: wantErr}
	_, err := checkZabbixAPIReady(context.Background(), api)
	if !errors.Is(err, wantErr) {
		t.Fatalf("got error %v, want wrapped error %v", err, wantErr)
	}
}
