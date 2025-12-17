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
	router.HandleFunc("/v1/languages", app.requireUser(app.createLanguageHandler)).Methods("POST")
	router.HandleFunc("/v1/languages/{name}", app.requireUser(app.editLanguageHandler)).Methods("PUT")
	router.HandleFunc("/v1/languages/{name}", app.requireUser(app.deleteLanguageHandler)).Methods("DELETE")

	router.HandleFunc("/v1/users/{token}", app.getUserHandler).Methods("GET")
	router.HandleFunc("/v1/users/{targetLang}/{sourceLang}", app.listUsersHandler).Methods("GET")
	router.HandleFunc("/v1/users", app.registerHandler).Methods("POST")

	router.HandleFunc("/v1/tokens", app.loginHandler).Methods("POST")
	router.HandleFunc("/v1/tokens", app.requireUser(app.logoutHandler)).Methods("DELETE")

	router.HandleFunc("/v1/friends", app.requireUser(app.listFriendsHandler)).Methods("GET")
	router.HandleFunc("/v1/friends", app.requireUser(app.addFriendHandler)).Methods("POST")
	router.HandleFunc("/v1/friends/{friend}", app.requireUser(app.acceptFriendHandler)).Methods("PUT")
	// router.HandleFunc("/v1/friends/{fid}", app.requireUser(app.deleteFriendHandler)).Methods("DELETE")

	return router
}
