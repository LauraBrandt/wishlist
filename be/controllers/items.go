package controllers

import (
	"net/http"

	"wishlist/auth"
	"wishlist/models"
	"wishlist/utils"
)

func CreateItems(w http.ResponseWriter, r *http.Request) {
	listID, err := utils.GetListID(w, r)
	if err != nil {
		http.Error(w, "Invalid list ID", http.StatusBadRequest)
		return
	}

	var items = &[]models.Item{}
	err = utils.ParseBody(r, items)
	if err != nil {
		http.Error(w, "Invalid Items", http.StatusBadRequest)
		return
	}

	groupID := r.Context().Value(auth.GroupIDContextKey).(int)

	numItemsInserted, err := models.CreateItems(groupID, listID, *items)
	if err != nil {
		http.Error(w, "Error creating items", http.StatusInternalServerError)
	}

	utils.WriteResponse(w, numItemsInserted)
}

func UpdateItem(w http.ResponseWriter, r *http.Request) {
	itemID, err := utils.GetItemID(w, r)
	if err != nil {
		http.Error(w, "Invalid item ID", http.StatusBadRequest)
		return
	}

	var item = &models.Item{}
	err = utils.ParseBody(r, item)
	if err != nil {
		http.Error(w, "Invalid item", http.StatusBadRequest)
		return
	}

	err = models.UpdateItem(itemID, item)
	if err != nil {
		http.Error(w, "Error updating item", http.StatusInternalServerError)
		return
	}

	utils.WriteResponse(w, itemID)
}

func UpdateItemIsBought(w http.ResponseWriter, r *http.Request) {
	itemID, err := utils.GetItemID(w, r)
	if err != nil {
		http.Error(w, "Invalid item ID", http.StatusBadRequest)
		return
	}

	var item = &models.Item{}
	err = utils.ParseBody(r, item)
	if err != nil {
		http.Error(w, "Invalid item", http.StatusBadRequest)
		return
	}

	err = models.UpdateItemIsBought(itemID, item)
	if err != nil {
		http.Error(w, "Error updating item", http.StatusInternalServerError)
		return
	}

	utils.WriteResponse(w, itemID)
}

func DeleteItem(w http.ResponseWriter, r *http.Request) {
	itemID, err := utils.GetItemID(w, r)
	if err != nil {
		http.Error(w, "Invalid item ID", http.StatusBadRequest)
		return
	}

	err = models.DeleteItem(itemID)
	if err != nil {
		http.Error(w, "Error deleting item", http.StatusInternalServerError)
	}

	utils.WriteResponse(w, itemID)
}
