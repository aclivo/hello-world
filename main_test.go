package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandler(t *testing.T) {
	tests := []struct {
		path string
		code int
		body string
	}{
		{"/", http.StatusOK, "Hello, World!\n"},
		{"/healthz", http.StatusOK, "ok\n"},
		{"/Ana", http.StatusOK, "Hello, Ana!\n"},
		{"/Tarc%C3%ADsio", http.StatusOK, "Hello, Tarcísio!\n"},
		{"/Ana%20Maria", http.StatusOK, "Hello, Ana Maria!\n"},
		{"/a/b", http.StatusNotFound, "404 page not found\n"},
	}
	for _, tt := range tests {
		rec := httptest.NewRecorder()
		newHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tt.path, nil))
		if rec.Code != tt.code || rec.Body.String() != tt.body {
			t.Errorf("GET %s = %d %q, want %d %q", tt.path, rec.Code, rec.Body.String(), tt.code, tt.body)
		}
	}
}

func TestGreetingIsPlainText(t *testing.T) {
	rec := httptest.NewRecorder()
	newHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/%3Cb%3Ex%3C%2Fb%3E", nil))
	if got := rec.Header().Get("Content-Type"); got != "text/plain; charset=utf-8" {
		t.Errorf("Content-Type = %q", got)
	}
	if got := rec.Body.String(); got != "Hello, <b>x</b>!\n" {
		t.Errorf("body = %q", got)
	}
}
