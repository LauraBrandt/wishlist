package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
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
	credentials := map[string]string{
		"type":                        os.Getenv("FIREBASE_TYPE"),
		"project_id":                  os.Getenv("FIREBASE_PROJECT_ID"),
		"private_key_id":              os.Getenv("FIREBASE_PRIVATE_KEY_ID"),
		"private_key":                 strings.ReplaceAll(os.Getenv("FIREBASE_PRIVATE_KEY"), `\n`, "\n"),
		"client_email":                os.Getenv("FIREBASE_CLIENT_EMAIL"),
		"client_id":                   os.Getenv("FIREBASE_CLIENT_ID"),
		"auth_uri":                    os.Getenv("FIREBASE_AUTH_URI"),
		"token_uri":                   os.Getenv("FIREBASE_TOKEN_URI"),
		"auth_provider_x509_cert_url": os.Getenv("FIREBASE_AUTH_PROVIDER_X509_CERT_URL"),
		"client_x509_cert_url":        os.Getenv("FIREBASE_CLIENT_X509_CERT_URL"),
		"universe_domain":             os.Getenv("FIREBASE_UNIVERSE_DOMAIN"),
	}
	for _, field := range []string{"type", "project_id", "private_key", "client_email", "token_uri"} {
		if credentials[field] == "" {
			return fmt.Errorf("missing Firebase credential %q", field)
		}
	}

	credentialsJSON, err := json.Marshal(credentials)
	if err != nil {
		return fmt.Errorf("marshal Firebase credentials: %w", err)
	}

	app, err := firebase.NewApp(context.Background(), nil, option.WithCredentialsJSON(credentialsJSON))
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
