// Copyright 2026. Licensed under the Apache License, Version 2.0.

package zabbixapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Deepreo/gozabbix"
	"github.com/prometheus/client_golang/prometheus"
	"sigs.k8s.io/controller-runtime/pkg/metrics"
)

const (
	methodLabel = "method"
	resultLabel = "result"
	loginMethod = "user.login"
)

var (
	requests = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "zabbix_api_requests_total", Help: "Completed Zabbix API requests.",
	}, []string{methodLabel, resultLabel})
	failures = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "zabbix_api_errors_total", Help: "Failed Zabbix API requests by reason.",
	}, []string{methodLabel, "reason"})
	duration = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name: "zabbix_api_request_duration_seconds", Help: "Zabbix API latency including pool wait and response read.",
		Buckets: append(prometheus.DefBuckets, 15, 30),
	}, []string{methodLabel, resultLabel})
	inFlight = prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "zabbix_api_requests_in_flight", Help: "Outstanding Zabbix API requests including pool wait.",
	}, []string{methodLabel})
	operations = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "zabbix_api_resource_operations_total", Help: "Zabbix resource mutations, counted once per RPC, not per object.",
	}, []string{methodLabel, resultLabel})
)

func init() {
	metrics.Registry.MustRegister(requests, failures, duration, inFlight, operations)
}

const unknownMethod = "unknown"

// gozabbix marshals method before params and provides a replayable request.
// Inspect only the envelope prefix, never the original stream.
func requestMethod(req *http.Request) string {
	if req.GetBody == nil {
		return unknownMethod
	}
	body, err := req.GetBody()
	if err != nil {
		return unknownMethod
	}
	defer func() { _ = body.Close() }()
	d := json.NewDecoder(io.LimitReader(body, 256))
	if token, err := d.Token(); err != nil || token != json.Delim('{') {
		return unknownMethod
	}
	for d.More() {
		key, err := d.Token()
		var value string
		if err != nil || d.Decode(&value) != nil {
			break
		}
		if key == methodLabel {
			return boundedMethod(value)
		}
	}
	return unknownMethod
}

func boundedMethod(method string) string {
	switch method {
	case "apiinfo.version", loginMethod, "user.logout", "token.generate",
		"configuration.import", "configuration.export",
		"usermacro.createglobal", "usermacro.updateglobal", "usermacro.deleteglobal":
		return method
	}
	resource, verb, _ := strings.Cut(method, ".")
	switch resource {
	case "action", "authentication", "host", "hostgroup", "item", "mediatype", "module",
		"proxy", "proxygroup", "role", "script", "template", "templategroup", "token",
		"trigger", "user", "usergroup", "usermacro":
		switch verb {
		case "get", "create", "update", "delete":
			return method
		}
	}
	return unknownMethod
}

type apiTransport struct{ base http.RoundTripper }

func (t apiTransport) RoundTrip(req *http.Request) (resp *http.Response, err error) {
	method := requestMethod(req)
	start := time.Now()
	active := inFlight.WithLabelValues(method)
	active.Inc()
	defer func() {
		active.Dec()
		result := "success"
		if err != nil {
			result = "error"
			failures.WithLabelValues(method, ErrorReason(err)).Inc()
		}
		requests.WithLabelValues(method, result).Inc()
		duration.WithLabelValues(method, result).Observe(time.Since(start).Seconds())
		switch _, verb, _ := strings.Cut(method, "."); verb {
		case "create", "update", "delete", "createglobal", "updateglobal", "deleteglobal", "import", "generate":
			operations.WithLabelValues(method, result).Inc()
		}
	}()

	resp, err = t.base.RoundTrip(req)
	if err != nil {
		return nil, err
	}
	defer func(body io.ReadCloser) { _ = body.Close() }(resp.Body)
	if resp.StatusCode != http.StatusOK {
		// gozabbix would include the raw body in its HTTP error.
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
		return nil, statusError(resp.StatusCode)
	}
	// Match gozabbix's default response bound.
	const limit = 64 << 20
	raw, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > limit {
		return nil, errors.New("oversized Zabbix response")
	}
	var envelope struct {
		Error *struct {
			Code    int             `json:"code"`
			Message string          `json:"message"`
			Data    json.RawMessage `json:"data"`
		} `json:"error"`
	}
	if json.Unmarshal(raw, &envelope) != nil {
		return nil, errors.New("invalid Zabbix response")
	}
	if envelope.Error != nil {
		message := sanitizeDetail(envelope.Error.Message)
		if message == "" {
			message = "request rejected"
		}
		rejection := &apiResponseError{
			cause: &gozabbix.APIError{
				Code:    envelope.Error.Code,
				Message: message,
				Data:    sanitizeDetail(rawDetail(envelope.Error.Data)),
			},
			data: envelope.Error.Data,
		}
		if method == loginMethod && envelope.Error.Code == -32602 {
			return nil, loginError{rejection}
		}
		return nil, rejection
	}
	resp.Body = io.NopCloser(bytes.NewReader(raw))
	return resp, nil
}

type statusError int

func (s statusError) Error() string { return fmt.Sprintf("Zabbix HTTP status %d", s) }

// maxDetailLen bounds server-provided text surfaced in errors, logs, and status.
const maxDetailLen = 1024

// rawDetail renders JSON-RPC error data: strings verbatim, anything else as compact JSON.
func rawDetail(data json.RawMessage) string {
	if len(data) == 0 || string(data) == "null" {
		return ""
	}
	var s string
	if json.Unmarshal(data, &s) == nil {
		return s
	}
	var buf bytes.Buffer
	if json.Compact(&buf, data) == nil {
		return buf.String()
	}
	return string(data)
}

// sanitizeDetail collapses whitespace and truncates server-provided text.
func sanitizeDetail(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > maxDetailLen {
		s = string(r[:maxDetailLen]) + "…"
	}
	return s
}

type apiResponseError struct {
	cause *gozabbix.APIError
	data  json.RawMessage // Original JSON-RPC error data.
}

func (e *apiResponseError) Error() string { return e.cause.Error() }
func (e *apiResponseError) Unwrap() error { return e.cause }

type loginError struct{ *apiResponseError }

func (e loginError) Unwrap() error { return e.apiResponseError }

// ErrorReason classifies wrapped failures without parsing server-provided text.
func ErrorReason(err error) string {
	const fallback = "ReconciliationFailed"
	if _, ok := errors.AsType[loginError](err); ok {
		return "AuthenticationFailed"
	}
	if rpc, ok := gozabbix.AsAPIError(err); ok {
		switch rpc.Code {
		case -32600, -32602: // JSON-RPC invalid request or invalid params
			return "APIValidationFailed"
		}
		return fallback
	}
	if status, ok := errors.AsType[statusError](err); ok {
		switch status {
		case http.StatusUnauthorized, http.StatusForbidden:
			return "AuthenticationFailed"
		case http.StatusTooManyRequests:
			return "RateLimited"
		case http.StatusConflict:
			return "Conflict"
		case http.StatusUnprocessableEntity:
			return "APIValidationFailed"
		case http.StatusRequestTimeout, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
			return "ConnectionFailed"
		}
		return fallback
	}
	// http.Client wraps even non-network RoundTrip errors in *url.Error.
	if wrapped, ok := errors.AsType[*url.Error](err); ok {
		err = wrapped.Err
	}
	_, network := errors.AsType[net.Error](err)
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, io.ErrUnexpectedEOF) || network {
		return "ConnectionFailed"
	}
	return fallback
}
