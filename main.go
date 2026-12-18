package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/tylerBrittain42/lets-pick-a-movie/internal/database"
	"github.com/tylerBrittain42/lets-pick-a-movie/internal/server"
	_ "modernc.org/sqlite"
)

func run(ctx context.Context, env func(string) string, logger *slog.Logger) error {

	ctx, cancel := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer cancel()

	port := env("PORT")
	if port == "" {
		return fmt.Errorf("PORT is not set")
	}
	dbUrl := env("DATABASE_URL")
	if dbUrl == "" {
		return fmt.Errorf("DATABASE_URL is not configured")
	}

	db, err := sql.Open("sqlite", dbUrl)
	if err != nil {
		return fmt.Errorf("cannot access sqlite: %w", err)
	}
	defer db.Close()

	err = db.PingContext(ctx)
	if err != nil {
		return fmt.Errorf("unable to ping database: %w", err)
	}

	dbQueries := database.New(db)
	s := server.New(logger, dbQueries)

	httpServer := &http.Server{
		Addr:         ":" + port,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 90 * time.Second,
		IdleTimeout:  120 * time.Second,
		Handler:      s,
	}

	errChan := make(chan error, 1)
	go func() {
		logger.Info("serving", "port", port)
		err := httpServer.ListenAndServe()
		if !errors.Is(err, http.ErrServerClosed) {
			errChan <- err
		}
	}()

	select {
	case err = <-errChan:
		// skipping shutdown context(shutdownCtx below) because this only occurs when the server fails to start
		return fmt.Errorf("server error: %w", err)
	case <-ctx.Done():
		cancel()
	}

	logger.Info("shutting down", "cause", context.Cause(ctx))

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	err = httpServer.Shutdown(shutdownCtx)
	return err
}

func main() {
	var logger *slog.Logger
	outputTo := os.Stderr
	ctx := context.Background()

	err := godotenv.Load()
	if err != nil {
		logger = slog.New(slog.NewJSONHandler(outputTo, nil))
		logger.Error("unable to load env", "error", err)
		os.Exit(1)
	}

	if os.Getenv("LOG_OUTPUT") == "text" {
		logger = slog.New(slog.NewTextHandler(outputTo, nil))
	} else {
		logger = slog.New(slog.NewJSONHandler(outputTo, nil))
	}

	err = run(ctx, os.Getenv, logger)
	if err != nil {
		logger.ErrorContext(ctx, "error returned from run()", "error", err)
		os.Exit(1)
	}
}
