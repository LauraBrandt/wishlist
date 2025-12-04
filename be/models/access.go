package models

import "wishlist/db"

type Access struct {
	ID      int    `json:"id"`
	GroupID int    `json:"group_id"`
	UserID  string `json:"user_id"`
}

func GetGroupIDForUser(userID string) (int64, error) {
	var groupID int64
	row := db.Database.QueryRow("SELECT group_id FROM access where user_id = ?", userID)
	err := row.Scan(&groupID)
	if err != nil {
		return -1, err
	}
	return groupID, nil
}

func CreateAccess(groupID int, userID string) (int64, error) {
	result, err := db.Database.Exec(
		"INSERT INTO access (group_id, user_id) VALUES (?, ?)",
		groupID,
		userID,
	)

	if err != nil {
		return -1, err
	}

	ID, err := result.LastInsertId()
	if err != nil {
		return -1, err
	}

	return ID, nil
}
