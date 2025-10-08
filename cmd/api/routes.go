package main

import (
	"net/http"

	"github.com/gorilla/mux"
)

func (app *application) routes() *mux.Router {
	router := mux.NewRouter()
	router.NotFoundHandler = http.HandlerFunc(app.notFoundResponse)
	router.MethodNotAllowedHandler = http.HandlerFunc(app.methodNotAllowedResponse)

	router.HandleFunc("/v1/healthcheck", app.healthcheckHandler).Methods("GET")

	router.HandleFunc("/v1/languages", app.listLanguagesHandler).Methods("GET")
	router.HandleFunc("/v1/languages", app.createLanguageHandler).Methods("POST")
	router.HandleFunc("/v1/languages/{name}", app.editLanguageHandler).Methods("PUT")
	router.HandleFunc("/v1/languages/{name}", app.deleteLanguageHandler).Methods("DELETE")

	return router
}
