package main

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
)

// startServer runs the whole service, with its greetings calling its own /dice.
func startServer(t *testing.T, logs io.Writer, tp trace.TracerProvider) *httptest.Server {
	t.Helper()
	srv := httptest.NewUnstartedServer(nil)
	diceURL := "http://" + srv.Listener.Addr().String() + "/dice"
	srv.Config.Handler = newHandler(slog.New(slog.NewJSONHandler(logs, nil)), tp, diceURL)
	srv.Start()
	t.Cleanup(srv.Close)
	return srv
}

func get(t *testing.T, url string, header ...string) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp, string(body)
}

func TestHandler(t *testing.T) {
	srv := startServer(t, io.Discard, noop.NewTracerProvider())
	tests := []struct {
		path string
		code int
		body string
	}{
		{"/", http.StatusOK, `Hello World\. Your lucky number is [1-6] [⚀-⚅]!`},
		{"/Ana", http.StatusOK, `Hello Ana\. Your lucky number is [1-6] [⚀-⚅]!`},
		{"/Tarc%C3%ADsio", http.StatusOK, `Hello Tarcísio\. Your lucky number is [1-6] [⚀-⚅]!`},
		{"/Ana%20Maria", http.StatusOK, `Hello Ana Maria\. Your lucky number is [1-6] [⚀-⚅]!`},
		{"/%20", http.StatusOK, `Hello World\. Your lucky number is [1-6] [⚀-⚅]!`},
		{"/%20Ana%20", http.StatusOK, `Hello Ana\. Your lucky number is [1-6] [⚀-⚅]!`},
		{"/dice", http.StatusOK, `You rolled a [1-6]!`},
		{"/resposta", http.StatusOK, `42`},
		{"/healthz", http.StatusOK, `ok \S+`},
		{"/a/b", http.StatusNotFound, `404 page not found`},
	}
	for _, tt := range tests {
		resp, body := get(t, srv.URL+tt.path)
		if resp.StatusCode != tt.code || !regexp.MustCompile("^"+tt.body+"\n$").MatchString(body) {
			t.Errorf("GET %s = %d %q, want %d %q", tt.path, resp.StatusCode, body, tt.code, tt.body)
		}
	}
}

func TestRespostaIsPlainText(t *testing.T) {
	srv := startServer(t, io.Discard, noop.NewTracerProvider())
	resp, body := get(t, srv.URL+"/resposta")
	if got := resp.Header.Get("Content-Type"); got != "text/plain; charset=utf-8" {
		t.Errorf("Content-Type = %q", got)
	}
	if body != "42\n" {
		t.Errorf("body = %q", body)
	}
}

func TestGreetingIsPlainText(t *testing.T) {
	srv := startServer(t, io.Discard, noop.NewTracerProvider())
	resp, body := get(t, srv.URL+"/%3Cb%3Ex%3C%2Fb%3E")
	if got := resp.Header.Get("Content-Type"); got != "text/plain; charset=utf-8" {
		t.Errorf("Content-Type = %q", got)
	}
	if !regexp.MustCompile(`^Hello <b>x</b>\. `).MatchString(body) {
		t.Errorf("body = %q", body)
	}
}

func TestGreetingSurvivesBrokenDice(t *testing.T) {
	answers := map[string]http.HandlerFunc{
		"error":        func(w http.ResponseWriter, _ *http.Request) { http.Error(w, "no", http.StatusInternalServerError) },
		"not JSON":     func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "You rolled a 4!") },
		"out of range": func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, `{"value":9}`) },
	}
	for name, answer := range answers {
		t.Run(name, func(t *testing.T) {
			dice := httptest.NewServer(answer)
			defer dice.Close()
			h := newHandler(slog.New(slog.NewJSONHandler(io.Discard, nil)), noop.NewTracerProvider(), dice.URL)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/Ana", nil))
			if rec.Code != http.StatusOK || rec.Body.String() != "Hello Ana!\n" {
				t.Errorf("got %d %q", rec.Code, rec.Body.String())
			}
		})
	}
}
