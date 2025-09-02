package routes

import (
	bookcontroller "go-native-api/src/controllers/bookController"

	"github.com/gorilla/mux"
)

func BookRoutes(r *mux.Router) {
	router := r.PathPrefix("/books").Subrouter()

	router.HandleFunc("", bookcontroller.Index).Methods("GET")
	router.HandleFunc("", bookcontroller.Store).Methods("POST")
	router.HandleFunc("/{id}", bookcontroller.Find).Methods("GET")
	router.HandleFunc("/{id}/update", bookcontroller.Update).Methods("PUT", "PATCH")
	router.HandleFunc("/{id}/delete", bookcontroller.Destroy).Methods("DELETE")
}
