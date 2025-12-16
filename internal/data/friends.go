package data

import (
	"database/sql"
	"errors"
)

type Friend struct {
	Username string `json:"username"`
	ImageUrl string `json:"imageUrl"`
}

type FriendList struct {
	Friends []Friend `json:"friends"`
}

type FriendStorage struct {
	DB *sql.DB
}

func (s FriendStorage) Get(sender string, receiver string) (*Friend, error) {
	query := `
	SELECT u.username, COALESCE(u.image_url, '')
	FROM befriends b, users u
	WHERE b.user1 = $1
		AND b.user2 = $2
		AND b.user2 = u.username`

	friend := Friend{}

	err := s.DB.QueryRow(query, sender, receiver).Scan(&friend.Username, &friend.ImageUrl)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return nil, ErrRecordNotFound
		default:
			return nil, err
		}
	}

	return &friend, nil
}

func (s FriendStorage) GetAll(username string) (*FriendList, error) {
	query := `
	(SELECT u.username, u.image_url
	FROM befriends b, users u
	WHERE b.user1 = $1
	AND b.user2 = u.username
	AND b.status = 'friends')
	UNION
	(SELECT u.username, u.image_url
	FROM befriends b, users u
	WHERE b.user2 = $1
	AND b.user1 = u.username
	AND b.status = 'friends')`

	rows, err := s.DB.Query(query, username)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	friends := FriendList{}

	for rows.Next() {
		friend := Friend{}
		err = rows.Scan(&friend)
		if err != nil {
			return nil, err
		}

		friends.Friends = append(friends.Friends, friend)
	}

	return &friends, nil
}

func (s FriendStorage) Add(username string, friend string) error {
	query := `
	INSERT INTO befriends
	VALUES ($1, $2, 'request')`

	_, err := s.DB.Exec(query, username, friend)
	if err != nil {
		return err
	}

	return nil
}

func (s FriendStorage) Accept(username string, friend string) error {
	_, err := s.Get(friend, username)
	if err != nil {
		return err
	}

	query := `
	UPDATE befriends
	SET status='friends'
	WHERE user2 = $1
		AND user1 = $2`

	_, err = s.DB.Exec(query, username, friend)
	if err != nil {
		return err
	}

	return nil
}
