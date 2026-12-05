package server

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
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

func handlePostRegisterUser(queries database.Querier) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			// Parse
			err := r.ParseForm()
			if err != nil {
				log.Printf("Unable to parse form: %s", err)
				http.Error(w, "bad", http.StatusBadRequest)
				return
			}
			pUser := r.PostForm.Get("user")
			if pUser == "" {
				http.Error(w, "no user", http.StatusBadRequest)
				return
			}
			pPassword := r.PostForm.Get("password")
			if pPassword == "" {
				http.Error(w, "no pw", http.StatusBadRequest)
				return
			}

			hPassword, err := auth.HashPassword(pPassword)
			if err != nil {
				http.Error(w, "unable to hash pw", http.StatusInternalServerError)
				return
			}

			// Validate
			_, err = queries.GetUser(r.Context(), pUser)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				http.Error(w, "unable to query server", http.StatusInternalServerError)
				return
			}
			if err == nil {
				http.Error(w, "user already exists", http.StatusConflict)
				return
			}

			// Create
			_, err = queries.CreateUser(r.Context(), database.CreateUserParams{Name: pUser, Password: hPassword})
			if err != nil {
				http.Error(w, fmt.Sprintf("unable to create user %v", err), http.StatusInternalServerError)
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
