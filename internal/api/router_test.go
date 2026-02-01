package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/yourusername/shazam/internal/database"
	"github.com/yourusername/shazam/internal/matcher"
)

func TestNewRouter(t *testing.T) {
	db := database.NewDatabase()
	m := matcher.NewMatcher(db)
	handler := NewAPIHandler(m)

	router := NewRouter(handler)

	assert.NotNil(t, router)

	// Verify routes are registered
	var hasIdentifyRoute bool
	var hasHealthRoute bool

	err := router.Walk(func(route *mux.Route, router *mux.Router, ancestors []*mux.Route) error {
		path, _ := route.GetPathTemplate()
		if path == "/api/v1/identify" {
			hasIdentifyRoute = true
		}
		if path == "/api/v1/health" {
			hasHealthRoute = true
		}
		return nil
	})

	assert.NoError(t, err)
	assert.True(t, hasIdentifyRoute, "identify route should be registered")
	assert.True(t, hasHealthRoute, "health route should be registered")
}
