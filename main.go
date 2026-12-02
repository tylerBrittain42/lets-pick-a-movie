package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	_ "modernc.org/sqlite"

	"github.com/joho/godotenv"
	"github.com/tylerBrittain42/lets-pick-a-movie/internal/database"
	"github.com/tylerBrittain42/lets-pick-a-movie/internal/server"
)

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err.Error())
	}

	//todo: add something to handle unset env
	// todo: add local mem fallback
	// todo: add these to plan
	port := os.Getenv("PORT")
	dbUrl := os.Getenv("DATABASE_URL")

	fmt.Print(dbUrl)
	db, err := sql.Open("sqlite", dbUrl)
	if err != nil {
		log.Fatalf("Cannot access sqlite %v\n", err)
	}
	dbQueries := database.New(db)
	s := server.New(dbQueries)

	server := &http.Server{
		Addr:         ":" + port,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 90 * time.Second,
		IdleTimeout:  120 * time.Second,
		Handler:      middlewareLogReq(s),
	}

	log.Printf("Serving on port %s\n", port)
	log.Fatal(server.ListenAndServe())
}

func (rec *statusRecorder) WriteHeader(code int) {
	rec.status = code
	rec.ResponseWriter.WriteHeader(code)
}

func middlewareLogReq(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := statusRecorder{w, http.StatusOK}
		next.ServeHTTP(&rec, r)
		reqInfo := fmt.Sprintf("%s %s status:%d", r.Method, r.URL.RequestURI(), rec.status)
		fmt.Printf("Handled: %s\n", reqInfo)
	})
}
