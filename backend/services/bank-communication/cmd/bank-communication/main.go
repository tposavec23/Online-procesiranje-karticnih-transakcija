// Command bank-communication receives authorization requests over HTTP and forwards them to a bank.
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
	_ "time/tzdata" // Europe/Zagreb must be available in a container without a time zone database

	"sevenpay/backend/services/bank-communication/internal/h2hclient"
	"sevenpay/backend/services/bank-communication/internal/httpclient"
	"sevenpay/backend/services/bank-communication/internal/server"
)

type config struct {
	port         string
	bankProtocol string
	bankAddr     string
	tid          string
	mid          string
}

func main() {
	if err := run(context.Background(), os.Getenv, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "bank-communication: %v\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, getenv func(string) string, stdout io.Writer) error {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := loadConfig(getenv)
	if err != nil {
		return err
	}
	logger := slog.New(slog.NewJSONHandler(stdout, nil))
	location, err := time.LoadLocation("Europe/Zagreb")
	if err != nil {
		return fmt.Errorf("load time zone: %w", err)
	}

	// BANK_PROTOCOL selects the bank this instance talks to: h2h for Bank 1, http for Bank 2.
	var authorizer server.Authorizer
	switch cfg.bankProtocol {
	case "h2h":
		client, err := h2hclient.New(cfg.bankAddr, cfg.tid, cfg.mid, location, logger)
		if err != nil {
			return fmt.Errorf("create h2h client: %w", err)
		}
		defer client.Close()
		authorizer = client
	case "http":
		client, err := httpclient.New(cfg.bankAddr)
		if err != nil {
			return fmt.Errorf("create http client: %w", err)
		}
		authorizer = client
	default:
		return fmt.Errorf("unknown BANK_PROTOCOL %q", cfg.bankProtocol)
	}

	srv := &http.Server{
		Addr:              ":" + cfg.port,
		Handler:           server.New(logger, authorizer),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second, // longer than the 5 s deadline of a bank call
		IdleTimeout:       60 * time.Second,
	}
	listenErr := make(chan error, 1)
	go func() { listenErr <- srv.ListenAndServe() }()
	logger.Info("bank communication listening", "addr", srv.Addr, "bank_protocol", cfg.bankProtocol, "bank_addr", cfg.bankAddr)

	select {
	case err := <-listenErr:
		return fmt.Errorf("listen on %s: %w", srv.Addr, err)
	case <-ctx.Done():
	}
	stop()
	logger.Info("bank communication shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shut down http server: %w", err)
	}

	return nil
}

func loadConfig(getenv func(string) string) (config, error) {
	cfg := config{
		port:         getenv("PORT"),
		bankProtocol: getenv("BANK_PROTOCOL"),
		bankAddr:     getenv("BANK_ADDR"),
		tid:          getenv("BANK_TID"),
		mid:          getenv("BANK_MID"),
	}
	switch {
	case cfg.port == "":
		return config{}, errors.New("PORT is not set")
	case cfg.bankProtocol == "":
		return config{}, errors.New("BANK_PROTOCOL is not set")
	case cfg.bankAddr == "":
		return config{}, errors.New("BANK_ADDR is not set")
	case cfg.bankProtocol == "h2h" && cfg.tid == "":
		return config{}, errors.New("BANK_TID is not set")
	case cfg.bankProtocol == "h2h" && cfg.mid == "":
		return config{}, errors.New("BANK_MID is not set")
	}

	return cfg, nil
}
