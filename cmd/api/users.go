package main

import (
	"hablo/internal/data"
	"hablo/internal/validator"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

func (app *application) getUserHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)

	user, err := app.storages.Users.GetByToken(vars["token"])
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"user": user}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
}

func (app *application) listUsersHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)

	users, err := app.storages.Users.GetByLanguage(vars["targetLang"], vars["sourceLang"])
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"users": users}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

func (app *application) registerHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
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

	token, err := app.storages.Tokens.New(user.Username, 24*time.Hour)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	err = app.writeJSON(w, http.StatusCreated, envelope{"token": token, "user": user}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}
