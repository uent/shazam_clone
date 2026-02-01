package api

import (
	"net/http"
	"runtime/debug"

	"github.com/gorilla/mux"
	"github.com/yourusername/shazam/pkg/utils"
)

// panicRecoveryMiddleware catches panics and logs them instead of crashing the server
func panicRecoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				// Log the panic with stack trace
				stack := debug.Stack()
				utils.Log.Errorf("PANIC RECOVERED: %v", err)
				utils.Log.Errorf("Stack trace:\n%s", string(stack))

				// Send error response to client
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				w.Write([]byte(`{"success":false,"error":"Internal server error: unexpected panic"}`))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// NewRouter creates a new HTTP router with all routes configured
func NewRouter(handler *APIHandler) *mux.Router {
	router := mux.NewRouter()

	// Apply panic recovery middleware to all routes
	router.Use(panicRecoveryMiddleware)

	// API routes
	api := router.PathPrefix("/api/v1").Subrouter()
	api.HandleFunc("/identify", handler.HandleIdentify).Methods("POST")
	api.HandleFunc("/health", handler.HandleHealth).Methods("GET")

	return router
}
