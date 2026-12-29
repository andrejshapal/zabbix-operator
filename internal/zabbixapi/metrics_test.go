// Copyright 2026. Licensed under the Apache License, Version 2.0.

package zabbixapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Deepreo/gozabbix"
	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"sigs.k8s.io/controller-runtime/pkg/metrics"
)

func TestErrorReason(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want string
	}{
		{statusError(403), "AuthenticationFailed"},
		{statusError(409), "Conflict"},
		{statusError(429), "RateLimited"},
		{context.DeadlineExceeded, "ConnectionFailed"},
		{&gozabbix.APIError{Code: -32602}, "APIValidationFailed"},
		{&gozabbix.APIError{Code: -32500, Message: "invalid params"}, "ReconciliationFailed"},
		{errors.New("invalid params -32602"), "ReconciliationFailed"},
	} {
		if got := ErrorReason(fmt.Errorf("wrapped: %w", tc.err)); got != tc.want {
			t.Errorf("%v: got %s, want %s", tc.err, got, tc.want)
		}
	}
}

func metricValue(t *testing.T, m prometheus.Metric) float64 {
	t.Helper()
	var value dto.Metric
	if err := m.Write(&value); err != nil {
		t.Fatal(err)
	}
	return value.GetCounter().GetValue() + value.GetGauge().GetValue() +
		float64(value.GetHistogram().GetSampleCount())
}

func TestAPIMetrics(t *testing.T) {
	const mutation = "host.update"
	const private = "private-marker"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "" {
			if metricValue(t, inFlight.WithLabelValues(loginMethod)) != 1 {
				t.Error("login not in flight")
			}
			_, _ = fmt.Fprint(w, `{"result":"session"}`)
		} else {
			_, _ = fmt.Fprint(w, `{"error":{"code":-32602,"message":"private-marker","data":"private-marker"}}`)
		}
	}))
	defer server.Close()
	api, err := NewClient(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range []prometheus.Metric{
		requests.WithLabelValues(loginMethod, "success"),
		requests.WithLabelValues(mutation, "error"),
		failures.WithLabelValues(mutation, "APIValidationFailed"),
		operations.WithLabelValues(mutation, "error"),
		duration.WithLabelValues(mutation, "error").(prometheus.Metric),
		requests.WithLabelValues(unknownMethod, "error"),
	} {
		before := metricValue(t, m)
		t.Cleanup(func() {
			if delta := metricValue(t, m) - before; delta != 1 {
				t.Errorf("%s changed by %v, want 1", m.Desc(), delta)
			}
		})
	}
	if _, err := api.User().Login(t.Context(), "admin", private); err != nil {
		t.Fatal(err)
	}
	for _, method := range []string{mutation, private + ".get"} {
		err := api.Call(t.Context(), method, map[string]string{"name": private}, nil)
		if rpc, ok := gozabbix.AsAPIError(err); !ok || rpc.Code != -32602 || rpc.Data != private {
			t.Fatal("expected typed API error with Zabbix reason")
		}
	}
	if metricValue(t, inFlight.WithLabelValues(loginMethod)) != 0 {
		t.Error("login still in flight")
	}
	families, err := metrics.Registry.Gather()
	if err != nil {
		t.Fatal(err)
	}
	for _, family := range families {
		if strings.Contains(family.String(), private) {
			t.Error("private data in registry")
		}
	}
}

func TestHTTPErrorRedaction(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "sensitive content", http.StatusTooManyRequests)
	}))
	defer server.Close()
	api, err := NewClient(server.URL)
	if err != nil {
		t.Fatal(err)
	}

	err = api.Call(t.Context(), "host.get", nil, nil)
	if ErrorReason(err) != "RateLimited" || strings.Contains(err.Error(), "sensitive") {
		t.Error("expected redacted rate limit error")
	}
}

func TestAPIErrorIncludesZabbixReason(t *testing.T) {
	for _, tc := range []struct {
		name string
		data string
		want string
	}{
		{name: "string", data: `"Role with name \"Test role\" already exists."`, want: `Invalid params. (Role with name "Test role" already exists.)`},
		{name: "object", data: `{"rejected": "x"}`, want: `Invalid params. ({"rejected":"x"})`},
		{name: "null", data: `null`, want: "Invalid params."},
		{name: "absent", want: "Invalid params."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				response := `{"error":{"code":-32602,"message":"Invalid params."`
				if tc.data != "" {
					response += `,"data":` + tc.data
				}
				_, _ = fmt.Fprint(w, response+`}}`)
			}))
			defer server.Close()
			api, err := NewClient(server.URL)
			if err != nil {
				t.Fatal(err)
			}
			_, err = api.User().Login(t.Context(), "admin", "test-password")
			detail, ok := errors.AsType[*apiResponseError](err)
			if !ok || string(detail.data) != tc.data {
				t.Fatal("expected the original JSON-RPC error data")
			}
			if ErrorReason(err) != "AuthenticationFailed" || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected error containing %q, got %v", tc.want, err)
			}
			if strings.Contains(err.Error(), "test-password") {
				t.Fatal("password leaked into error")
			}
		})
	}
}

func TestAPIErrorFallbackAndTruncation(t *testing.T) {
	long := strings.Repeat("a", maxDetailLen+50)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprintf(w, `{"error":{"code":-32500,"data":"line1\nline2 %s"}}`, long)
	}))
	defer server.Close()
	api, err := NewClient(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	err = api.Call(t.Context(), "role.create", nil, nil)
	msg := err.Error()
	if !strings.Contains(msg, "request rejected (line1 line2 ") || strings.Contains(msg, "\n") ||
		strings.Contains(msg, long) || !strings.Contains(msg, "…") {
		t.Fatalf("unexpected error %q", msg)
	}
}
