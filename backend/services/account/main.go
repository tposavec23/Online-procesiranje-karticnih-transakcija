package main

import (
	"context"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"sevenpay/backend/libs/auth"
	"sevenpay/backend/services/account/internal/account"
	"sevenpay/backend/services/account/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	tokens, err := auth.New(cfg.JWTSecret)
	if err != nil {
		log.Fatalf("JWT_SECRET: %v", err)
	}

	ctx := context.Background()

	db, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(ctx); err != nil {
		log.Fatalf("database ping: %v", err)
	}

	repo := account.NewUserRepository(db)
	authService := account.NewAuthService(repo)
	users := account.NewUserService(repo)
	handler := account.NewHandler(authService, tokens, users)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	log.Printf("account service listening on port %s", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, mux))
}
