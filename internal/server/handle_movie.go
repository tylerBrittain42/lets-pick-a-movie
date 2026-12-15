package server

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"net/url"

	"github.com/tylerBrittain42/lets-pick-a-movie/internal/database"
	"github.com/tylerBrittain42/lets-pick-a-movie/internal/pageTemplate"
)

func handleSingleMovie(logger *slog.Logger, queries database.Querier) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			name := r.PathValue("movieName")
			unescaped, err := url.PathUnescape(name)
			if err != nil {
				logger.WarnContext(r.Context(), "unable to handle escape characters", "error", err, "name", name)
				http.Error(w, "invalid movie name", http.StatusBadRequest)
				return
			}

			movie, err := queries.GetMovie(r.Context(), unescaped)
			if errors.Is(err, sql.ErrNoRows) {
				logger.WarnContext(r.Context(), "search for uncatalogued movie", "name", unescaped)
				http.Error(w, "page does not exist for this movie", http.StatusNotFound)
				return
			} else if err != nil {
				logger.ErrorContext(r.Context(), "unable to access movie data", "error", err, "name", unescaped)
				http.Error(w, "unable to access movie data", http.StatusInternalServerError)
				return
			}
			// Render writes to w as it goes, so by the time it fails a 200 may
			// already be sent. Logging is the only option left; no http.Error.
			err = pageTemplate.PageMovie(movie).Render(r.Context(), w)
			if errors.Is(err, context.Canceled) {
				logger.InfoContext(r.Context(), "client disconnected during render", "name", unescaped)
				return
			}
			if err != nil {
				logger.ErrorContext(r.Context(), "unable to render movie page", "error", err, "name", unescaped)
				return
			}
		})
}

func handleAllMovies(logger *slog.Logger, queries database.Querier) http.Handler {

	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {

			movies, err := queries.GetMovies(r.Context())
			if err != nil {
				logger.ErrorContext(r.Context(), "unable to access movies data", "error", err)
				http.Error(w, "unable to access movie data", http.StatusInternalServerError)
				return

			}

			err = pageTemplate.PageMovies(movies[:10]).Render(r.Context(), w)
			if errors.Is(err, context.Canceled) {
				logger.InfoContext(r.Context(), "client disconnected during render")
				return
			}
			if err != nil {
				logger.ErrorContext(r.Context(), "unable to render movie page", "error", err)
				return
			}
		})

}
