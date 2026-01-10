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
	SendRequestEvent   = "send_request"
	NewRequestEvent    = "new_request"
	AcceptRequestEvent = "accept_request"
	AddFriendEvent     = "add_friend"
	RemoveFriendEvent  = "remove_friend"
	RemovedFriendEvent = "removed_friend"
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

type IncomingPayload struct {
	EventSender    string `json:"eventSender"`
	EventRecipient string `json:"eventRecipient"`
}

type OutgoingPayload struct {
	EventSender string `json:"eventSender"`
}
