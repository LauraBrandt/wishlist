package main

import (
	"log"
	"net/http"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/mux"
	"github.com/joho/godotenv"

	"wishlist/routes"
)

const SERVER_PORT string = ":3000"

func main() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatalf("Error loading the .env file.")
	}

	r := mux.NewRouter()
	routes.RegisterListRoutes(r)
	http.Handle("/", r)

	println("Server listening on port" + SERVER_PORT + " ...")
	log.Fatal(http.ListenAndServe(SERVER_PORT, r))
}
