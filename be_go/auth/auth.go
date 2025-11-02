package auth

import (
	"context"
	"net/http"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/auth"
	"google.golang.org/api/option"
)

var Client *auth.Client

func InitAuth() error {
	app, err := firebase.NewApp(context.Background(), nil, option.WithCredentialsFile("firebase_keys.json"))
	if err != nil {
		return err
	}
	Client, err = app.Auth(context.Background())
	if err != nil {
		return err
	}

	return nil
}

func GetFirebaseUserId(w http.ResponseWriter, r *http.Request) string {
	accessKey := r.Header.Get("Firebase-Token")

	authToken, err := Client.VerifyIDToken(context.Background(), accessKey)
	if err != nil {
		http.Error(w, "Not authorized", http.StatusUnauthorized)
		return ""
	}

	return authToken.UID
}

func IsAuthorizedUser(w http.ResponseWriter, r *http.Request, userID string) bool {
	firebaseUserID := GetFirebaseUserId(w, r)
	return firebaseUserID == userID
}
