package main

import (
	"hablo/internal/data"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

func (app *application) listMessagesHandler(w http.ResponseWriter, r *http.Request) {
	user := app.contextGetUser(r)

	log.Println("test1")
	messages, err := app.storages.Messages.GetAll(user.Username)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"messages": messages}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

func (app *application) sendMessageHandler(w http.ResponseWriter, r *http.Request) {
	user := app.contextGetUser(r)

	var input struct {
		Friendname string    `json:"friendname"`
		Content    string    `json:"content"`
		Time       time.Time `json:"time"`
	}

	err := app.readJSON(w, r, &input)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	message := &data.Message{
		Content:   input.Content,
		Sender:    user.Username,
		Recipient: input.Friendname,
		Time:      input.Time,
		Opened:    false,
	}

	userMessage, err := app.storages.Messages.Insert(message)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"message": userMessage}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

func (app *application) openMessagesHandler(w http.ResponseWriter, r *http.Request) {
	user := app.contextGetUser(r)
	vars := mux.Vars(r)

	friendname := vars["friendname"]

	err := app.storages.Messages.Update(user.Username, friendname)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"recipient": user.Username, "sender": friendname}, nil)
}
