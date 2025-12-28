package main

import (
	"errors"
	"hablo/internal/data"
	"hablo/internal/validator"
	"net/http"
	"time"
)

func (app *application) loginHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	err := app.readJSON(w, r, &input)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	v := validator.New()

	v.Check(input.Username != "", "username", "must be provided")
	v.Check(len(input.Username) <= 100, "username", "must be at most 100 characters long")
	v.Check(input.Password != "", "password", "must be provided")
	v.Check(len(input.Password) >= 8, "password", "must be at least 8 characters long")

	if !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	user, err := app.storages.Users.GetByUsername(input.Username)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			app.notFoundResponse(w, r)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	match, err := user.Password.Match(input.Password)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	if !match {
		app.invalidCredentialsResponse(w, r)
		return
	}

	token, err := app.storages.Tokens.New(user.Username, 24*time.Hour)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	otp := app.wsManager.otps.NewOTP()

	err = app.writeJSON(w, http.StatusOK, envelope{"tokenData": token, "user": user, "otp": otp.Key}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}

}

func (app *application) logoutHandler(w http.ResponseWriter, r *http.Request) {
	user := app.contextGetUser(r)

	err := app.storages.Tokens.Delete(user.Username)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"logged out": user.Username}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}
