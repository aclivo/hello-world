package main

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

const (
	primesBelow    = 500_000
	primesInterval = time.Second
)

// throttle allows one event per interval and drops the others.
type throttle struct {
	interval time.Duration
	mu       sync.Mutex
	next     time.Time
}

func (t *throttle) allow(now time.Time) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if now.Before(t.next) {
		return false
	}
	t.next = now.Add(t.interval)
	return true
}

// handlePrimes burns CPU on purpose, to have something to see in a profile.
// The page is public, so the work is fixed and its rate is limited for everyone.
func handlePrimes(limit *throttle) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if !limit.allow(time.Now()) {
			w.Header().Set("Retry-After", "1")
			http.Error(w, "Busy counting. Try again in a second.", http.StatusTooManyRequests)
			return
		}
		tracer := trace.SpanFromContext(r.Context()).TracerProvider().Tracer("github.com/aclivo/hello-world")
		_, span := tracer.Start(r.Context(), "count primes")
		count := countPrimes(primesBelow)
		span.SetAttributes(attribute.Int("primes.below", primesBelow), attribute.Int("primes.count", count))
		span.End()

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintf(w, "There are %d primes below %d.\n", count, primesBelow)
	}
}

// countPrimes is slow by design: a sieve would leave nothing to profile.
func countPrimes(below int) int {
	count := 0
	for n := 2; n < below; n++ {
		if isPrime(n) {
			count++
		}
	}
	return count
}

func isPrime(n int) bool {
	if n%2 == 0 {
		return n == 2
	}
	for d := 3; d*d <= n; d += 2 {
		if n%d == 0 {
			return false
		}
	}
	return n > 1
}
