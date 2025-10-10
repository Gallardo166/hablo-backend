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
}

func NewStorages(db *sql.DB) Storage {
	return Storage{
		Languages: LanguageStorage{DB: db},
	}
}
