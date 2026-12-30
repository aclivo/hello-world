package main

import (
	"context"
	"fmt"
	"math/rand/v2"
	"net/http"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

const diceSides = 6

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

func handleDice(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	fmt.Fprintf(w, "You rolled a %d!\n", rollDice(r.Context()))
}
