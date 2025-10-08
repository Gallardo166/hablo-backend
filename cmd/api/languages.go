package main

import (
	"fmt"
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

	language := &data.Language{
		Name: input.Name,
	}

	fmt.Fprint(w, language)
}

func (app *application) listLanguagesHandler(w http.ResponseWriter, r *http.Request) {
	languages := data.LanguageList{
		Names: []string{"English", "Chinese"},
	}

	err := app.writeJSON(w, http.StatusOK, envelope{"languages": languages}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

func (app *application) editLanguageHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	fmt.Fprintln(w, "edit"+vars["name"])
}

func (app *application) deleteLanguageHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	fmt.Fprintln(w, "edit"+vars["name"])
}
