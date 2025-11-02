package controllers

import (
	"net/http"

	"wishlist/auth"
	"wishlist/models"
	"wishlist/utils"
)

func GetLists(w http.ResponseWriter, r *http.Request) {
	lists, err := models.GetLists()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	utils.WriteResponse(w, lists)
}

func PostList(w http.ResponseWriter, r *http.Request) {
	var list = &models.List{}
	err := utils.ParseBody(r, list)
	if err != nil {
		http.Error(w, "Invalid Lists", http.StatusBadRequest)
		return
	}

	newList, err := models.CreateList(list)
	if err != nil {
		http.Error(w, "Error creating lists", http.StatusInternalServerError)
	}

	utils.WriteResponse(w, newList)
}

func UpdateList(w http.ResponseWriter, r *http.Request) {
	ID, err := utils.GetID(w, r)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var list = &models.List{}
	err = utils.ParseBody(r, list)
	if err != nil {
		http.Error(w, "Invalid List", http.StatusBadRequest)
		return
	}

	updatedList := models.UpdateList(ID, list)

	utils.WriteResponse(w, updatedList)
}

func DeleteList(w http.ResponseWriter, r *http.Request) {
	ID, err := utils.GetID(w, r)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	list, err := models.GetList(ID)
	if err != nil {
		http.Error(w, "List not found", http.StatusBadRequest)
		return
	}

	if !auth.IsAuthorizedUser(w, r, list.OwnerId) {
		http.Error(w, "Not authorized", http.StatusUnauthorized)
		return
	}

	err = models.DeleteList(ID)
	if err != nil {
		http.Error(w, "Error deleting list", http.StatusInternalServerError)
	}

	utils.WriteResponse(w, ID)
}
