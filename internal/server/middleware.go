package server

import (
	"log/slog"
	"net/http"
)

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (rec *statusRecorder) WriteHeader(code int) {
	rec.status = code
	rec.ResponseWriter.WriteHeader(code)
}

func newLogRequests(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rec := statusRecorder{w, http.StatusOK}
			next.ServeHTTP(&rec, r)
			logger.InfoContext(r.Context(), "handled request", "method", r.Method, "path", r.URL.Path, "status", rec.status)

		})

	}
}
