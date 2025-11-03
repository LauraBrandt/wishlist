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
	userIDContextKey contextKey = iota
	listContextKey   contextKey = iota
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

		r = r.WithContext(context.WithValue(r.Context(), userIDContextKey, authToken.UID))

		next.ServeHTTP(w, r)
	})
}

func RequireUserAccessToList(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ID, err := utils.GetID(w, r)
		if err != nil {
			http.Error(w, "Invalid List ID", http.StatusBadRequest)
			return
		}

		list, err := models.GetList(ID)
		if err != nil {
			http.Error(w, "List not found", http.StatusBadRequest)
			return
		}

		authUID := r.Context().Value(userIDContextKey)
		if authUID != list.OwnerId {
			http.Error(w, "Not authorized", http.StatusUnauthorized)
			return
		}

		r = r.WithContext(context.WithValue(r.Context(), listContextKey, list))

		next.ServeHTTP(w, r)
	})
}
