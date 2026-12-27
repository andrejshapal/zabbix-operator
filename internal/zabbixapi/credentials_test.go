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

package zabbixapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRequestLimitPerEndpoint(t *testing.T) {
	original := transport
	ConfigureTransport(1)
	defer func() {
		transport.CloseIdleConnections()
		transport = original
	}()
	entered := make(chan struct{}, 2)
	release := make(chan struct{})
	respond := func(w http.ResponseWriter, _ *http.Request) {
		if _, err := fmt.Fprint(w, `{"jsonrpc":"2.0","result":"7.4","id":1}`); err != nil {
			t.Error(err)
		}
	}
	blocked := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		entered <- struct{}{}
		<-release
		respond(w, req)
	}))
	defer blocked.Close()
	defer close(release)
	healthy := httptest.NewServer(http.HandlerFunc(respond))
	defer healthy.Close()
	call := func(ctx context.Context, endpoint string) error {
		api, err := NewClient(endpoint)
		if err != nil {
			return err
		}
		var result string
		return api.Call(ctx, "apiinfo.version", []any{}, &result)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- call(ctx, blocked.URL) }()
	select {
	case <-entered:
	case err := <-done:
		t.Fatalf("first request ended early: %v", err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if err := call(ctx, healthy.URL); err != nil {
		t.Fatal(err)
	}
	queued, stop := context.WithTimeout(ctx, 100*time.Millisecond)
	defer stop()
	if err := call(queued, blocked.URL); !errors.Is(err, context.DeadlineExceeded) || len(entered) != 0 {
		t.Fatalf("second client bypassed the limit or failed to cancel: %v", err)
	}
	release <- struct{}{}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
