package controllers

import (
	"fmt"
	"net/http"

	"wishlist/auth"
	"wishlist/models"
	"wishlist/utils"
)

func CreateNote(w http.ResponseWriter, r *http.Request) {
	listID, err := utils.GetListID(w, r)
	if err != nil {
		http.Error(w, "Invalid list ID", http.StatusBadRequest)
		return
	}

	var note = &models.Note{}
	err = utils.ParseBody(r, note)
	if err != nil {
		http.Error(w, "Invalid Note", http.StatusBadRequest)
		return
	}

	userID := fmt.Sprintf("%v", r.Context().Value(auth.UserIDContextKey))
	userName := fmt.Sprintf("%v", r.Context().Value(auth.UserNameContextKey))
	groupID := r.Context().Value(auth.GroupIDContextKey).(int)

	noteID, err := models.CreateNote(groupID, listID, note, userID, userName)
	if err != nil {
		http.Error(w, "Error creating note", http.StatusInternalServerError)
	}

	utils.WriteResponse(w, noteID)
}

func UpdateNote(w http.ResponseWriter, r *http.Request) {
	noteID, err := utils.GetNoteID(w, r)
	if err != nil {
		http.Error(w, "Invalid note ID", http.StatusBadRequest)
		return
	}

	var note = &models.Note{}
	err = utils.ParseBody(r, note)
	if err != nil {
		http.Error(w, "Invalid note", http.StatusBadRequest)
		return
	}

	err = models.UpdateNote(noteID, note)
	if err != nil {
		http.Error(w, "Error updating note", http.StatusInternalServerError)
		return
	}

	utils.WriteResponse(w, noteID)
}

func DeleteNote(w http.ResponseWriter, r *http.Request) {
	noteID, err := utils.GetNoteID(w, r)
	if err != nil {
		http.Error(w, "Invalid Note ID", http.StatusBadRequest)
		return
	}

	err = models.DeleteNote(noteID)
	if err != nil {
		http.Error(w, "Error deleting note", http.StatusInternalServerError)
	}

	utils.WriteResponse(w, noteID)
}
