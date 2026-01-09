package data

import (
	"database/sql"
	"errors"
)

var (
	ErrRecordNotFound = errors.New("record not found")
)

type Storage struct {
	Languages LanguageStorage
	Users     UserStorage
	Tokens    TokenStorage
	Friends   FriendStorage
	Messages  MessageStorage
}

func NewStorages(db *sql.DB) Storage {
	return Storage{
		Languages: LanguageStorage{DB: db},
		Users:     UserStorage{DB: db},
		Tokens:    TokenStorage{DB: db},
		Friends:   FriendStorage{DB: db},
		Messages:  MessageStorage{DB: db},
	}
}
