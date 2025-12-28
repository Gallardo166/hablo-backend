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
	SendMessageEvent = "send_message"
	NewMessageEvent  = "new_message"
)

type SendMessagePayload struct {
	Message   string    `json:"message"`
	Recipient string    `json:"recipient"`
	Time      time.Time `json:"time"`
}

type NewMessagePayload struct {
	Message string    `json:"message"`
	Sender  string    `json:"sender"`
	Time    time.Time `json:"time"`
}
