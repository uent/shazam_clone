package api

import (
	"github.com/gorilla/mux"
)

// NewRouter creates a new HTTP router with all routes configured
func NewRouter(handler *APIHandler) *mux.Router {
	router := mux.NewRouter()

	// API routes
	api := router.PathPrefix("/api/v1").Subrouter()
	api.HandleFunc("/identify", handler.HandleIdentify).Methods("POST")
	api.HandleFunc("/health", handler.HandleHealth).Methods("GET")

	return router
}
