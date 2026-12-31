package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/Mayankkaira/relayx/internal/db"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://relayx:relayx1234@localhost:5432/relayx?sslmode=disable"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pool, err := db.NewPool(ctx, dbURL)
	if err != nil {
		logger.Error("failed to connect to postgres ", "err", err)
		os.Exit(1)
	}
	defer pool.Close()
	logger.Info("connected to postgres")
}
