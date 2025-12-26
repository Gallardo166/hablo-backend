package main

import (
	"log"
	"net/http"
)

func (app *application) wsHandler(w http.ResponseWriter, r *http.Request) {
	// call upgrade handler from manager
	log.Println("listening")
	err := app.wsManager.upgradeHandler(w, r)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}
