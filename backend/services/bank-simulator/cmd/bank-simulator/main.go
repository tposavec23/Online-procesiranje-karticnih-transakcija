// Command bank-simulator simulates a bank that approves or declines sales by fixed rules: Bank 1 over H2H (ISO 8583)
// or Bank 2 over an HTTP API.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"sevenpay/backend/services/bank-simulator/internal/simulator"
)

func main() {
	if err := run(context.Background(), os.Getenv, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "bank-simulator: %v\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, getenv func(string) string, stdout io.Writer) error {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	context.AfterFunc(ctx, stop) // a second Ctrl+C ends the program at once

	port := getenv("PORT")
	if port == "" {
		return errors.New("PORT is not set")
	}
	logger := slog.New(slog.NewJSONHandler(stdout, nil))

	// BANK_PROTOCOL selects the bank this instance simulates.
	switch protocol := getenv("BANK_PROTOCOL"); protocol {
	case "h2h":
		return runH2H(ctx, logger, port)
	case "http":
		return runHTTP(ctx, logger, port)
	case "":
		return errors.New("BANK_PROTOCOL is not set")
	default:
		return fmt.Errorf("unknown BANK_PROTOCOL %q", protocol)
	}
}

// runH2H simulates Bank 1 until ctx is done.
func runH2H(ctx context.Context, logger *slog.Logger, port string) error {
	srv, err := simulator.NewH2HServer(logger)
	if err != nil {
		return err
	}
	if err := srv.Start(":" + port); err != nil {
		return fmt.Errorf("listen on port %s: %w", port, err)
	}
	logger.Info("bank simulator listening", "addr", srv.Addr, "bank_protocol", "h2h")

	<-ctx.Done()
	logger.Info("bank simulator shutting down")
	srv.Close()

	return nil
}

// runHTTP simulates Bank 2 until ctx is done.
func runHTTP(ctx context.Context, logger *slog.Logger, port string) error {
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           simulator.NewHTTPHandler(logger),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	listenErr := make(chan error, 1)
	go func() { listenErr <- srv.ListenAndServe() }()
	logger.Info("bank simulator listening", "addr", srv.Addr, "bank_protocol", "http")

	select {
	case err := <-listenErr:
		return fmt.Errorf("listen on %s: %w", srv.Addr, err)
	case <-ctx.Done():
	}
	logger.Info("bank simulator shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shut down http server: %w", err)
	}

	return nil
}
