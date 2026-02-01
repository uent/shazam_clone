package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// IsAudioFile checks if a file has a supported audio extension
func IsAudioFile(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	supportedExtensions := []string{".mp3", ".wav", ".flac", ".ogg", ".m4a"}

	for _, supported := range supportedExtensions {
		if ext == supported {
			return true
		}
	}
	return false
}

// FileExists checks if a file exists at the given path
func FileExists(path string) bool {
	_, err := os.Stat(path)
	return !os.IsNotExist(err)
}

// EnsureDir creates a directory if it doesn't exist
func EnsureDir(path string) error {
	if !FileExists(path) {
		return os.MkdirAll(path, 0755)
	}
	return nil
}

// FormatDuration formats a duration in seconds to MM:SS format
func FormatDuration(seconds float64) string {
	minutes := int(seconds) / 60
	secs := int(seconds) % 60
	return fmt.Sprintf("%02d:%02d", minutes, secs)
}

// FormatFileSize formats bytes to human-readable format
func FormatFileSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// GenerateSongID generates a unique ID for a song based on its file path
func GenerateSongID(filePath string) string {
	// Use the base filename without extension as ID
	base := filepath.Base(filePath)
	ext := filepath.Ext(base)
	return strings.TrimSuffix(base, ext)
}
