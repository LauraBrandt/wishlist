package routes

import (
	"github.com/gorilla/mux"

	"wishlist/auth"
	"wishlist/controllers"
)

var RegisterListRoutes = func(r *mux.Router) {
	r.Use(auth.RequireUser)
	listsRouter := r.PathPrefix("/lists").Subrouter()
	listsRouter.HandleFunc("/", controllers.GetLists).Methods("GET")
	listsRouter.HandleFunc("/", controllers.CreateList).Methods("POST")
	listRouter := listsRouter.PathPrefix("/{id:[0-9]+}").Subrouter()
	listRouter.Use(auth.RequireUserAccessToList)
	listRouter.HandleFunc("/", controllers.UpdateList).Methods("POST")
	listRouter.HandleFunc("/", controllers.DeleteList).Methods("DELETE")
}
