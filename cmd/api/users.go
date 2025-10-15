package main

import (
	"hablo/internal/data"
	"hablo/internal/validator"
	"net/http"
	"time"
)

func (app *application) registerHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email      string `json:"email"`
		Username   string `json:"username"`
		Password   string `json:"password"`
		ImageUrl   string `json:"imageUrl"`
		SourceLang string `json:"sourceLang"`
		TargetLang string `json:"targetLang"`
	}

	err := app.readJSON(w, r, &input)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	v := validator.New()

	v.Check(input.Email != "", "email", "must be provided")
	v.Check(v.Matches(input.Email, *validator.EmailRX), "email", "must be a valid email")
	v.Check(input.Username != "", "username", "must be provided")
	v.Check(len(input.Username) <= 100, "username", "must be at most 100 characters long")
	v.Check(len(input.Password) >= 8, "password", "must be at least 8 characters long")
	v.Check(input.SourceLang != "", "sourceLang", "must be provided")
	v.Check(input.TargetLang != "", "targetLang", "must be provided")

	if !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	user := &data.User{
		Email:      input.Email,
		Username:   input.Username,
		ImageUrl:   input.ImageUrl,
		SourceLang: input.SourceLang,
		TargetLang: input.TargetLang,
	}

	err = user.Password.Set(input.Password)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	err = app.storages.Users.Insert(user)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	token, err := app.storages.Tokens.New(user.ID, 24*time.Hour)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	err = app.writeJSON(w, http.StatusCreated, envelope{"token": token, "user": user}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}
