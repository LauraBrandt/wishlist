package models

import "wishlist/db"

type Note struct {
	ID       int    `json:"id"`
	GroupID  int    `json:"group_id"`
	ListID   int    `json:"list_id"`
	UserID   string `json:"user_id"`
	UserName string `json:"user_name"`
	Text     string `json:"text"`
}

func GetNote(id int) (*Note, error) {
	var note Note
	row := db.Database.QueryRow("SELECT id, list_id, user_id, user_name, text FROM notes where id = ?", id)
	err := row.Scan(&note.ID, &note.ListID, &note.UserID, &note.UserName, &note.Text)
	if err != nil {
		return nil, err
	}
	return &note, nil
}

func GetNotesForList(listID int) ([]*Note, error) {
	query := "SELECT id, list_id, user_id, user_name, text FROM notes WHERE list_id = ?"
	rows, err := db.Database.Query(query, listID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notes = make([]*Note, 0)
	for rows.Next() {
		var note Note
		err = rows.Scan(&note.ID, &note.ListID, &note.UserID, &note.UserName, &note.Text)
		if err != nil {
			return nil, err
		}
		notes = append(notes, &note)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return notes, nil
}

func CreateNote(groupID int, listID int, note *Note, userID string, userName string) (int64, error) {
	result, err := db.Database.Exec(
		"INSERT INTO notes (group_id, list_id, user_id, user_name, text) VALUES (?, ?, ?, ?, ?)",
		groupID,
		listID,
		userID,
		userName,
		note.Text,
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

func UpdateNote(noteID int, updatedNote *Note) error {
	_, err := db.Database.Exec("UPDATE notes SET text = ? WHERE id=?", updatedNote.Text, noteID)
	if err != nil {
		return err
	}

	return nil
}

func DeleteNote(noteID int) error {
	_, err := db.Database.Exec("DELETE FROM notes WHERE id=?", noteID)
	if err != nil {
		return err
	}

	return nil
}
