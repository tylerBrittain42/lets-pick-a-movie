package server

import (
	"net/http"

	"github.com/tylerBrittain42/lets-pick-a-movie/internal/database"
)

func New(
	queries database.Querier,
) http.Handler {
	mux := http.NewServeMux()
	addRoutes(mux, queries)

	var handler http.Handler = mux
	handler = middlewareLogReq(handler)

	return handler
}

func handleHome(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "static/index.html")

}

func handleUploadCsv(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("upload stub"))
}

// will user query parameters
func handleOverlap(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("overlap stub"))
}
