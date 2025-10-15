package main

import (
	"context"
	"hablo/internal/data"
	"net/http"
)

type contextKey string

var userContextKey = contextKey("user")

func (app *application) contextSetUser(r *http.Request, user *data.User) *http.Request {
	ctxWithUser := context.WithValue(r.Context(), userContextKey, user)
	return r.WithContext(ctxWithUser)
}

func (app *application) contextGetUser(r *http.Request) *data.User {
	user, ok := r.Context().Value(userContextKey).(*data.User)
	if !ok {
		panic("missing user value in request context")
	}

	return user
}
