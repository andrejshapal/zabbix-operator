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

// Package fakezabbix is an in-memory Zabbix API for tests of controllers based on zabbixobject.
package fakezabbix

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixobject"
)

// Call is a recorded API call with its parameters decoded from JSON.
type Call struct {
	Method string
	Params any
}

// Server stores the objects of registered kinds and answers their get, create, update and
// delete calls like Zabbix: scalars are returned as strings and write-only properties are not
// returned. Other methods are answered by Methods.
type Server struct {
	mu        sync.Mutex
	kinds     map[string]kind
	objects   map[string]map[string]zabbixobject.Object
	nextID    int
	calls     []Call
	Methods   map[string]func(params any) (any, error)
	FailWrite error
}

type kind struct {
	zabbixobject.Kind
	writeOnly []string
	// filterFields are the properties accepted by filter; nil accepts all.
	filterFields []string
}

// NewServer returns an empty server.
func NewServer() *Server {
	return &Server{
		kinds:   map[string]kind{},
		objects: map[string]map[string]zabbixobject.Object{},
		nextID:  100,
		Methods: map[string]func(any) (any, error){},
	}
}

// Register adds an object type. writeOnly properties are accepted but never returned.
func (s *Server) Register(k zabbixobject.Kind, writeOnly ...string) *Server {
	s.kinds[k.Method] = kind{Kind: k, writeOnly: writeOnly}
	s.objects[k.Method] = map[string]zabbixobject.Object{}
	return s
}

// FilterFields restricts the properties accepted by the filter parameter of the get method of a
// registered type, like Zabbix rejects unsupported filter properties as invalid parameters.
func (s *Server) FilterFields(method string, fields ...string) *Server {
	k := s.kinds[method]
	k.filterFields = fields
	s.kinds[method] = k
	return s
}

// Add stores an existing object and returns its ID.
func (s *Server) Add(method string, object zabbixobject.Object) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store(method, normalize(object).(map[string]any))
}

// Objects returns copies of the stored objects of a type.
func (s *Server) Objects(method string) []zabbixobject.Object {
	s.mu.Lock()
	defer s.mu.Unlock()
	objects := make([]zabbixobject.Object, 0, len(s.objects[method]))
	for _, id := range slices.Sorted(maps.Keys(s.objects[method])) {
		objects = append(objects, clone(s.objects[method][id]))
	}
	return objects
}

// Calls returns the recorded calls of a method, e.g. "role.update".
func (s *Server) Calls(method string) []Call {
	s.mu.Lock()
	defer s.mu.Unlock()
	var calls []Call
	for _, call := range s.calls {
		if call.Method == method {
			calls = append(calls, call)
		}
	}
	return calls
}

// Writes returns the number of create, update and delete calls.
func (s *Server) Writes() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	writes := 0
	for _, call := range s.calls {
		if strings.HasSuffix(call.Method, ".create") || strings.HasSuffix(call.Method, ".update") ||
			strings.HasSuffix(call.Method, ".delete") {
			writes++
		}
	}
	return writes
}

// Call implements zabbixsync.Caller.
func (s *Server) Call(_ context.Context, method string, params any, out any) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	params = normalize(params)
	s.calls = append(s.calls, Call{Method: method, Params: params})
	result, err := s.call(method, params)
	if err != nil {
		return err
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		return err
	}
	return json.Unmarshal(encoded, out)
}

func (s *Server) call(method string, params any) (any, error) {
	if handle, ok := s.Methods[method]; ok {
		return handle(params)
	}
	namespace, operation, _ := strings.Cut(method, ".")
	k, ok := s.kinds[namespace]
	if !ok {
		return nil, fmt.Errorf("unexpected method %s", method)
	}
	if operation != "get" && s.FailWrite != nil {
		return nil, s.FailWrite
	}
	switch operation {
	case "get":
		get := params.(map[string]any)
		if filter, _ := get["filter"].(map[string]any); k.filterFields != nil {
			for field := range filter {
				if !slices.Contains(k.filterFields, field) {
					return nil, fmt.Errorf("invalid parameter \"/filter\": unexpected parameter %q", field)
				}
			}
		}
		return s.get(k, get), nil
	case "create":
		var ids []string
		for _, object := range params.([]any) {
			ids = append(ids, s.store(namespace, object.(map[string]any)))
		}
		return map[string]any{k.IDField + "s": ids}, nil
	case "update":
		var ids []string
		for _, object := range params.([]any) {
			update := object.(map[string]any)
			id := zabbixobject.String(update[k.IDField])
			current, ok := s.objects[namespace][id]
			if !ok {
				return nil, fmt.Errorf("%s %s does not exist", namespace, id)
			}
			maps.Copy(current, s.readable(k, update))
			ids = append(ids, id)
		}
		return map[string]any{k.IDField + "s": ids}, nil
	case "delete":
		var ids []string
		for _, id := range params.([]any) {
			delete(s.objects[namespace], zabbixobject.String(id))
			ids = append(ids, zabbixobject.String(id))
		}
		return map[string]any{k.IDField + "s": ids}, nil
	}
	return nil, fmt.Errorf("unexpected method %s", method)
}

func (s *Server) get(k kind, params map[string]any) []zabbixobject.Object {
	ids, filterByID := params[k.IDField+"s"].([]any)
	filter, _ := params["filter"].(map[string]any)
	search, _ := params["search"].(map[string]any)
	found := []zabbixobject.Object{}
	for _, id := range slices.Sorted(maps.Keys(s.objects[k.Method])) {
		object := s.objects[k.Method][id]
		if filterByID && !slices.Contains(ids, any(id)) {
			continue
		}
		if !matchesFilter(object, filter) || !matchesSearch(object, search) {
			continue
		}
		found = append(found, clone(object))
	}
	return found
}

// matchesFilter reports whether every filtered property of object has one of the filter values,
// like the filter parameter of Zabbix get methods.
func matchesFilter(object zabbixobject.Object, filter map[string]any) bool {
	for key, want := range filter {
		values, ok := want.([]any)
		if !ok {
			values = []any{want}
		}
		if !slices.Contains(values, object[key]) {
			return false
		}
	}
	return true
}

// matchesSearch reports whether every searched property of object contains the search value,
// case-insensitively, like the search parameter of Zabbix get methods.
func matchesSearch(object zabbixobject.Object, search map[string]any) bool {
	for key, want := range search {
		if !strings.Contains(strings.ToLower(zabbixobject.String(object[key])),
			strings.ToLower(zabbixobject.String(want))) {
			return false
		}
	}
	return true
}

func (s *Server) store(method string, object map[string]any) string {
	k := s.kinds[method]
	stored := s.readable(k, object)
	id := zabbixobject.String(stored[k.IDField])
	if id == "" {
		s.nextID++
		id = strconv.Itoa(s.nextID)
	}
	stored[k.IDField] = id
	s.objects[method][id] = stored
	return id
}

func (s *Server) readable(k kind, object map[string]any) zabbixobject.Object {
	readable := clone(object)
	for _, field := range k.writeOnly {
		delete(readable, field)
	}
	return readable
}

// normalize converts values to their JSON representation with scalars as strings, as Zabbix returns them.
func normalize(value any) any {
	encoded, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	var decoded any
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		panic(err)
	}
	return stringify(decoded)
}

func stringify(value any) any {
	switch v := value.(type) {
	case map[string]any:
		for key, element := range v {
			v[key] = stringify(element)
		}
		return v
	case []any:
		for i, element := range v {
			v[i] = stringify(element)
		}
		return v
	case nil, string:
		return v
	default:
		return zabbixobject.String(v)
	}
}

func clone(object map[string]any) zabbixobject.Object {
	return zabbixobject.Object(normalize(object).(map[string]any))
}
