package models

import (
	"wishlist/db"
)

type List struct {
	ID           int     `json:"id"`
	Name         string  `json:"name"`
	OwnerID      string  `json:"owner_id"`
	OwnerCanView bool    `json:"owner_can_view"`
	Items        []*Item `json:"items"`
	Notes        []*Note `json:"notes"`
}

func GetLists(userID string) ([]*List, error) {
	rows, err := db.Database.Query("SELECT id, name, owner_id, owner_can_view FROM lists")

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var lists = make([]*List, 0)
	for rows.Next() {
		var list List
		err = rows.Scan(&list.ID, &list.Name, &list.OwnerID, &list.OwnerCanView)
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

func GetList(id int) (List, error) {
	var list List
	row := db.Database.QueryRow("SELECT id, name, owner_id, owner_can_view FROM lists where id = ?", id)
	err := row.Scan(&list.ID, &list.Name, &list.OwnerID, &list.OwnerCanView)
	if err != nil {
		return list, err
	}
	return list, nil
}

func CreateList(list *List) (*List, error) {
	result, err := db.Database.Exec(
		"INSERT INTO lists (name, owner_id, owner_can_view) VALUES (?, ?, ?)",
		list.Name,
		list.OwnerID,
		list.OwnerCanView,
	)

	if err != nil {
		return nil, err
	}

	lastInsertID, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	list.ID = int(lastInsertID)

	return list, nil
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

	return nil
}

func populateLists(lists []*List, userID string) error {
	for _, list := range lists {
		canViewIsBought := userID != list.OwnerID || list.OwnerCanView
		itemsForList, err := GetItemsForList(list.ID, canViewIsBought)
		if err != nil {
			return err
		}
		list.Items = itemsForList
	}

	return nil
}
