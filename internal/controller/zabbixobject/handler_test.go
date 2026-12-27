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
	"context"
	"errors"
	"testing"

	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixobject"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixobject/fakezabbix"
)

var testKind = zabbixobject.Kind{Method: "thing", Description: "thing", IDField: "thingid", NameField: zabbixobject.NameProperty}

// spec is the desired state of a thing, target its recorded ID and secret checksum.
type spec struct {
	name, value, secret string
}

type target struct {
	id, checksum string
}

func newHandler(server *fakezabbix.Server) *zabbixobject.Handler[spec, target] {
	return &zabbixobject.Handler[spec, target]{
		Kind:    testKind,
		API:     zabbixobject.NewAPI(server, testKind),
		Context: zabbixobject.Context{Caller: server, ChecksumKey: "token"},
		Desired: func(_ context.Context, _ *zabbixobject.Context, s spec) (*zabbixobject.Desired, error) {
			desired := &zabbixobject.Desired{
				Name:         s.name,
				Params:       zabbixobject.Object{zabbixobject.NameProperty: s.name, "value": s.value, "count": 3},
				CreateParams: zabbixobject.Object{"kind": 1},
			}
			if s.secret != "" {
				desired.Secrets = zabbixobject.Object{"password": s.secret}
			}
			return desired, nil
		},
		Name:               func(s spec) string { return s.name },
		ID:                 func(t target) string { return t.id },
		LastSecretChecksum: func(t target) string { return t.checksum },
		Observed:           func(_ target, id, checksum string) target { return target{id: id, checksum: checksum} },
	}
}

func newServer() *fakezabbix.Server {
	return fakezabbix.NewServer().Register(testKind, "password")
}

func TestHandlerEnsure(t *testing.T) {
	ctx := context.Background()
	server := newServer()
	handler := newHandler(server)
	desired := spec{name: "a", value: "x", secret: "s1"}

	created, err := handler.Ensure(ctx, desired, target{})
	if err != nil {
		t.Fatal(err)
	}
	creates := server.Calls("thing.create")
	if len(creates) != 1 || created.id == "" || created.checksum == "" {
		t.Fatalf("got creates %v and target %+v, want one create with an ID and checksum", creates, created)
	}
	params := creates[0].Params.([]any)[0].(map[string]any)
	if params["kind"] != "1" || params["password"] != "s1" || params["count"] != "3" {
		t.Fatalf("create params %v miss create-only, secret or managed properties", params)
	}
	if object := server.Objects("thing")[0]; object["password"] != nil {
		t.Fatalf("stored %v returns the write-only password", object)
	}

	if again, err := handler.Ensure(ctx, desired, created); err != nil || again != created || server.Writes() != 1 {
		t.Fatalf("unchanged Ensure returned %+v, %v with %d writes, want no write", again, err, server.Writes())
	}

	desired.value = "y"
	updated, err := handler.Ensure(ctx, desired, created)
	if err != nil {
		t.Fatal(err)
	}
	updates := server.Calls("thing.update")
	if len(updates) != 1 {
		t.Fatalf("got %d updates, want 1", len(updates))
	}
	params = updates[0].Params.([]any)[0].(map[string]any)
	if params["value"] != "y" || params["thingid"] != created.id || params["password"] != nil || params["kind"] != nil {
		t.Fatalf("update params %v, want managed properties without secrets and create-only properties", params)
	}

	desired.secret = "s2"
	rotated, err := handler.Ensure(ctx, desired, updated)
	if err != nil {
		t.Fatal(err)
	}
	updates = server.Calls("thing.update")
	if len(updates) != 2 || updates[1].Params.([]any)[0].(map[string]any)["password"] != "s2" {
		t.Fatalf("got updates %v, want the changed secret to be written", updates)
	}
	if rotated.checksum == updated.checksum {
		t.Fatal("secret checksum did not change")
	}
}

func TestHandlerEnsureAdoptsByName(t *testing.T) {
	server := newServer()
	id := server.Add("thing", zabbixobject.Object{zabbixobject.NameProperty: "a", "value": "x", "count": 3})
	handler := newHandler(server)
	got, err := handler.Ensure(context.Background(), spec{name: "a", value: "x"}, target{id: "999"})
	if err != nil {
		t.Fatal(err)
	}
	if got.id != id || server.Writes() != 0 {
		t.Fatalf("got target %+v with %d writes, want existing ID %s without writes", got, server.Writes(), id)
	}
}

func TestHandlerEnsureReportsErrors(t *testing.T) {
	server := newServer()
	server.FailWrite = errors.New("boom")
	if _, err := newHandler(server).Ensure(context.Background(), spec{name: "a"}, target{}); err == nil {
		t.Fatal("Ensure succeeded although create failed")
	}
}

func TestHandlerDelete(t *testing.T) {
	ctx := context.Background()
	server := newServer()
	id := server.Add("thing", zabbixobject.Object{zabbixobject.NameProperty: "a"})
	handler := newHandler(server)
	if err := handler.Delete(ctx, spec{name: "a"}, target{}); err != nil {
		t.Fatal(err)
	}
	if len(server.Objects("thing")) != 0 || len(server.Calls("thing.delete")) != 1 {
		t.Fatalf("thing %s was not deleted", id)
	}
	if err := handler.Delete(ctx, spec{name: "a"}, target{id: id}); err != nil || server.Writes() != 1 {
		t.Fatalf("deleting an absent thing returned %v with %d writes, want no write", err, server.Writes())
	}
}
