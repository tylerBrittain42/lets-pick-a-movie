package server

import (
	"log/slog"
	"net/http"

	"github.com/tylerBrittain42/lets-pick-a-movie/internal/database"
)

func addRoutes(
	logger *slog.Logger,
	mux *http.ServeMux,
	queries database.Querier,
) {

	users := http.NewServeMux()
	users.Handle("GET /login", handleLogin())
	users.Handle("GET /register", handleGetRegisterUser())
	users.Handle("POST /register", handlePostRegisterUser(logger, queries))
	users.Handle("GET /{userName}", handleUserProfile())
	users.Handle("GET /compare", handleOverlap())

	movies := http.NewServeMux()
	movies.Handle("GET /{movieName}", handleSingleMovie(logger, queries))
	movies.Handle("GET /{$}", handleAllMovies(logger, queries))

	mux.Handle("GET /static/", http.StripPrefix("/static", http.FileServer(http.Dir("static"))))
	mux.Handle("GET /uploadCsv", handleUploadCsv())
	mux.Handle("GET /{$}", handleHome())

	mux.Handle("/users/", http.StripPrefix("/users", users))
	mux.Handle("/movies/", http.StripPrefix("/movies", movies))
}
