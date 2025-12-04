package models

import (
	"wishlist/db"
)

type List struct {
	ID           int     `json:"id"`
	GroupID      int     `json:"group_id"`
	Name         string  `json:"name"`
	OwnerUserID  string  `json:"owner_user_id"`
	OwnerCanView bool    `json:"owner_can_view"`
	Items        []*Item `json:"items"`
	Notes        []*Note `json:"notes"`
}

func GetLists(groupID int, userID string) ([]*List, error) {
	rows, err := db.Database.Query("SELECT id, name, owner_user_id, owner_can_view FROM lists WHERE group_id = ?", groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var lists = make([]*List, 0)
	for rows.Next() {
		var list List
		err = rows.Scan(&list.ID, &list.Name, &list.OwnerUserID, &list.OwnerCanView)
		if err != nil {
			return nil, err
		}
		lists = append(lists, &list)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	err = populateLists(lists, userID)
	if err != nil {
		return nil, err
	}

	return lists, nil
}

func GetList(id int) (*List, error) {
	var list List
	row := db.Database.QueryRow("SELECT id, name, owner_user_id, owner_can_view FROM lists where id = ?", id)
	err := row.Scan(&list.ID, &list.Name, &list.OwnerUserID, &list.OwnerCanView)
	if err != nil {
		return nil, err
	}
	return &list, nil
}

func CreateList(groupID int, list *List) (int64, error) {
	result, err := db.Database.Exec(
		"INSERT INTO lists (group_id, name, owner_user_id, owner_can_view) VALUES (?, ?, ?, ?)",
		groupID,
		list.Name,
		list.OwnerUserID,
		list.OwnerCanView,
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

func UpdateList(listID int, updatedList *List) error {
	_, err := db.Database.Exec("UPDATE lists SET name = ?, owner_can_view = ? WHERE id=?", updatedList.Name, updatedList.OwnerCanView, listID)
	if err != nil {
		return err
	}

	return nil
}

func DeleteList(listID int) error {
	_, err := db.Database.Exec("DELETE FROM lists WHERE id=?", listID)
	if err != nil {
		return err
	}

	_, err = db.Database.Exec("DELETE FROM items WHERE list_id=?", listID)
	if err != nil {
		return err
	}

	_, err = db.Database.Exec("DELETE FROM notes WHERE list_id=?", listID)
	if err != nil {
		return err
	}

	return nil
}

func populateLists(lists []*List, userID string) error {
	for _, list := range lists {
		canViewStatus := (userID != list.OwnerUserID) || list.OwnerCanView
		itemsForList, err := GetItemsForList(list.ID, canViewStatus)
		if err != nil {
			return err
		}
		list.Items = itemsForList

		if canViewStatus {
			notesForList, err := GetNotesForList(list.ID)
			if err != nil {
				return err
			}
			list.Notes = notesForList
		}
	}

	return nil
}
