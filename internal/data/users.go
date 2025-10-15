package data

import (
	"crypto/sha256"
	"database/sql"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID             int       `json:"id"`
	Email          string    `json:"email"`
	Username       string    `json:"username"`
	Password       password  `json:"-"`
	ImageUrl       string    `json:"imageUrl"`
	SourceLang     string    `json:"sourceLang"`
	TargetLang     string    `json:"targetLang"`
	Streak         int       `json:"streak"`
	LastActiveDate time.Time `json:"lastActiveDate"`
}

type password struct {
	plaintext *string
	hash      []byte
}

func (p *password) Set(plaintextPassword string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(plaintextPassword), 12)
	if err != nil {
		return err
	}

	p.plaintext = &plaintextPassword
	p.hash = hash

	return nil
}

func (p *password) Match(plaintextPassword string) (bool, error) {
	err := bcrypt.CompareHashAndPassword(p.hash, []byte(plaintextPassword))
	if err != nil {
		switch {
		case errors.Is(err, bcrypt.ErrMismatchedHashAndPassword):
			return false, nil
		default:
			return false, err
		}
	}

	return true, nil
}

type UserStorage struct {
	DB *sql.DB
}

func (s UserStorage) Insert(user *User) error {
	query := `
		INSERT INTO users (email, username, password, source_lang, target_lang, streak, last_active_date)
		VALUES ($1, $2, $3, $4, $5, 1, NOW())
		RETURNING id, streak, last_active_date`

	args := []any{user.Email, user.Username, user.Password.hash, user.SourceLang, user.TargetLang}

	err := s.DB.QueryRow(query, args...).Scan(&user.ID, &user.Streak, &user.LastActiveDate)
	if err != nil {
		return err
	}

	return nil
}

func (s UserStorage) GetByEmail(email string) (*User, error) {
	query := `
	SELECT id, email, password FROM users WHERE email = $1`

	var user User

	err := s.DB.QueryRow(query, email).Scan(&user.ID, &user.Email, &user.Password.hash)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return nil, ErrRecordNotFound
		default:
			return nil, err
		}
	}

	return &user, nil
}

func (s UserStorage) GetByToken(tokenPlainText string) (*User, error) {
	tokenHash := sha256.Sum256([]byte(tokenPlainText))

	query := `
		SELECT id, email, username, password, COALESCE(image_url, ''), source_lang, target_lang, streak, last_active_date
		FROM users u, tokens t
		WHERE u.id = t.user_id
		AND t.hash = $1
		AND t.expiry > $2`

	args := []any{tokenHash[:], time.Now()}

	var user User

	err := s.DB.QueryRow(query, args...).Scan(
		&user.ID,
		&user.Email,
		&user.Username,
		&user.Password.hash,
		&user.ImageUrl,
		&user.SourceLang,
		&user.TargetLang,
		&user.Streak,
		&user.LastActiveDate,
	)

	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return nil, ErrRecordNotFound
		default:
			return nil, err
		}
	}

	return &user, nil
}
