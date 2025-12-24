package data

import (
	"database/sql"
	"errors"
)

type Friend struct {
	Username string `json:"username"`
	ImageUrl string `json:"imageUrl"`
	Status   string `json:"status"`
}

type FriendList struct {
	Friends []Friend `json:"friends"`
}

type FriendStorage struct {
	DB *sql.DB
}

func (s FriendStorage) Get(sender string, recipient string) (*Friend, error) {
	query := `
	SELECT u.username, COALESCE(u.image_url, '')
	FROM befriends b, users u
	WHERE b.sender = $1
		AND b.recipient = $2
		AND b.recipient = u.username`

	friend := Friend{}

	err := s.DB.QueryRow(query, sender, recipient).Scan(&friend.Username, &friend.ImageUrl)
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

func (s FriendStorage) GetAll(user *User) (*FriendList, error) {
	query := `
	SELECT u.username, COALESCE(u.image_url, ''), 
					CASE WHEN b.status = 'friends' THEN 'friend'
							 WHEN b.sender = $1			   THEN 'sent request'
							 WHEN b.recipient = $1		 THEN 'received request'
																			   ELSE 'none'
					END AS status
	FROM users u
	LEFT JOIN befriends b
	ON ((b.sender = u.username AND b.recipient = $1)
			OR
			(b.sender = $1 AND b.recipient = u.username))
	WHERE u.username <> $1
		AND u.target_lang = $2
		AND u.source_lang = $3`

	rows, err := s.DB.Query(query, &user.Username, &user.SourceLang, &user.TargetLang)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	friends := FriendList{}

	for rows.Next() {
		friend := Friend{}
		err = rows.Scan(&friend.Username, &friend.ImageUrl, &friend.Status)
		if err != nil {
			return nil, err
		}

		friends.Friends = append(friends.Friends, friend)
	}

	return &friends, nil
}

func (s FriendStorage) Insert(sender string, recipient string) error {
	query := `
	INSERT INTO befriends
	VALUES ($1, $2, 'request')`

	_, err := s.DB.Exec(query, sender, recipient)
	if err != nil {
		return err
	}

	return nil
}

func (s FriendStorage) Update(sender string, recipient string) error {
	_, err := s.Get(sender, recipient)
	if err != nil {
		return err
	}

	query := `
	UPDATE befriends
	SET status='friends'
	WHERE sender = $1
		AND recipient = $2`

	_, err = s.DB.Exec(query, sender, recipient)
	if err != nil {
		return err
	}

	return nil
}

func (s FriendStorage) Delete(username string, friendName string) error {
	query := `
	DELETE FROM befriends
	WHERE (sender = $1 AND recipient = $2)
		 OR (sender = $2 AND recipient = $1)
	`

	_, err := s.DB.Exec(query, username, friendName)
	if err != nil {
		return err
	}

	return nil
}
