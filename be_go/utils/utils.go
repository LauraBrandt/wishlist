package utils

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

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

func GetID(w http.ResponseWriter, r *http.Request) (int, error) {
	vars := mux.Vars(r)
	idStr := vars["id"]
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
	err = json.NewEncoder(w).Encode(res)
	if err != nil {
		http.Error(w, "Error writing response", http.StatusInternalServerError)
	}
}
