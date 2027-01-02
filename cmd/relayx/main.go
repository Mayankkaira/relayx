package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	endpoint "github.com/Mayankkaira/relayx/internal/api"
	"github.com/Mayankkaira/relayx/internal/db"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Healthz(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := pool.Ping(r.Context())
		if err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	}
}

func main() {
	port := flag.Int("port", 8080, "port no.")
	flag.Parse()
	newPort := strconv.Itoa(*port)
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://relayx:relayx1234@localhost:5432/relayx?sslmode=disable"
	}
	dbctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pool, err := db.NewPool(dbctx, dbURL)
	if err != nil {
		logger.Error("failed to connect to postgres", "err", err)
		os.Exit(1)
	}
	defer pool.Close()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", Healthz(pool))
	mux.HandleFunc("POST /endpoints", endpoint.Create(pool, logger))
	mux.HandleFunc("GET /endpoints", endpoint.List(pool, logger))
	server := &http.Server{
		Addr:         ":" + newPort,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	logger.Info("server started", "addr", server.Addr)
	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server side err", "err", err)
			os.Exit(1)
		}
	}()
	<-ctx.Done()
	sctx, shutdowncancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdowncancel()
	if err := server.Shutdown(sctx); err != nil {
		logger.Error("forcefull shutdown", "err", err)
		os.Exit(1)
	}
	logger.Info("server shutdown")
}
