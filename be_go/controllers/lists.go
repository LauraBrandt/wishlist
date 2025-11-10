package controllers

import (
	"fmt"
	"net/http"

	"wishlist/auth"
	"wishlist/models"
	"wishlist/utils"
)

func GetLists(w http.ResponseWriter, r *http.Request) {
	userID := fmt.Sprintf("%v", r.Context().Value(auth.UserIDContextKey))
	lists, err := models.GetLists(userID)
	if err != nil {
		http.Error(w, "Error getting lists", http.StatusInternalServerError)
		return
	}

	utils.WriteResponse(w, lists)
}

func CreateList(w http.ResponseWriter, r *http.Request) {
	var list = &models.List{}
	err := utils.ParseBody(r, list)
	if err != nil {
		http.Error(w, "Invalid List", http.StatusBadRequest)
		return
	}

	listID, err := models.CreateList(list)
	if err != nil {
		http.Error(w, "Error creating list", http.StatusInternalServerError)
	}

	utils.WriteResponse(w, listID)
}

func UpdateList(w http.ResponseWriter, r *http.Request) {
	listID, err := utils.GetListID(w, r)
	if err != nil {
		http.Error(w, "Invalid list ID", http.StatusBadRequest)
		return
	}

	var list = &models.List{}
	err = utils.ParseBody(r, list)
	if err != nil {
		http.Error(w, "Invalid List", http.StatusBadRequest)
		return
	}

	err = models.UpdateList(listID, list)
	if err != nil {
		http.Error(w, "Error updating list", http.StatusInternalServerError)
		return
	}

	utils.WriteResponse(w, listID)
}

func DeleteList(w http.ResponseWriter, r *http.Request) {
	listID, err := utils.GetListID(w, r)
	if err != nil {
		http.Error(w, "Invalid list ID", http.StatusBadRequest)
		return
	}

	err = models.DeleteList(listID)
	if err != nil {
		http.Error(w, "Error deleting list", http.StatusInternalServerError)
	}

	utils.WriteResponse(w, listID)
}
