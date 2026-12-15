package server

// AI generated file (modelled on handle_user_test.go).
// fakeQuerier and fakeLogger live in handle_user_test.go.

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tylerBrittain42/lets-pick-a-movie/internal/database"
)

// failingWriter is a ResponseWriter whose Write always fails, to simulate the
// connection breaking while templ is rendering.
type failingWriter struct {
	*httptest.ResponseRecorder
}

func (f failingWriter) Write(b []byte) (int, error) {
	return 0, errors.New("write: broken pipe")
}

func TestSingleMovieFound(t *testing.T) {
	fake := &fakeQuerier{getMovieRow: database.GetMovieRow{Name: "The Matrix", Year: 1999}}

	req := httptest.NewRequest(http.MethodGet, "/movies/The%20Matrix", nil)
	// The handler is called directly (no mux), so the path value must be set by hand.
	// Set the raw escaped form, because that's what the handler expects to unescape.
	req.SetPathValue("movieName", "The%20Matrix")

	w := httptest.NewRecorder()

	handler := handleSingleMovie(fakeLogger, fake)
	handler.ServeHTTP(w, req)
	res := w.Result()

	if res.StatusCode != http.StatusOK {
		t.Errorf("status: got %d, want %d", res.StatusCode, http.StatusOK)
	}
	if fake.getMovieArg != "The Matrix" {
		t.Errorf("GetMovie name: got %q, want %q", fake.getMovieArg, "The Matrix")
	}
	if !strings.Contains(w.Body.String(), "The Matrix") {
		t.Error("response body does not contain the movie name")
	}
}

func TestSingleMovieRejected(t *testing.T) {
	tests := []struct {
		name         string
		pathValue    string
		fake         *fakeQuerier
		wantStatus   int
		wantGetMovie bool
	}{
		{
			name:         "invalid escape sequence",
			pathValue:    "%zz",
			fake:         &fakeQuerier{},
			wantStatus:   http.StatusBadRequest,
			wantGetMovie: false,
		},
		{
			name:         "movie not in the database",
			pathValue:    "Not%20A%20Movie",
			fake:         &fakeQuerier{getMovieErr: sql.ErrNoRows},
			wantStatus:   http.StatusNotFound,
			wantGetMovie: true,
		},
		{
			name:      "GetMovie fails with a real database error",
			pathValue: "The%20Matrix",
			// any error other than sql.ErrNoRows means the lookup itself broke
			fake:         &fakeQuerier{getMovieErr: errors.New("database is locked")},
			wantStatus:   http.StatusInternalServerError,
			wantGetMovie: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/movies/x", nil)
			req.SetPathValue("movieName", tc.pathValue)

			w := httptest.NewRecorder()

			handler := handleSingleMovie(fakeLogger, tc.fake)
			handler.ServeHTTP(w, req)
			res := w.Result()

			if res.StatusCode != tc.wantStatus {
				t.Errorf("status: got %d, want %d", res.StatusCode, tc.wantStatus)
			}
			if tc.fake.getMovieCalled != tc.wantGetMovie {
				t.Errorf("GetMovie called: got %v, want %v", tc.fake.getMovieCalled, tc.wantGetMovie)
			}
			// 500s must not leak the raw database error to the client (plan_fix_later #4)
			if strings.Contains(w.Body.String(), "database is locked") {
				t.Error("response body leaks the internal error")
			}
		})
	}
}

// These cases check which log level the Render error ends up at, so they log
// into a buffer instead of discarding.
func TestSingleMovieRenderError(t *testing.T) {
	tests := []struct {
		name        string
		cancelCtx   bool
		failWrites  bool
		wantLevel   string
		wantMessage string
	}{
		{
			name:        "client disconnected (context canceled)",
			cancelCtx:   true,
			wantLevel:   "level=INFO",
			wantMessage: "client disconnected during render",
		},
		{
			name:        "write to the connection fails",
			failWrites:  true,
			wantLevel:   "level=ERROR",
			wantMessage: "unable to render movie page",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var logs bytes.Buffer
			logger := slog.New(slog.NewTextHandler(&logs, nil))
			fake := &fakeQuerier{getMovieRow: database.GetMovieRow{Name: "The Matrix", Year: 1999}}

			req := httptest.NewRequest(http.MethodGet, "/movies/The%20Matrix", nil)
			req.SetPathValue("movieName", "The%20Matrix")
			if tc.cancelCtx {
				ctx, cancel := context.WithCancel(req.Context())
				cancel()
				req = req.WithContext(ctx)
			}

			var w http.ResponseWriter = httptest.NewRecorder()
			if tc.failWrites {
				w = failingWriter{httptest.NewRecorder()}
			}

			handler := handleSingleMovie(logger, fake)
			handler.ServeHTTP(w, req)

			if !strings.Contains(logs.String(), tc.wantLevel) {
				t.Errorf("log level: want %q in logs, got:\n%s", tc.wantLevel, logs.String())
			}
			if !strings.Contains(logs.String(), tc.wantMessage) {
				t.Errorf("log message: want %q in logs, got:\n%s", tc.wantMessage, logs.String())
			}
		})
	}
}

// Known bug: the real ServeMux already unescapes path wildcards, so
// handleSingleMovie unescapes twice. A title containing "%" breaks.
// This test goes through a real mux to show it. Remove the Skip once fixed.
func TestSingleMovieThroughMuxPercentInTitle(t *testing.T) {
	t.Skip("known bug: PathValue is already unescaped, so the handler double-unescapes")

	fake := &fakeQuerier{getMovieRow: database.GetMovieRow{Name: "100%", Year: 2000}}

	mux := http.NewServeMux()
	mux.Handle("GET /movies/{movieName}", handleSingleMovie(fakeLogger, fake))

	req := httptest.NewRequest(http.MethodGet, "/movies/100%25", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status: got %d, want %d", w.Code, http.StatusOK)
	}
	if fake.getMovieArg != "100%" {
		t.Errorf("GetMovie name: got %q, want %q", fake.getMovieArg, "100%")
	}
}

func TestAllMovies(t *testing.T) {
	twelveMovies := make([]database.GetMoviesRow, 12)
	for i := range twelveMovies {
		twelveMovies[i] = database.GetMoviesRow{Name: fmt.Sprintf("Movie %d", i), Year: 2000}
	}

	tests := []struct {
		name       string
		fake       *fakeQuerier
		wantStatus int
	}{
		{
			name:       "more than 10 movies",
			fake:       &fakeQuerier{getMoviesRows: twelveMovies},
			wantStatus: http.StatusOK,
		},
		{
			name:       "GetMovies fails",
			fake:       &fakeQuerier{getMoviesErr: errors.New("database is locked")},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/movies/", nil)
			w := httptest.NewRecorder()

			handler := handleAllMovies(fakeLogger, tc.fake)
			handler.ServeHTTP(w, req)
			res := w.Result()

			if res.StatusCode != tc.wantStatus {
				t.Errorf("status: got %d, want %d", res.StatusCode, tc.wantStatus)
			}
			if strings.Contains(w.Body.String(), "database is locked") {
				t.Error("response body leaks the internal error")
			}
		})
	}
}

// Known bug: plan_fix_later #1. movies[:10] panics with fewer than 10 movies.
// Remove the Skip once fixed (or once pagination, Step 10, replaces it).
func TestAllMoviesFewerThanTen(t *testing.T) {
	t.Skip("known bug: plan_fix_later #1, movies[:10] panics")

	fake := &fakeQuerier{getMoviesRows: []database.GetMoviesRow{{Name: "Only One", Year: 2000}}}

	req := httptest.NewRequest(http.MethodGet, "/movies/", nil)
	w := httptest.NewRecorder()

	handler := handleAllMovies(fakeLogger, fake)
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status: got %d, want %d", w.Code, http.StatusOK)
	}
}
