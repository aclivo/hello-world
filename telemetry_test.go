package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"testing"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

// syncBuffer collects logs written by several requests at once.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// record requests path from a fresh server and returns its spans, by name, and logs.
func record(t *testing.T, path string, header ...string) (map[string]sdktrace.ReadOnlySpan, string) {
	t.Helper()
	logs := &syncBuffer{}
	recorder := tracetest.NewSpanRecorder()
	srv := startServer(t, logs, sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder)))
	get(t, srv.URL+path, header...)
	srv.Close() // waits until every request has finished

	spans := map[string]sdktrace.ReadOnlySpan{}
	for _, s := range recorder.Ended() {
		spans[s.Name()] = s
	}
	if len(spans) != len(recorder.Ended()) {
		t.Fatalf("repeated span names in %v", recorder.Ended())
	}
	return spans, logs.String()
}

func TestGreetingAndDiceShareOneTrace(t *testing.T) {
	spans, logs := record(t, "/Secretname")
	chain := []string{"GET /{name}", "call GET /dice", "GET /dice", "roll dice"}
	if len(spans) != len(chain) {
		t.Fatalf("got %d spans, want %v", len(spans), chain)
	}
	for i, name := range chain {
		span := spans[name]
		if span == nil {
			t.Fatalf("no span %q", name)
		}
		if i == 0 {
			if span.Parent().IsValid() {
				t.Errorf("%q has a parent", name)
			}
			continue
		}
		parent := spans[chain[i-1]].SpanContext()
		if span.Parent().SpanID() != parent.SpanID() || span.SpanContext().TraceID() != parent.TraceID() {
			t.Errorf("%q is not a child of %q", name, chain[i-1])
		}
	}

	// Logs are public: one line per request, on the same trace, without the name.
	lines := strings.Split(strings.TrimSpace(logs), "\n")
	if len(lines) != 2 {
		t.Fatalf("logs = %q, want 2 lines", logs)
	}
	for _, line := range lines {
		var entry struct {
			Status  int    `json:"status"`
			TraceID string `json:"trace_id"`
		}
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatal(err)
		}
		if want := spans[chain[0]].SpanContext().TraceID().String(); entry.Status != http.StatusOK || entry.TraceID != want {
			t.Errorf("log = %+v, want status 200 and trace %s", entry, want)
		}
	}
	if strings.Contains(logs, "Secretname") {
		t.Errorf("logs leak the name: %s", logs)
	}
}

func TestPublicCallersCannotChooseTheTrace(t *testing.T) {
	const theirs = "0af7651916cd43dd8448eb211c80319c"
	unsampled := "00-" + theirs + "-b7ad6b7169203331-00"

	spans, _ := record(t, "/dice", "Traceparent", unsampled, "X-Forwarded-Host", "hw.arqdevops.com")
	span := spans["GET /dice"]
	if span == nil {
		t.Fatal("a public caller turned tracing off")
	}
	if span.SpanContext().TraceID().String() == theirs || span.Parent().IsValid() {
		t.Error("a public caller chose the trace")
	}
}

func TestUnmatchedPathIsLoggedWithoutThePath(t *testing.T) {
	spans, logs := record(t, "/Secretname/b")
	if spans["unmatched"] == nil || !strings.Contains(logs, `"status":404`) || strings.Contains(logs, "Secretname") {
		t.Errorf("spans %v, logs %s", spans, logs)
	}
}

func TestHealthChecksAreQuiet(t *testing.T) {
	spans, logs := record(t, "/healthz")
	if len(spans) != 0 || logs != "" {
		t.Errorf("%d spans, logs %q", len(spans), logs)
	}
}
