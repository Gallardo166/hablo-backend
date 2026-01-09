package main

import (
	"encoding/json"
	"time"
)

type Event struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

type EventHandler func(event Event, c *Client) error

const (
	SendMessageEvent   = "send_message"
	NewMessageEvent    = "new_message"
	OpenMessageEvent   = "open_message"   // recipient sends to ws connection when recipient opens message
	OpenedMessageEvent = "opened_message" // ws connection sends to sender when recipient opens message
)

type SendMessagePayload struct {
	Id        int       `json:"id"`
	Message   string    `json:"message"`
	Recipient string    `json:"recipient"`
	Time      time.Time `json:"time"`
}

type NewMessagePayload struct {
	Id      int       `json:"id"`
	Message string    `json:"message"`
	Sender  string    `json:"sender"`
	Time    time.Time `json:"time"`
}

type OpenMessagePayload struct {
	Recipient string `json:"recipient"`
	Sender    string `json:"sender"`
}

type OpenedMessagePayload struct {
	Recipient string `json:"recipient"`
}
