package database

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yourusername/shazam/internal/fingerprint"
)

func TestSaveAndLoadDatabase(t *testing.T) {
	// Create temporary file
	tmpDir := os.TempDir()
	dbPath := filepath.Join(tmpDir, "test_db.gob")
	defer os.Remove(dbPath)

	// Create and populate database
	db := NewDatabase()
	info := &SongInfo{
		ID:       "song1",
		Title:    "Test Song",
		Artist:   "Test Artist",
		FilePath: "/path/to/song.mp3",
		Duration: 180.0,
	}
	fingerprints := []fingerprint.Fingerprint{
		{Hash: 12345, TimeOffset: 0.5},
		{Hash: 67890, TimeOffset: 1.5},
	}
	err := db.AddSong(info, fingerprints)
	require.NoError(t, err)

	// Save database
	err = db.SaveToFile(dbPath)
	require.NoError(t, err)
	assert.FileExists(t, dbPath)

	// Load database
	loadedDB, err := LoadFromFile(dbPath)
	require.NoError(t, err)
	assert.Equal(t, db.GetSongCount(), loadedDB.GetSongCount())
	assert.Equal(t, db.GetFingerprintCount(), loadedDB.GetFingerprintCount())

	// Verify song data
	loadedSong, err := loadedDB.GetSong("song1")
	require.NoError(t, err)
	assert.Equal(t, "Test Song", loadedSong.Title)
	assert.Equal(t, "Test Artist", loadedSong.Artist)
}

func TestLoadFromFile_NonExistent(t *testing.T) {
	_, err := LoadFromFile("/non/existent/path.gob")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestSaveToFile_InvalidPath(t *testing.T) {
	db := NewDatabase()
	err := db.SaveToFile("/invalid/path/db.gob")
	assert.Error(t, err)
}
