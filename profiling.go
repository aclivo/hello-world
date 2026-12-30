package main

import (
	"net/http"
	"net/http/pprof"
)

// newProfilingHandler serves CPU and memory profiles for Alloy to collect. It
// belongs on a port of its own, never on the public one: anyone who can reach
// it can make the service do extra work.
func newProfilingHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /debug/pprof/", pprof.Index)
	mux.HandleFunc("GET /debug/pprof/profile", pprof.Profile)
	return mux
}
