package models

import (
	"strings"
	"wishlist/db"
)

type Item struct {
	ID          int    `json:"id"`
	GroupID     int    `json:"group_id"`
	ListID      int    `json:"list_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	IsBought    bool   `json:"is_bought,omitempty"`
}

func GetItemsForList(listID int, canViewIsBought bool) ([]*Item, error) {
	query := "SELECT id, list_id, name, description FROM items WHERE list_id = ?"
	if canViewIsBought {
		query = "SELECT id, list_id, name, description, is_bought FROM items WHERE list_id = ?"
	}
	rows, err := db.Database.Query(query, listID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items = make([]*Item, 0)
	for rows.Next() {
		var item Item
		if canViewIsBought {
			err = rows.Scan(&item.ID, &item.ListID, &item.Name, &item.Description, &item.IsBought)
		} else {
			err = rows.Scan(&item.ID, &item.ListID, &item.Name, &item.Description)
		}
		if err != nil {
			return nil, err
		}
		items = append(items, &item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}

func CreateItems(groupID int, listID int, items []Item) (int64, error) {
	sqlStr := "INSERT INTO items(group_id, list_id, name, description, is_bought) VALUES "
	vals := []interface{}{}

	for _, item := range items {
		sqlStr += "(?, ?, ?, ?, ?),"
		vals = append(vals, groupID, listID, item.Name, item.Description, false)
	}
	sqlStr = strings.TrimSuffix(sqlStr, ",")

	stmt, err := db.Database.Prepare(sqlStr)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	result, err := stmt.Exec(vals...)
	if err != nil {
		return 0, err
	}
	numItemsInserted, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}

	return numItemsInserted, nil
}

func UpdateItem(itemID int, updatedItem *Item) error {
	_, err := db.Database.Exec("UPDATE items SET name = ?, description = ? WHERE id=?", updatedItem.Name, updatedItem.Description, itemID)
	if err != nil {
		return err
	}

	return nil
}

func UpdateItemIsBought(itemID int, updatedItem *Item) error {
	_, err := db.Database.Exec("UPDATE items SET is_bought = ? WHERE id = ?", updatedItem.IsBought, itemID)
	if err != nil {
		return err
	}

	return nil
}

func DeleteItem(itemID int) error {
	_, err := db.Database.Exec("DELETE FROM items WHERE id = ?", itemID)
	if err != nil {
		return err
	}

	return nil
}
