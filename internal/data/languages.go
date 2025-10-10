package data

import (
	"database/sql"
	"errors"
)

type Language struct {
	Name string `json:"name"`
}

type LanguageList struct {
	Names []string `json:"names"`
}

type LanguageStorage struct {
	DB *sql.DB
}

func (s LanguageStorage) Get(language Language) (*Language, error) {
	query := `
		SELECT * FROM languages
			WHERE name = $1`

	l := &Language{}

	err := s.DB.QueryRow(query, language.Name).Scan(&l.Name)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return nil, ErrRecordNotFound
		default:
			return nil, err
		}
	}

	return l, nil
}

func (s LanguageStorage) GetAll() (*LanguageList, error) {
	query := `
		SELECT * FROM languages
			ORDER BY name ASC
	`

	rows, err := s.DB.Query(query)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	ls := LanguageList{}

	for rows.Next() {
		l := ""
		err = rows.Scan(&l)
		if err != nil {
			return nil, err
		}

		ls.Names = append(ls.Names, l)
	}

	return &ls, nil
}

func (s LanguageStorage) Insert(language Language) error {
	query := `
		INSERT INTO languages
		VALUES ($1)`

	_, err := s.DB.Exec(query, language.Name)
	if err != nil {
		return err
	}

	return nil
}

func (s LanguageStorage) Update(oldLang Language, newLang Language) error {
	_, err := s.Get(oldLang)
	if err != nil {
		return err
	}

	query := `
		UPDATE languages SET name = $1
			WHERE name = $2`

	_, err = s.DB.Exec(query, newLang.Name, oldLang.Name)
	if err != nil {
		return err
	}

	return nil
}

func (s LanguageStorage) Delete(language Language) error {
	_, err := s.Get(language)
	if err != nil {
		return err
	}

	query := `
		DELETE FROM languages
			WHERE name = $1`

	_, err = s.DB.Exec(query, language.Name)
	if err != nil {
		return err
	}

	return nil
}
