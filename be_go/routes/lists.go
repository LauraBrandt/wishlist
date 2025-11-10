package routes

import (
	"net/http"

	"github.com/gorilla/mux"

	"wishlist/auth"
	"wishlist/controllers"
)

var RegisterListRoutes = func(r *mux.Router) {
	r.Use(auth.RequireUser)
	r.HandleFunc("/lists", controllers.GetLists).Methods("GET")
	r.HandleFunc("/lists", controllers.CreateList).Methods("POST")

	r.Handle("/lists/{list_id:[0-9]+}", auth.RequireUserAccessToList(http.HandlerFunc(controllers.UpdateList))).Methods("POST")
	r.Handle("/lists/{list_id:[0-9]+}", auth.RequireUserAccessToList(http.HandlerFunc(controllers.DeleteList))).Methods("DELETE")

	r.Handle("/lists/{list_id:[0-9]+}/items", auth.RequireUserAccessToList(http.HandlerFunc(controllers.CreateItems))).Methods("POST")
	r.Handle("/lists/{list_id:[0-9]+}/items/{item_id:[0-9]+}", auth.RequireUserAccessToList(http.HandlerFunc(controllers.UpdateItem))).Methods("POST")
	r.Handle("/lists/{list_id:[0-9]+}/items/{item_id:[0-9]+}", auth.RequireUserAccessToList(http.HandlerFunc(controllers.DeleteItem))).Methods("DELETE")
	r.Handle("/lists/{list_id:[0-9]+}/items/{item_id:[0-9]+}/is_bought", auth.RequireStatusAccessToList(http.HandlerFunc(controllers.UpdateItemIsBought))).Methods("POST")

	r.Handle("/lists/{list_id:[0-9]+}/notes", auth.RequireStatusAccessToList(http.HandlerFunc(controllers.CreateNote))).Methods("POST")
	r.Handle("/lists/{list_id:[0-9]+}/notes/{note_id:[0-9]+}", auth.RequireStatusAccessToList(auth.RequireUserAccessToNote(http.HandlerFunc(controllers.UpdateNote)))).Methods("POST")
	r.Handle("/lists/{list_id:[0-9]+}/notes/{note_id:[0-9]+}", auth.RequireStatusAccessToList(auth.RequireUserAccessToNote(http.HandlerFunc(controllers.DeleteNote)))).Methods("DELETE")
}
