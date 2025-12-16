package main

import (
	"net/http"

	"github.com/gorilla/mux"
)

func (app *application) listFriendsHandler(w http.ResponseWriter, r *http.Request) {
	user := app.contextGetUser(r)

	friends, err := app.storages.Friends.GetAll(user.Username)
	if err != nil {
		app.serverErrorResponse(w, r, nil)
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"friends": friends}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, nil)
	}
}

func (app *application) addFriendHandler(w http.ResponseWriter, r *http.Request) {
	user := app.contextGetUser(r)

	var input struct {
		FriendName string `json:"friendname"`
	}

	err := app.readJSON(w, r, &input)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	err = app.storages.Friends.Add(user.Username, input.FriendName)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	err = app.writeJSON(w, http.StatusCreated, envelope{"sender": user.Username, "receiver": input.FriendName}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

func (app *application) acceptFriendHandler(w http.ResponseWriter, r *http.Request) {
	user := app.contextGetUser(r)
	vars := mux.Vars(r)

	friendName := vars["friend"]

	err := app.storages.Friends.Accept(user.Username, friendName)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"sender": friendName, "approver": user.Username}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}
