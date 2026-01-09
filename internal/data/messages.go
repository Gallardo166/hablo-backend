package data

import (
	"database/sql"
	"time"
)

type Message struct {
	Content   string    `json:"content"`
	Sender    string    `json:"sender"`
	Recipient string    `json:"recipient"`
	Time      time.Time `json:"time"`
	Opened    bool      `json:"opened"`
}

type UserMessage struct {
	ID         int       `json:"id"`
	Content    string    `json:"content"`
	FriendName string    `json:"friendname"`
	Role       string    `json:"role"`
	Time       time.Time `json:"time"`
	Opened     bool      `json:"opened"`
}

type UserMessageList = []UserMessage

type MessageStorage struct {
	DB *sql.DB
}

func (s MessageStorage) GetAll(username string) (*UserMessageList, error) {
	query := `
	(SELECT m.id, m.content, m.recipient, 'sender', m.time, m.opened
	FROM messages m
	WHERE sender = $1)
	UNION
	(SELECT m.id, m.content, m.sender, 'recipient', m.time, m.opened
	FROM messages m
	WHERE recipient = $1)
	`

	rows, err := s.DB.Query(query, username)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	ms := UserMessageList{}

	for rows.Next() {
		m := UserMessage{}
		err = rows.Scan(&m.ID, &m.Content, &m.FriendName, &m.Role, &m.Time, &m.Opened)
		if err != nil {
			return nil, err
		}
		ms = append(ms, m)
	}
	return &ms, nil
}

func (s MessageStorage) Insert(message *Message) (*UserMessage, error) {
	query := `
	INSERT INTO messages (content, sender, recipient, time, opened)
	VALUES ($1, $2, $3, $4, $5)
	RETURNING id
	`

	args := []any{message.Content, message.Sender, message.Recipient, message.Time, message.Opened}
	userMessage := UserMessage{
		Content:    message.Content,
		FriendName: message.Recipient,
		Role:       "sender",
		Time:       message.Time,
		Opened:     message.Opened,
	}

	err := s.DB.QueryRow(query, args...).Scan(&userMessage.ID)
	if err != nil {
		return nil, err
	}

	return &userMessage, nil
}

func (s MessageStorage) Update(username string, friendname string) error {
	query := `
	UPDATE messages
	SET opened = true
	WHERE recipient = $1
		AND sender = $2
	`

	_, err := s.DB.Exec(query, username, friendname)
	if err != nil {
		return err
	}

	return nil
}
