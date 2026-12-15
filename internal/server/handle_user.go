package server

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/tylerBrittain42/lets-pick-a-movie/internal/auth"
	"github.com/tylerBrittain42/lets-pick-a-movie/internal/database"
)

func handleLogin() http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			http.ServeFile(w, r, "static/login.html")
		})
}

func handleGetRegisterUser() http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			http.ServeFile(w, r, "static/register.html")
		})
}

func handlePostRegisterUser(logger *slog.Logger, queries database.Querier) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			// Parse
			err := r.ParseForm()
			if err != nil {
				logger.InfoContext(r.Context(), "unable to parse form", "error", err)
				http.Error(w, "form data is malformed", http.StatusBadRequest)
				return
			}
			pUser := r.PostForm.Get("user")
			if pUser == "" {
				logger.InfoContext(r.Context(), "missing user")
				http.Error(w, "username is required", http.StatusBadRequest)
				return
			}
			pPassword := r.PostForm.Get("password")
			if pPassword == "" {
				logger.InfoContext(r.Context(), "missing password")
				http.Error(w, "password is required", http.StatusBadRequest)
				return
			}

			hPassword, err := auth.HashPassword(pPassword)
			if err != nil {
				logger.ErrorContext(r.Context(), "unable to hash pw", "error", err, "username", pUser)
				http.Error(w, "unable to hash pw", http.StatusInternalServerError)
				return
			}

			// Validate
			_, err = queries.GetUser(r.Context(), pUser)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				logger.ErrorContext(r.Context(), "unable to look up user'", "error", err, "username", pUser)
				http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
				return
			}
			if err == nil {
				logger.WarnContext(r.Context(), "username already taken", "username", pUser)
				http.Error(w, "user already exists", http.StatusConflict)
				return
			}

			// Create
			_, err = queries.CreateUser(r.Context(), database.CreateUserParams{Name: pUser, Password: hPassword})
			if err != nil {
				logger.ErrorContext(r.Context(), "unable to create user", "error", err, "username", pUser)
				http.Error(w, "unable to create user", http.StatusInternalServerError)
				return
			}

			http.Redirect(w, r, "/users/login", http.StatusPermanentRedirect)

		})
}

func handleUserProfile() http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			name := r.PathValue("userName")
			w.Write([]byte(fmt.Sprintf("stub for user %s\n", name)))

		})
}
