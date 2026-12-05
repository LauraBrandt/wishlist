package main

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	"github.com/rs/cors"

	"wishlist/auth"
	"wishlist/db"
	"wishlist/routes"
)

const SERVER_PORT string = ":3001"

// go run .
func main() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	err = db.InitDB()
	if err != nil {
		log.Fatal(err)
	}

	err = auth.InitAuth()
	if err != nil {
		log.Fatal(err)
	}

	r := mux.NewRouter()
	routes.RegisterListRoutes(r)
	http.Handle("/", r)

	handler := cors.AllowAll().Handler(r) // TODO - restrict access

	println("Server listening on port" + SERVER_PORT + " ...")
	log.Fatal(http.ListenAndServe(SERVER_PORT, handler))
}
