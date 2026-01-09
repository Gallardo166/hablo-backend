package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
)

var (
	wsUpgrader = websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
	}
)

type Manager struct {
	clients  ClientList
	handlers map[string]EventHandler
	app      *application
	otps     RetentionMap
	sync.RWMutex
}

func (app *application) NewManager(ctx context.Context) *Manager {
	m := &Manager{
		clients:  make(ClientList),
		handlers: make(map[string]EventHandler),
		app:      app,
		otps:     NewRetentionMap(ctx, 5*time.Second),
	}
	m.setupHandlers()
	return m
}

func (m *Manager) upgradeHandler(w http.ResponseWriter, r *http.Request) error {
	otp := mux.Vars(r)["otp"]
	username := mux.Vars(r)["username"]

	log.Println(otp, username)
	if !m.otps.VerifyOTP(otp) {
		return errors.New("invalid otp")
	}

	conn, err := wsUpgrader.Upgrade(w, r, nil)
	if err != nil {
		return err
	}

	client := NewClient(conn, m, username)
	m.addClient(client)

	go client.readMessages()
	go client.writeMessages()

	return nil
}

func (m *Manager) setupHandlers() {
	m.handlers[SendMessageEvent] = SendMessageHandler
	m.handlers[OpenMessageEvent] = OpenMessageHandler
}

func SendMessageHandler(event Event, c *Client) error {
	sentPayload := SendMessagePayload{}

	if err := json.Unmarshal(event.Payload, &sentPayload); err != nil {
		return err
	}

	if recipient, ok := c.manager.clients[sentPayload.Recipient]; ok {
		outgoingPayload := NewMessagePayload{
			Id:      sentPayload.Id,
			Message: sentPayload.Message,
			Sender:  c.username,
			Time:    sentPayload.Time,
		}

		payload, err := json.Marshal(outgoingPayload)
		if err != nil {
			return err
		}
		outgoingEvent := Event{
			Type:    NewMessageEvent,
			Payload: payload,
		}

		recipient.egress <- outgoingEvent
		return nil
	}

	return errors.New("unable to accept recipient")
}

func OpenMessageHandler(event Event, c *Client) error {
	eventPayload := OpenMessagePayload{}

	if err := json.Unmarshal(event.Payload, &eventPayload); err != nil {
		return err
	}

	log.Println(eventPayload)
	if sender, ok := c.manager.clients[eventPayload.Sender]; ok {
		outgoingPayload := OpenedMessagePayload{
			Recipient: eventPayload.Recipient,
		}

		payload, err := json.Marshal(outgoingPayload)
		if err != nil {
			return err
		}
		outgoingEvent := Event{
			Type:    OpenedMessageEvent,
			Payload: payload,
		}
		sender.egress <- outgoingEvent
		return nil
	}

	return errors.New("unable to find sender")
}

func (m *Manager) routeEvent(event Event, c *Client) error {
	if handler, ok := m.handlers[event.Type]; ok {
		if err := handler(event, c); err != nil {
			return err
		}
		return nil
	} else {
		return errors.New("no such event type")
	}
}

func (m *Manager) addClient(client *Client) {
	m.Lock()
	defer m.Unlock()

	m.clients[client.username] = client
}

func (m *Manager) removeClient(client *Client) {
	m.Lock()
	defer m.Unlock()

	if _, ok := m.clients[client.username]; ok {
		client.conn.Close()
		delete(m.clients, client.username)
	}
}
