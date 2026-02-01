package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/yourusername/shazam/internal/database"
	"github.com/yourusername/shazam/internal/matcher"
)

func TestAPIHandler_HandleHealth(t *testing.T) {
	db := database.NewDatabase()
	m := matcher.NewMatcher(db)
	handler := NewAPIHandler(m)

	req := httptest.NewRequest("GET", "/api/v1/health", nil)
	w := httptest.NewRecorder()

	handler.HandleHealth(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "ok")
}

func TestNewAPIHandler(t *testing.T) {
	db := database.NewDatabase()
	m := matcher.NewMatcher(db)
	handler := NewAPIHandler(m)

	assert.NotNil(t, handler)
	assert.NotNil(t, handler.matcher)
	assert.NotEmpty(t, handler.tempDir)
	assert.Equal(t, int64(10*1024*1024), handler.maxUploadSize)
}
