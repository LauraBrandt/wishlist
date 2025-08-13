package routes

import (
	"github.com/gorilla/mux"

	"wishlist/controllers"
)

var RegisterListRoutes = func(r *mux.Router) {
	r.HandleFunc("/lists", controllers.GetLists).Methods("GET")
	r.HandleFunc("/lists", controllers.PostLists).Methods("POST")
	r.HandleFunc("/lists/{id:[0-9]+}", controllers.UpdateList).Methods("POST")
	r.HandleFunc("/lists/{id:[0-9]+}", controllers.DeleteList).Methods("DELETE")
}
