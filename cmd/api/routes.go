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

	router.HandleFunc("/v1/users", app.requireUser(app.listUsersHandler)).Methods("GET")
	router.HandleFunc("/v1/users/{token}", app.getUserHandler).Methods("GET")
	router.HandleFunc("/v1/users", app.registerHandler).Methods("POST")

	router.HandleFunc("/v1/tokens", app.loginHandler).Methods("POST")
	router.HandleFunc("/v1/tokens", app.requireUser(app.logoutHandler)).Methods("DELETE")

	router.HandleFunc("/v1/friends", app.requireUser(app.listFriendsHandler)).Methods("GET")                  // list matches
	router.HandleFunc("/v1/friends", app.requireUser(app.sendRequestHandler)).Methods("POST")                 // add to befriends with status "request"
	router.HandleFunc("/v1/friends/{friendname}", app.requireUser(app.acceptRequestHandler)).Methods("PUT")   // update befriends to status "friends"
	router.HandleFunc("/v1/friends/{friendname}", app.requireUser(app.deleteFriendHandler)).Methods("DELETE") // delete from befriends -- for rejecting/cancelling requests, deleting friends

	router.HandleFunc("/v1/messages", app.requireUser(app.listMessagesHandler)).Methods("GET")
	router.HandleFunc("/v1/messages", app.requireUser(app.sendMessageHandler)).Methods("POST")
	router.HandleFunc("/v1/messages/{friendname}", app.requireUser(app.openMessagesHandler)).Methods("PUT")

	router.HandleFunc("/v1/ws/{otp}.{username}", app.wsHandler).Methods("GET")

	return router
}
