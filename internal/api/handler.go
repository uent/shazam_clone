package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/yourusername/shazam/internal/audio"
	"github.com/yourusername/shazam/internal/fingerprint"
	"github.com/yourusername/shazam/internal/matcher"
	"github.com/yourusername/shazam/pkg/utils"
)

// APIHandler handles HTTP requests
type APIHandler struct {
	matcher       *matcher.Matcher
	tempDir       string
	maxUploadSize int64 // In bytes
}

// NewAPIHandler creates a new API handler
func NewAPIHandler(m *matcher.Matcher) *APIHandler {
	tempDir := filepath.Join(os.TempDir(), "shazam-uploads")
	os.MkdirAll(tempDir, 0755)

	return &APIHandler{
		matcher:       m,
		tempDir:       tempDir,
		maxUploadSize: 20 * 1024 * 1024, // 20MB
	}
}

// IdentifyResponse represents the JSON response
type IdentifyResponse struct {
	Success        bool         `json:"success"`
	Match          *MatchJSON   `json:"match,omitempty"`
	Error          string       `json:"error,omitempty"`
	ProcessingTime int64        `json:"processing_time_ms"`
}

// MatchJSON represents a match result in JSON format
type MatchJSON struct {
	SongTitle       string  `json:"song_title"`
	Artist          string  `json:"artist"`
	FilePath        string  `json:"file_path"`
	ConfidenceScore float64 `json:"confidence_score"`
	MatchOffset     float64 `json:"match_offset_seconds"`
}

// HandleIdentify handles POST /api/v1/identify
func (h *APIHandler) HandleIdentify(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()

	// Validate method
	if r.Method != http.MethodPost {
		h.sendError(w, "Method not allowed", http.StatusMethodNotAllowed, startTime)
		return
	}

	// Limit request size
	r.Body = http.MaxBytesReader(w, r.Body, h.maxUploadSize)

	// Parse multipart form
	err := r.ParseMultipartForm(h.maxUploadSize)
	if err != nil {
		h.sendError(w, "Failed to parse form data", http.StatusBadRequest, startTime)
		return
	}

	// Get uploaded file
	file, header, err := r.FormFile("audio")
	if err != nil {
		h.sendError(w, "No audio file provided", http.StatusBadRequest, startTime)
		return
	}
	defer file.Close()

	utils.Log.Infof("Received file: %s (%d bytes)", header.Filename, header.Size)

	// Save to temporary file
	tmpFile := filepath.Join(h.tempDir, fmt.Sprintf("upload_%d%s",
		time.Now().UnixNano(), filepath.Ext(header.Filename)))

	out, err := os.Create(tmpFile)
	if err != nil {
		h.sendError(w, "Failed to save uploaded file", http.StatusInternalServerError, startTime)
		return
	}

	_, err = io.Copy(out, file)
	out.Close()

	if err != nil {
		os.Remove(tmpFile)
		h.sendError(w, "Failed to save uploaded file", http.StatusInternalServerError, startTime)
		return
	}

	defer os.Remove(tmpFile)

	// Process the audio file
	result, err := h.processAudio(tmpFile)
	if err != nil {
		h.sendError(w, err.Error(), http.StatusInternalServerError, startTime)
		return
	}

	// Send successful response
	processingTime := time.Since(startTime).Milliseconds()

	response := IdentifyResponse{
		Success: true,
		Match: &MatchJSON{
			SongTitle:       result.Title,
			Artist:          result.Artist,
			FilePath:        result.FilePath,
			ConfidenceScore: result.ConfidenceScore,
			MatchOffset:     result.MatchOffset,
		},
		ProcessingTime: processingTime,
	}

	h.sendJSON(w, response, http.StatusOK)
}

// processAudio decodes audio and matches it
func (h *APIHandler) processAudio(filePath string) (*matcher.MatchResult, error) {
	// Decode audio
	audioData, err := audio.DecodeAudio(filePath)
	if err != nil {
		return nil, fmt.Errorf("audio decoding failed: %v", err)
	}

	// Extract fingerprints
	fingerprints, err := fingerprint.ExtractFromAudio(audioData)
	if err != nil {
		return nil, fmt.Errorf("fingerprint extraction failed: %v", err)
	}

	// Match
	result, err := h.matcher.Match(fingerprints)
	if err != nil {
		return nil, fmt.Errorf("no match found: %v", err)
	}

	return result, nil
}

// HandleHealth handles GET /api/v1/health
func (h *APIHandler) HandleHealth(w http.ResponseWriter, r *http.Request) {
	response := map[string]string{
		"status": "ok",
		"service": "shazam-api",
	}
	h.sendJSON(w, response, http.StatusOK)
}

// sendJSON sends a JSON response
func (h *APIHandler) sendJSON(w http.ResponseWriter, data interface{}, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// sendError sends an error response
func (h *APIHandler) sendError(w http.ResponseWriter, message string, status int, startTime time.Time) {
	processingTime := time.Since(startTime).Milliseconds()

	response := IdentifyResponse{
		Success:        false,
		Error:          message,
		ProcessingTime: processingTime,
	}

	utils.Log.Warnf("Request failed: %s", message)

	h.sendJSON(w, response, status)
}
