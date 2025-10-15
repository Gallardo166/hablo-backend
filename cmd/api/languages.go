package main

import (
	"errors"
	"hablo/internal/data"
	"hablo/internal/validator"
	"net/http"

	"github.com/gorilla/mux"
)

func (app *application) createLanguageHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name string
	}

	err := app.readJSON(w, r, &input)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	v := validator.New()

	v.Check(input.Name != "", "name", "must be provided")

	if !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	language := data.Language{
		Name: input.Name,
	}

	err = app.storages.Languages.Insert(language)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	headers := make(http.Header)
	headers.Set("Location", "/v1/languages")

	err = app.writeJSON(w, http.StatusCreated, envelope{"language": language}, headers)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

func (app *application) listLanguagesHandler(w http.ResponseWriter, r *http.Request) {
	languages, err := app.storages.Languages.GetAll()
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"languages": languages}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

func (app *application) editLanguageHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		NewName string `json:"newName"`
	}

	err := app.readJSON(w, r, &input)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	v := validator.New()

	v.Check(input.NewName != "", "newName", "must be provided")

	if !v.Valid() {
		app.badRequestResponse(w, r, err)
		return
	}

	oldLang := data.Language{
		Name: mux.Vars(r)["name"],
	}

	_, err = app.storages.Languages.Get(oldLang)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			app.notFoundResponse(w, r)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	newLang := data.Language{
		Name: input.NewName,
	}

	err = app.storages.Languages.Update(oldLang, newLang)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	headers := make(http.Header)
	headers.Set("Location", "/v1/languages")

	err = app.writeJSON(w, http.StatusCreated, envelope{"updated": newLang}, headers)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

func (app *application) deleteLanguageHandler(w http.ResponseWriter, r *http.Request) {
	language := data.Language{
		Name: mux.Vars(r)["name"],
	}

	_, err := app.storages.Languages.Get(language)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			app.notFoundResponse(w, r)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	err = app.storages.Languages.Delete(language)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	app.writeJSON(w, http.StatusOK, envelope{"deleted": language}, nil)
}
