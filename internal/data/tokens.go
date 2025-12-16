package data

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base32"
	"time"
)

type Token struct {
	Plaintext string    `json:"token"`
	Hash      []byte    `json:"-"`
	Username  string    `json:"-"`
	Expiry    time.Time `json:"expiry"`
}

type TokenStorage struct {
	DB *sql.DB
}

func (s TokenStorage) New(username string, ttl time.Duration) (*Token, error) {
	token := Token{
		Username: username,
		Expiry:   time.Now().Add(ttl),
	}

	randomBytes := make([]byte, 16)
	_, err := rand.Read(randomBytes)
	if err != nil {
		return nil, err
	}

	token.Plaintext = base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(randomBytes)

	hash := sha256.Sum256([]byte(token.Plaintext))
	token.Hash = hash[:]

	err = s.Insert(token)
	if err != nil {
		return nil, err
	}

	return &token, err
}

func (s TokenStorage) Insert(token Token) error {
	query := `
	INSERT INTO tokens
	VALUES ($1, $2, $3)`

	args := []any{token.Hash, token.Username, token.Expiry}

	_, err := s.DB.Exec(query, args...)

	return err
}

func (s TokenStorage) Delete(username string) error {
	query := `
	DELETE FROM tokens
	WHERE t_user = $1`

	_, err := s.DB.Exec(query, username)

	return err
}
