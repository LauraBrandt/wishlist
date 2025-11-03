package controllers

import (
	"net/http"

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

func CreateList(w http.ResponseWriter, r *http.Request) {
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

	err = models.UpdateList(ID, list)
	if err != nil {
		http.Error(w, "Error updating list", http.StatusInternalServerError)
		return
	}

	utils.WriteResponse(w, list)
}

func DeleteList(w http.ResponseWriter, r *http.Request) {
	ID, err := utils.GetID(w, r)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	err = models.DeleteList(ID)
	if err != nil {
		http.Error(w, "Error deleting list", http.StatusInternalServerError)
	}

	utils.WriteResponse(w, ID)
}
