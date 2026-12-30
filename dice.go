package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

const diceSides = 6

// diceFace returns the die symbol for a value from 1 to diceSides.
func diceFace(value int) string { return string(rune('⚀' + value - 1)) }

type diceResult struct {
	Value int `json:"result"`
}

// rollDice returns a number from 1 to diceSides, recorded in a span of its own.
func rollDice(ctx context.Context) int {
	tracer := trace.SpanFromContext(ctx).TracerProvider().Tracer("github.com/aclivo/hello-world")
	_, span := tracer.Start(ctx, "roll dice")
	defer span.End()

	value := rand.IntN(diceSides) + 1
	span.SetAttributes(
		attribute.Int("dice.sides", diceSides),
		attribute.Int("dice.value", value),
	)
	return value
}

// handleDice answers with a sentence, or with JSON when the client asks for it.
func handleDice(w http.ResponseWriter, r *http.Request) {
	value := rollDice(r.Context())
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Vary", "Accept")
	if r.Header.Get("Accept") == "application/json" {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(diceResult{Value: value})
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintf(w, "You rolled a %d!\n", value)
}

// diceClient rolls the dice over HTTP, passing the current trace along.
type diceClient struct {
	url  string
	http *http.Client
}

func newDiceClient(url string, tp trace.TracerProvider) *diceClient {
	return &diceClient{url: url, http: &http.Client{
		Timeout: 2 * time.Second,
		Transport: otelhttp.NewTransport(http.DefaultTransport,
			otelhttp.WithTracerProvider(tp),
			otelhttp.WithPropagators(propagator),
			otelhttp.WithSpanNameFormatter(func(_ string, r *http.Request) string {
				return "call " + r.Method + " " + r.URL.Path
			}),
		),
	}}
}

func (c *diceClient) roll(ctx context.Context) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("dice answered %s", resp.Status)
	}
	var result diceResult
	if err := json.NewDecoder(http.MaxBytesReader(nil, resp.Body, 1024)).Decode(&result); err != nil {
		return 0, fmt.Errorf("reading dice answer: %w", err)
	}
	if result.Value < 1 || result.Value > diceSides {
		return 0, fmt.Errorf("dice answered %d", result.Value)
	}
	return result.Value, nil
}
