// Command transaction charges cards for the merchants' sales and keeps the transactions.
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

	"github.com/jackc/pgx/v5/pgxpool"

	"sevenpay/backend/libs/auth"
	"sevenpay/backend/services/transaction/internal/bank"
	"sevenpay/backend/services/transaction/internal/catalogue"
	"sevenpay/backend/services/transaction/internal/postgres"
	"sevenpay/backend/services/transaction/internal/server"
	"sevenpay/backend/services/transaction/internal/transaction"
)

type config struct {
	port                  string
	databaseURL           string
	jwtSecret             string
	bankCommunication1URL string
	bankCommunication2URL string
	catalogueURL          string
	internalAPISecret     string
}

func main() {
	if err := run(context.Background(), os.Getenv, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "transaction: %v\n", err)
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
	tokens, err := auth.New(cfg.jwtSecret)
	if err != nil {
		return fmt.Errorf("JWT_SECRET: %w", err)
	}
	bank1, err := bank.New(cfg.bankCommunication1URL)
	if err != nil {
		return fmt.Errorf("BANK_COMMUNICATION_1_URL: %w", err)
	}
	bank2, err := bank.New(cfg.bankCommunication2URL)
	if err != nil {
		return fmt.Errorf("BANK_COMMUNICATION_2_URL: %w", err)
	}
	catalogueClient, err := catalogue.New(cfg.catalogueURL, cfg.internalAPISecret)
	if err != nil {
		return fmt.Errorf("CATALOGUE_URL: %w", err)
	}
	logger := slog.New(slog.NewJSONHandler(stdout, nil))

	pool, err := pgxpool.New(ctx, cfg.databaseURL)
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("ping database: %w", err)
	}

	// A new bank needs only its client above and a line here.
	banks := []transaction.BankRoute{
		{Bank: "bank1", Prefixes: []string{"3", "4"}, Authorizer: bank1},
		{Bank: "bank2", Prefixes: []string{"5"}, Authorizer: bank2},
	}
	transactions := transaction.NewServiceWithStockUpdater(postgres.NewTransactionRepository(pool), banks, logger, catalogueClient)
	srv := &http.Server{
		Addr:              ":" + cfg.port,
		Handler:           server.New(logger, tokens, transactions),
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelError),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      20 * time.Second, // a charge takes up to 17 s including stock update
		IdleTimeout:       60 * time.Second,
	}
	listenErr := make(chan error, 1)
	go func() { listenErr <- srv.ListenAndServe() }()
	logger.Info("transaction listening", "addr", srv.Addr)

	select {
	case err := <-listenErr:
		return fmt.Errorf("listen on %s: %w", srv.Addr, err)
	case <-ctx.Done():
	}
	stop()
	logger.Info("transaction shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second) // a started charge takes up to 17 s including stock update
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shut down http server: %w", err)
	}

	return nil
}

func loadConfig(getenv func(string) string) (config, error) {
	cfg := config{
		port:                  getenv("PORT"),
		databaseURL:           getenv("DATABASE_URL"),
		jwtSecret:             getenv("JWT_SECRET"),
		bankCommunication1URL: getenv("BANK_COMMUNICATION_1_URL"),
		bankCommunication2URL: getenv("BANK_COMMUNICATION_2_URL"),
		catalogueURL:          getenv("CATALOGUE_URL"),
		internalAPISecret:     getenv("INTERNAL_API_SECRET"),
	}
	switch {
	case cfg.port == "":
		return config{}, errors.New("PORT is not set")
	case cfg.databaseURL == "":
		return config{}, errors.New("DATABASE_URL is not set")
	case cfg.jwtSecret == "":
		return config{}, errors.New("JWT_SECRET is not set")
	case cfg.bankCommunication1URL == "":
		return config{}, errors.New("BANK_COMMUNICATION_1_URL is not set")
	case cfg.bankCommunication2URL == "":
		return config{}, errors.New("BANK_COMMUNICATION_2_URL is not set")
	case cfg.catalogueURL == "":
		return config{}, errors.New("CATALOGUE_URL is not set")
	case cfg.internalAPISecret == "":
		return config{}, errors.New("INTERNAL_API_SECRET is not set")
	}

	return cfg, nil
}
