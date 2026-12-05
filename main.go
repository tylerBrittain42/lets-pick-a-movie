package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/tylerBrittain42/lets-pick-a-movie/internal/database"
	"github.com/tylerBrittain42/lets-pick-a-movie/internal/server"
	_ "modernc.org/sqlite"
)

func run(ctx context.Context, env func(string) string) error {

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
	s := server.New(dbQueries)

	httpServer := &http.Server{
		Addr:         ":" + port,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 90 * time.Second,
		IdleTimeout:  120 * time.Second,
		Handler:      s,
	}

	log.Printf("Serving on port %s\n", port)
	return httpServer.ListenAndServe()
}

func main() {
	ctx := context.Background()

	err := godotenv.Load()
	if err != nil {
		log.Fatalf("error loading .env file: %s", err.Error())
	}

	err = run(ctx, os.Getenv)
	if err != nil {
		fmt.Fprintf(os.Stdout, "%s\n", err)
		os.Exit(1)
	}
}
