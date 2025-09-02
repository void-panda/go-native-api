package routes

import (
	authorcontroller "go-native-api/src/controllers/authorController"

	"github.com/gorilla/mux"
)

func AuthorRoutes(r *mux.Router) {
	router := r.PathPrefix("/authors").Subrouter()

	router.HandleFunc("", authorcontroller.Index).Methods("GET")
	router.HandleFunc("", authorcontroller.Store).Methods("POST")
	router.HandleFunc("/{id}", authorcontroller.Find).Methods("GET")
	router.HandleFunc("/{id}/update", authorcontroller.Update).Methods("PUT", "PATCH")
	router.HandleFunc("/{id}/delete", authorcontroller.Destroy).Methods("DELETE")
}
