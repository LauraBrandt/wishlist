package models

import (
	"strings"
	"wishlist/db"
)

type Item struct {
	ListID      int    `json:"list_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	IsBought    bool   `json:"is_bought"`
}

func CreateItems(listID int, items []Item) ([]Item, error) {
	sqlStr := "INSERT INTO items(list_id, name, description, is_bought) VALUES "
	vals := []interface{}{}

	for _, item := range items {
		sqlStr += "(?, ?, ?, ?),"
		vals = append(vals, item.ListID, item.Name, item.Description, item.IsBought)
	}
	sqlStr = strings.TrimSuffix(sqlStr, ",")

	stmt, err := db.Database.Prepare(sqlStr)
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	_, err = stmt.Exec(vals...)
	if err != nil {
		return nil, err
	}

	return items, nil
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
