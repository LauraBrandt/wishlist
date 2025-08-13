package controllers

import (
	"fmt"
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

func PostLists(w http.ResponseWriter, r *http.Request) {
	fmt.Printf("in POST 1")
	postBody := struct {
		Lists []*models.List `json:"lists"`
	}{}
	err := utils.ParseBody(r, postBody)
	if err != nil {
		http.Error(w, "Invalid Lists", http.StatusBadRequest)
		return
	}

	newLists, err := models.CreateLists(postBody.Lists)
	if err != nil {
		http.Error(w, "Error creating lists", http.StatusInternalServerError)
	}

	utils.WriteResponse(w, newLists)
}

func UpdateList(w http.ResponseWriter, r *http.Request) {
	fmt.Printf("in POST 1")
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

	err = models.DeleteList(ID)
	if err != nil {
		http.Error(w, "Error deleting list", http.StatusInternalServerError)
	}

	utils.WriteResponse(w, ID)
}
