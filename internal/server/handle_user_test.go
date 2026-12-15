package server

// AI generated file for the most part

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/tylerBrittain42/lets-pick-a-movie/internal/auth"
	"github.com/tylerBrittain42/lets-pick-a-movie/internal/database"
)

var fakeLogger = slog.New(slog.DiscardHandler)

// fakeQuerier is a test double for database.Querier.
// Each test case sets the fields to control what the "database" returns.
type fakeQuerier struct {
	getUserRow database.GetUserRow
	getUserErr error

	createUserRow database.CreateUserRow
	createUserErr error

	// records what the handler passed in, so tests can assert on it
	createUserCalled bool
	createUserArg    database.CreateUserParams

	getMovieRow database.GetMovieRow
	getMovieErr error

	getMovieCalled bool
	getMovieArg    string

	getMoviesRows []database.GetMoviesRow
	getMoviesErr  error
}

func (f *fakeQuerier) GetUser(ctx context.Context, username string) (database.GetUserRow, error) {
	return f.getUserRow, f.getUserErr
}

func (f *fakeQuerier) CreateUser(ctx context.Context, arg database.CreateUserParams) (database.CreateUserRow, error) {
	f.createUserCalled = true
	f.createUserArg = arg
	return f.createUserRow, f.createUserErr
}

// Used by the movie handler tests (handle_movie_test.go).
func (f *fakeQuerier) GetMovie(ctx context.Context, name string) (database.GetMovieRow, error) {
	f.getMovieCalled = true
	f.getMovieArg = name
	return f.getMovieRow, f.getMovieErr
}

func (f *fakeQuerier) GetMovies(ctx context.Context) ([]database.GetMoviesRow, error) {
	return f.getMoviesRows, f.getMoviesErr
}

func TestIntendedCase(t *testing.T) {
	// A brand-new user: the real DB returns sql.ErrNoRows when GetUser finds nothing.
	fake := &fakeQuerier{getUserErr: sql.ErrNoRows}

	form := url.Values{}
	form.Set("user", "user1")
	form.Set("password", "pass1")

	req := httptest.NewRequest(http.MethodPost, "/users/register", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	w := httptest.NewRecorder()

	handler := handlePostRegisterUser(fakeLogger, fake)
	handler.ServeHTTP(w, req)
	res := w.Result()

	// Response: redirected to the login page
	if res.StatusCode != http.StatusPermanentRedirect {
		t.Errorf("status: got %d, want %d", res.StatusCode, http.StatusPermanentRedirect)
	}
	location := res.Header.Get("Location")
	if location != "/users/login" {
		t.Errorf("Location header: got %q, want %q", location, "/users/login")
	}

	// Side effect: the user was saved with the right name and a hashed password
	if !fake.createUserCalled {
		t.Fatal("expected CreateUser to be called, but it was not")
	}
	if fake.createUserArg.Name != "user1" {
		t.Errorf("CreateUser name: got %q, want %q", fake.createUserArg.Name, "user1")
	}
	if fake.createUserArg.Password == "pass1" {
		t.Error("CreateUser password was stored in plain text")
	}
	match, err := auth.CheckPasswordHash("pass1", fake.createUserArg.Password)
	if err != nil {
		t.Fatalf("checking stored password hash: %v", err)
	}
	if !match {
		t.Error("stored password hash does not match the submitted password")
	}
}

func TestRegisterUserRejected(t *testing.T) {
	tests := []struct {
		name           string
		user           string
		password       string
		fake           *fakeQuerier
		wantStatus     int
		wantCreateUser bool
	}{
		{
			name:     "user already exists",
			user:     "user1",
			password: "pass1",
			// a nil getUserErr means GetUser found a matching row
			fake:           &fakeQuerier{getUserRow: database.GetUserRow{ID: 1, Name: "user1"}},
			wantStatus:     http.StatusConflict,
			wantCreateUser: false,
		},
		{
			name:           "user is empty",
			user:           "",
			password:       "pass1",
			fake:           &fakeQuerier{},
			wantStatus:     http.StatusBadRequest,
			wantCreateUser: false,
		},
		{
			name:           "password is empty",
			user:           "user1",
			password:       "",
			fake:           &fakeQuerier{},
			wantStatus:     http.StatusBadRequest,
			wantCreateUser: false,
		},
		{
			name:           "user and password are empty",
			user:           "",
			password:       "",
			fake:           &fakeQuerier{},
			wantStatus:     http.StatusBadRequest,
			wantCreateUser: false,
		},
		{
			name:     "GetUser fails with a real database error",
			user:     "user1",
			password: "pass1",
			// any error other than sql.ErrNoRows means the lookup itself broke
			fake:           &fakeQuerier{getUserErr: errors.New("database is locked")},
			wantStatus:     http.StatusInternalServerError,
			wantCreateUser: false,
		},
		{
			name:     "CreateUser fails",
			user:     "user1",
			password: "pass1",
			fake: &fakeQuerier{
				getUserErr:    sql.ErrNoRows,
				createUserErr: errors.New("disk I/O error"),
			},
			wantStatus:     http.StatusInternalServerError,
			wantCreateUser: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {

			form := url.Values{}
			form.Set("user", tc.user)
			form.Set("password", tc.password)

			req := httptest.NewRequest(http.MethodPost, "/users/register", strings.NewReader(form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

			w := httptest.NewRecorder()

			handler := handlePostRegisterUser(fakeLogger, tc.fake)
			handler.ServeHTTP(w, req)
			res := w.Result()

			if res.StatusCode != tc.wantStatus {
				t.Errorf("status: got %d, want %d", res.StatusCode, tc.wantStatus)
			}
			if tc.fake.createUserCalled != tc.wantCreateUser {
				t.Errorf("CreateUser called: got %v, want %v", tc.fake.createUserCalled, tc.wantCreateUser)
			}
		})
	}
}

// These cases are about the shape of the request itself, so they build the
// raw body by hand instead of going through url.Values.
func TestRegisterUserBadRequestBody(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		contentType string
		wantStatus  int
	}{
		{
			name:        "user field missing entirely",
			body:        "password=pass1",
			contentType: "application/x-www-form-urlencoded",
			wantStatus:  http.StatusBadRequest,
		},
		{
			name:        "password field missing entirely",
			body:        "user=user1",
			contentType: "application/x-www-form-urlencoded",
			wantStatus:  http.StatusBadRequest,
		},
		{
			name:        "empty body",
			body:        "",
			contentType: "application/x-www-form-urlencoded",
			wantStatus:  http.StatusBadRequest,
		},
		{
			name:        "malformed form encoding",
			body:        "user=%zz&password=pass1",
			contentType: "application/x-www-form-urlencoded",
			wantStatus:  http.StatusBadRequest,
		},
		{
			name:        "wrong content type",
			body:        `{"user":"user1","password":"pass1"}`,
			contentType: "application/json",
			wantStatus:  http.StatusBadRequest,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeQuerier{getUserErr: sql.ErrNoRows}

			req := httptest.NewRequest(http.MethodPost, "/users/register", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", tc.contentType)

			w := httptest.NewRecorder()

			handler := handlePostRegisterUser(fakeLogger, fake)
			handler.ServeHTTP(w, req)
			res := w.Result()

			if res.StatusCode != tc.wantStatus {
				t.Errorf("status: got %d, want %d", res.StatusCode, tc.wantStatus)
			}
			if fake.createUserCalled {
				t.Error("CreateUser was called, but the request should have been rejected first")
			}
		})
	}
}
