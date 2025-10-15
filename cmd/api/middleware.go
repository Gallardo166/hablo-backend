package main

import (
	"errors"
	"hablo/internal/data"
	"net/http"
	"strings"
)

func (app *application) requireUser(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authorizationHeader := r.Header.Get("Authorization")
		if authorizationHeader == "" {
			app.invalidAuthenticationToken(w, r)
			return
		}

		headerParts := strings.Split(authorizationHeader, " ")
		if len(headerParts) != 2 || headerParts[0] != "Bearer" {
			app.invalidAuthenticationToken(w, r)
			return
		}

		token := headerParts[1]

		user, err := app.storages.Users.GetByToken(token)
		if err != nil {
			switch {
			case errors.Is(err, data.ErrRecordNotFound):
				app.invalidAuthenticationToken(w, r)
			default:
				app.serverErrorResponse(w, r, err)
			}
			return
		}
		next.ServeHTTP(w, app.contextSetUser(r, user))
	})
}
