package server

import (
	"net/http"

	"github.com/tylerBrittain42/lets-pick-a-movie/internal/database"
)

func addRoutes(
	mux *http.ServeMux,
	queries database.Querier,
) {

	app := application{queries: queries}
	users := http.NewServeMux()
	users.HandleFunc("GET /login", handleLogin)
	users.HandleFunc("GET /register", handleGetRegisterUser)
	users.HandleFunc("POST /register", app.handlePostRegisterUser)
	users.HandleFunc("GET /{userName}", handleUserProfile)
	users.HandleFunc("GET /compare", handleOverlap)

	movies := http.NewServeMux()
	movies.HandleFunc("GET /{movieName}", app.handleSingleMovie)
	movies.HandleFunc("GET /{$}", app.handleAllMovies)

	mux.Handle("GET /static/", http.StripPrefix("/static", http.FileServer(http.Dir("static"))))
	mux.HandleFunc("GET /uploadCsv", handleUploadCsv)
	mux.HandleFunc("GET /{$}", handleHome)

	mux.Handle("/users/", http.StripPrefix("/users", users))
	mux.Handle("/movies/", http.StripPrefix("/movies", movies))

}

type application struct {
	queries database.Querier
}
