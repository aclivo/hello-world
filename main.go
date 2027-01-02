package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"go.opentelemetry.io/otel/trace"
)

func newMux(logger *slog.Logger, dice *diceClient) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		greet(w, r, logger, dice, "World")
	})
	mux.HandleFunc("GET /{name}", func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimSpace(r.PathValue("name"))
		if name == "" {
			name = "World"
		}
		greet(w, r, logger, dice, name)
	})
	mux.HandleFunc("GET /dice", handleDice)
	mux.HandleFunc("GET /primes", handlePrimes(&throttle{interval: primesInterval}))
	mux.HandleFunc("GET /resposta", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintln(w, 42)
	})
	health := "ok " + version()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintln(w, health)
	})
	return mux
}

func newHandler(logger *slog.Logger, tp trace.TracerProvider, diceURL string) http.Handler {
	return traceRequests(tp, logRequests(logger, newMux(logger, newDiceClient(diceURL, tp))))
}

// greet says hello with a number from the dice endpoint, or without one if that
// fails. It writes plain text explicitly, so a name containing HTML is never rendered.
func greet(w http.ResponseWriter, r *http.Request, logger *slog.Logger, dice *diceClient, name string) {
	number, err := dice.roll(r.Context())

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	if err != nil {
		logger.Warn("no lucky number", "error", err,
			"trace_id", trace.SpanContextFromContext(r.Context()).TraceID().String())
		fmt.Fprintf(w, "Hello %s!\n", name)
		return
	}
	fmt.Fprintf(w, "Hello %s. Your lucky number is %d %s!\n", name, number, diceFace(number))
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("exiting", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	tp, stopTracing, err := newTracerProvider(ctx)
	if err != nil {
		return err
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	diceURL := os.Getenv("DICE_URL")
	if diceURL == "" {
		diceURL = "http://localhost:" + port + "/dice"
	}
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           newHandler(logger, tp, diceURL),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errc := make(chan error, 2)
	go func() { errc <- srv.ListenAndServe() }()
	logger.Info("listening", "addr", srv.Addr)

	if port := os.Getenv("PPROF_PORT"); port != "" {
		profiling := &http.Server{
			Addr:              ":" + port,
			Handler:           newProfilingHandler(),
			ReadHeaderTimeout: 5 * time.Second,
		}
		defer profiling.Close()
		go func() { errc <- profiling.ListenAndServe() }()
	}

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}

	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	// Finish open requests first, then send their remaining spans.
	return errors.Join(srv.Shutdown(shutdownCtx), stopTracing(shutdownCtx))
}
