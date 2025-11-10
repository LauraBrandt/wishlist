package utils

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

var listIDKey = "list_id"
var itemIDKey = "item_id"
var noteIDKey = "note_id"

func ParseBody(r *http.Request, obj any) error {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), obj)
	if err != nil {
		return err
	}
	return nil
}

func GetListID(w http.ResponseWriter, r *http.Request) (int, error) {
	return GetID(w, r, listIDKey)
}

func GetItemID(w http.ResponseWriter, r *http.Request) (int, error) {
	return GetID(w, r, itemIDKey)
}

func GetNoteID(w http.ResponseWriter, r *http.Request) (int, error) {
	return GetID(w, r, noteIDKey)
}

func GetID(w http.ResponseWriter, r *http.Request, key string) (int, error) {
	vars := mux.Vars(r)
	idStr := vars[key]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return -1, err
	}
	return id, nil
}

func WriteResponse(w http.ResponseWriter, obj any) {
	res, err := json.Marshal(obj)
	if err != nil {
		http.Error(w, "Error parsing response", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(res)
}
