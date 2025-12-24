package data

import (
	"crypto/sha256"
	"database/sql"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type User struct {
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

func (s UserStorage) GetUsers() (*[]User, error) {
	query := `
	SELECT u.username, COALESCE(u.image_url, '')
	FROM users u`

	rows, err := s.DB.Query(query)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	users := []User{}

	for rows.Next() {
		user := User{}
		err = rows.Scan(&user.Username, &user.ImageUrl)
		if err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	return &users, nil
}

func (s UserStorage) Insert(user *User) error {
	query := `
		INSERT INTO users (username, password, source_lang, target_lang, streak, last_active_date)
		VALUES ($1, $2, $3, $4, 1, NOW())
		RETURNING streak, last_active_date`

	args := []any{user.Username, user.Password.hash, user.SourceLang, user.TargetLang}

	err := s.DB.QueryRow(query, args...).Scan(&user.Streak, &user.LastActiveDate)
	if err != nil {
		return err
	}

	return nil
}

func (s UserStorage) GetByUsername(username string) (*User, error) {
	query := `
	SELECT password FROM users WHERE username = $1`

	user := User{
		Username: username,
	}

	err := s.DB.QueryRow(query, username).Scan(&user.Password.hash)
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
		SELECT username, password, COALESCE(image_url, ''), source_lang, target_lang, streak, last_active_date
		FROM users u, tokens t
		WHERE u.username = t.t_user
		AND t.hash = $1
		AND t.expiry > $2`

	args := []any{tokenHash[:], time.Now()}

	var user User

	err := s.DB.QueryRow(query, args...).Scan(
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
