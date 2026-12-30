package main

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestDiceRollIsTraced(t *testing.T) {
	spans := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(spans))
	rec := httptest.NewRecorder()
	newHandler(slog.New(slog.NewJSONHandler(io.Discard, nil)), tp, "").
		ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/dice", nil))

	ended := spans.Ended() // the roll ends before the request
	if len(ended) != 2 || ended[0].Name() != "roll dice" || ended[1].Name() != "GET /dice" {
		t.Fatalf("spans = %v, want the roll and the request", ended)
	}
	if ended[0].Parent().SpanID() != ended[1].SpanContext().SpanID() {
		t.Error("the roll is not a child of the request")
	}
	var value int64
	for _, a := range ended[0].Attributes() {
		if a.Key == "dice.value" {
			value = a.Value.AsInt64()
		}
	}
	if want := fmt.Sprintf("You rolled a %d!\n", value); rec.Body.String() != want {
		t.Errorf("body = %q, trace says %q", rec.Body.String(), want)
	}
}

func TestDiceRollsEverySide(t *testing.T) {
	seen := map[int]bool{}
	for range 1000 {
		seen[rollDice(t.Context())] = true
	}
	for side := 1; side <= diceSides; side++ {
		if !seen[side] {
			t.Errorf("never rolled %d", side)
		}
		delete(seen, side)
	}
	if len(seen) != 0 {
		t.Errorf("rolled values outside 1-%d: %v", diceSides, seen)
	}
}

func TestDiceFace(t *testing.T) {
	for i, want := range []string{"⚀", "⚁", "⚂", "⚃", "⚄", "⚅"} {
		if got := diceFace(i + 1); got != want {
			t.Errorf("diceFace(%d) = %q, want %q", i+1, got, want)
		}
	}
}
