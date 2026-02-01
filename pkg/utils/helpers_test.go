package utils

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsAudioFile(t *testing.T) {
	tests := []struct {
		name     string
		filename string
		expected bool
	}{
		{"mp3 file", "song.mp3", true},
		{"MP3 uppercase", "song.MP3", true},
		{"wav file", "audio.wav", true},
		{"flac file", "music.flac", true},
		{"ogg file", "track.ogg", true},
		{"m4a file", "song.m4a", true},
		{"txt file", "readme.txt", false},
		{"no extension", "file", false},
		{"multiple dots", "song.backup.mp3", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsAudioFile(tt.filename)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestFileExists(t *testing.T) {
	// Create a temporary file
	tmpFile, err := os.CreateTemp("", "test-*.txt")
	assert.NoError(t, err)
	defer os.Remove(tmpFile.Name())
	tmpFile.Close()

	tests := []struct {
		name     string
		path     string
		expected bool
	}{
		{"existing file", tmpFile.Name(), true},
		{"non-existing file", "/non/existent/path/file.txt", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FileExists(tt.path)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestEnsureDir(t *testing.T) {
	tmpDir := filepath.Join(os.TempDir(), "test-shazam-dir")
	defer os.RemoveAll(tmpDir)

	// Directory shouldn't exist yet
	assert.False(t, FileExists(tmpDir))

	// Create directory
	err := EnsureDir(tmpDir)
	assert.NoError(t, err)
	assert.True(t, FileExists(tmpDir))

	// Calling again should not error
	err = EnsureDir(tmpDir)
	assert.NoError(t, err)
}

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		name     string
		seconds  float64
		expected string
	}{
		{"zero seconds", 0, "00:00"},
		{"30 seconds", 30.5, "00:30"},
		{"1 minute", 60, "01:00"},
		{"1.5 minutes", 90, "01:30"},
		{"10 minutes", 600, "10:00"},
		{"1 hour", 3600, "60:00"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FormatDuration(tt.seconds)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestFormatFileSize(t *testing.T) {
	tests := []struct {
		name     string
		bytes    int64
		expected string
	}{
		{"bytes", 100, "100 B"},
		{"kilobytes", 1024, "1.0 KB"},
		{"megabytes", 1048576, "1.0 MB"},
		{"gigabytes", 1073741824, "1.0 GB"},
		{"mixed KB", 1536, "1.5 KB"},
		{"mixed MB", 2097152, "2.0 MB"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FormatFileSize(tt.bytes)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGenerateSongID(t *testing.T) {
	tests := []struct {
		name     string
		filePath string
		expected string
	}{
		{"simple file", "/music/song.mp3", "song"},
		{"with path", "/path/to/music/track.flac", "track"},
		{"with spaces", "/music/My Song.wav", "My Song"},
		{"complex name", "/music/01 - Artist - Title.mp3", "01 - Artist - Title"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GenerateSongID(tt.filePath)
			assert.Equal(t, tt.expected, result)
		})
	}
}
