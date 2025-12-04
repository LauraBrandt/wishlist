package auth

import (
	"context"
	"net/http"
	"wishlist/models"
	"wishlist/utils"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/auth"
	"google.golang.org/api/option"
)

var client *auth.Client

type contextKey int

const (
	UserIDContextKey   contextKey = iota
	UserNameContextKey contextKey = iota
	GroupIDContextKey  contextKey = iota
	ListContextKey     contextKey = iota
	NoteContextKey     contextKey = iota
)

func InitAuth() error {
	app, err := firebase.NewApp(context.Background(), nil, option.WithCredentialsFile("firebase_keys.json"))
	if err != nil {
		return err
	}
	client, err = app.Auth(context.Background())
	if err != nil {
		return err
	}

	return nil
}

func RequireUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		accessKey := r.Header.Get("Firebase-Token")

		authToken, err := client.VerifyIDToken(context.Background(), accessKey)
		if err != nil || authToken == nil {
			http.Error(w, "Not authorized", http.StatusUnauthorized)
			return
		}

		groupID, err := models.GetGroupIDForUser(authToken.UID)
		if err != nil {
			http.Error(w, "Not authorized", http.StatusUnauthorized)
			return
		}

		r = r.WithContext(context.WithValue(r.Context(), UserIDContextKey, authToken.UID))
		r = r.WithContext(context.WithValue(r.Context(), UserNameContextKey, authToken.Claims["name"]))
		r = r.WithContext(context.WithValue(r.Context(), GroupIDContextKey, groupID))

		next.ServeHTTP(w, r)
	})
}

func RequireUserAccessToList(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		listID, err := utils.GetListID(w, r)
		if err != nil {
			http.Error(w, "Invalid List ID", http.StatusBadRequest)
			return
		}

		list, err := models.GetList(listID)
		if err != nil {
			http.Error(w, "List not found", http.StatusBadRequest)
			return
		}

		authUID := r.Context().Value(UserIDContextKey)
		if authUID != list.OwnerUserID {
			http.Error(w, "Not authorized", http.StatusUnauthorized)
			return
		}

		r = r.WithContext(context.WithValue(r.Context(), ListContextKey, list))

		next.ServeHTTP(w, r)
	})
}

func RequireStatusAccessToList(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		listID, err := utils.GetListID(w, r)
		if err != nil {
			http.Error(w, "Invalid List ID", http.StatusBadRequest)
			return
		}

		list, err := models.GetList(listID)
		if err != nil {
			http.Error(w, "List not found", http.StatusBadRequest)
			return
		}

		authUID := r.Context().Value(UserIDContextKey)
		if authUID == list.OwnerUserID && !list.OwnerCanView {
			http.Error(w, "Not authorized", http.StatusUnauthorized)
			return
		}

		r = r.WithContext(context.WithValue(r.Context(), ListContextKey, list))

		next.ServeHTTP(w, r)
	})
}

func RequireUserAccessToNote(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		noteID, err := utils.GetNoteID(w, r)
		if err != nil {
			http.Error(w, "Invalid Note ID", http.StatusBadRequest)
			return
		}

		note, err := models.GetNote(noteID)
		if err != nil {
			http.Error(w, "Note not found", http.StatusBadRequest)
			return
		}

		authUID := r.Context().Value(UserIDContextKey)
		if authUID != note.UserID {
			http.Error(w, "Not authorized", http.StatusUnauthorized)
			return
		}

		r = r.WithContext(context.WithValue(r.Context(), NoteContextKey, note))

		next.ServeHTTP(w, r)
	})
}
