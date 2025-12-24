package main

import (
	"net/http"

	"github.com/gorilla/mux"
)

func (app *application) listFriendsHandler(w http.ResponseWriter, r *http.Request) {
	user := app.contextGetUser(r)

	friends, err := app.storages.Friends.GetAll(user)
	if err != nil {
		app.serverErrorResponse(w, r, nil)
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"friends": friends}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, nil)
	}
}

func (app *application) sendRequestHandler(w http.ResponseWriter, r *http.Request) {
	user := app.contextGetUser(r)

	var input struct {
		Recipient string `json:"recipient"`
	}

	err := app.readJSON(w, r, &input)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	err = app.storages.Friends.Insert(user.Username, input.Recipient)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	err = app.writeJSON(w, http.StatusCreated, envelope{"sender": user.Username, "recipient": input.Recipient}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

func (app *application) acceptRequestHandler(w http.ResponseWriter, r *http.Request) {
	user := app.contextGetUser(r)
	vars := mux.Vars(r)

	friendName := vars["friendname"]

	err := app.storages.Friends.Update(friendName, user.Username)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"sender": friendName, "approver": user.Username}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

func (app *application) deleteFriendHandler(w http.ResponseWriter, r *http.Request) {
	user := app.contextGetUser(r)
	vars := mux.Vars(r)

	friendName := vars["friendname"]

	err := app.storages.Friends.Delete(user.Username, friendName)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"deleted": friendName}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}
