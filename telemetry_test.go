package main

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestRequestLogsAndTraces(t *testing.T) {
	tests := []struct {
		path, route string
		status      int
	}{
		{"/", "GET /{$}", http.StatusOK},
		{"/Secretname", "GET /{name}", http.StatusOK},
		{"/Secretname/b", "unmatched", http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			var logs bytes.Buffer
			spans := tracetest.NewSpanRecorder()
			tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(spans))
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			newHandler(slog.New(slog.NewJSONHandler(&logs, nil)), tp).ServeHTTP(httptest.NewRecorder(), req)

			ended := spans.Ended()
			if len(ended) != 1 || ended[0].Name() != tt.route {
				t.Fatalf("spans = %v, want one named %q", ended, tt.route)
			}
			var entry struct {
				Route   string `json:"route"`
				Status  int    `json:"status"`
				TraceID string `json:"trace_id"`
			}
			if err := json.Unmarshal(logs.Bytes(), &entry); err != nil {
				t.Fatalf("log %q: %v", logs.String(), err)
			}
			if entry.Route != tt.route || entry.Status != tt.status {
				t.Errorf("log = %+v, want route %q status %d", entry, tt.route, tt.status)
			}
			if want := ended[0].SpanContext().TraceID().String(); entry.TraceID != want {
				t.Errorf("trace_id = %q, want %q", entry.TraceID, want)
			}
			if strings.Contains(logs.String(), "Secretname") {
				t.Errorf("log leaks the name: %s", logs.String())
			}
		})
	}
}

func TestHealthChecksAreQuiet(t *testing.T) {
	var logs bytes.Buffer
	spans := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(spans))
	rec := httptest.NewRecorder()
	newHandler(slog.New(slog.NewJSONHandler(&logs, nil)), tp).
		ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK || logs.Len() != 0 || len(spans.Ended()) != 0 {
		t.Errorf("code %d, logs %q, %d spans", rec.Code, logs.String(), len(spans.Ended()))
	}
}
