package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"go.opentelemetry.io/otel/trace/noop"
)

func TestCountPrimes(t *testing.T) {
	for below, want := range map[int]int{0: 0, 2: 0, 3: 1, 10: 4, 100: 25, 10_000: 1229} {
		if got := countPrimes(below); got != want {
			t.Errorf("countPrimes(%d) = %d, want %d", below, got, want)
		}
	}
}

func TestThrottle(t *testing.T) {
	limit := &throttle{interval: time.Second}
	start := time.Now()
	for _, tt := range []struct {
		after time.Duration
		want  bool
	}{{0, true}, {0, false}, {999 * time.Millisecond, false}, {time.Second, true}, {1500 * time.Millisecond, false}} {
		if got := limit.allow(start.Add(tt.after)); got != tt.want {
			t.Errorf("after %v: allow = %v, want %v", tt.after, got, tt.want)
		}
	}
}

func TestPrimesIsRateLimited(t *testing.T) {
	h := handlePrimes(&throttle{interval: time.Hour})
	for i, want := range []int{http.StatusOK, http.StatusTooManyRequests} {
		rec := httptest.NewRecorder()
		h(rec, httptest.NewRequest(http.MethodGet, "/primes", nil))
		if rec.Code != want {
			t.Errorf("request %d = %d, want %d", i+1, rec.Code, want)
		}
	}
}

func TestProfilesAreNotPublic(t *testing.T) {
	srv := startServer(t, io.Discard, noop.NewTracerProvider())
	for _, path := range []string{"/debug/pprof/", "/debug/pprof/heap", "/debug/pprof/profile"} {
		if resp, _ := get(t, srv.URL+path); resp.StatusCode != http.StatusNotFound {
			t.Errorf("GET %s on the public port = %d, want 404", path, resp.StatusCode)
		}
	}

	profiling := httptest.NewServer(newProfilingHandler())
	defer profiling.Close()
	if resp, _ := get(t, profiling.URL+"/debug/pprof/allocs"); resp.StatusCode != http.StatusOK {
		t.Errorf("allocs on the profiling port = %d, want 200", resp.StatusCode)
	}
}
