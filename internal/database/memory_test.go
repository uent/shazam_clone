package database

import (
	"fmt"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yourusername/shazam/internal/fingerprint"
)

func TestNewDatabase(t *testing.T) {
	db := NewDatabase()
	assert.NotNil(t, db)
	assert.Equal(t, 0, db.GetSongCount())
	assert.Equal(t, 0, db.GetFingerprintCount())
}

func TestDatabase_AddSong(t *testing.T) {
	db := NewDatabase()

	info := &SongInfo{
		ID:       "song1",
		Title:    "Test Song",
		Artist:   "Test Artist",
		FilePath: "/path/to/song.mp3",
		Duration: 180.0,
	}

	fingerprints := []fingerprint.Fingerprint{
		{Hash: 12345, TimeOffset: 0.0},
		{Hash: 67890, TimeOffset: 1.0},
		{Hash: 11111, TimeOffset: 2.0},
	}

	t.Run("add song successfully", func(t *testing.T) {
		err := db.AddSong(info, fingerprints)
		assert.NoError(t, err)
		assert.Equal(t, 1, db.GetSongCount())
	})

	t.Run("cannot add duplicate song", func(t *testing.T) {
		err := db.AddSong(info, fingerprints)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "already exists")
	})

	t.Run("nil song info error", func(t *testing.T) {
		db2 := NewDatabase()
		err := db2.AddSong(nil, fingerprints)
		assert.Error(t, err)
	})

	t.Run("empty song ID error", func(t *testing.T) {
		db2 := NewDatabase()
		invalidInfo := &SongInfo{ID: "", Title: "Test"}
		err := db2.AddSong(invalidInfo, fingerprints)
		assert.Error(t, err)
	})
}

func TestDatabase_Query(t *testing.T) {
	db := NewDatabase()

	// Add a test song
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
		{Hash: 11111, TimeOffset: 2.5},
	}

	err := db.AddSong(info, fingerprints)
	require.NoError(t, err)

	t.Run("query with matching hashes", func(t *testing.T) {
		queryFingerprints := []fingerprint.Fingerprint{
			{Hash: 12345, TimeOffset: 0.0},
			{Hash: 67890, TimeOffset: 1.0},
		}

		matches, err := db.Query(queryFingerprints)
		assert.NoError(t, err)
		assert.Greater(t, len(matches), 0)

		// Verify matches have correct song ID
		for _, match := range matches {
			assert.Equal(t, "song1", match.SongID)
		}
	})

	t.Run("query with no matches", func(t *testing.T) {
		queryFingerprints := []fingerprint.Fingerprint{
			{Hash: 99999, TimeOffset: 0.0},
		}

		matches, err := db.Query(queryFingerprints)
		assert.NoError(t, err)
		assert.Equal(t, 0, len(matches))
	})

	t.Run("empty query error", func(t *testing.T) {
		_, err := db.Query([]fingerprint.Fingerprint{})
		assert.Error(t, err)
	})
}

func TestDatabase_GetSong(t *testing.T) {
	db := NewDatabase()

	info := &SongInfo{
		ID:       "song1",
		Title:    "Test Song",
		Artist:   "Test Artist",
		FilePath: "/path/to/song.mp3",
		Duration: 180.0,
	}

	err := db.AddSong(info, []fingerprint.Fingerprint{{Hash: 123, TimeOffset: 0.0}})
	require.NoError(t, err)

	t.Run("get existing song", func(t *testing.T) {
		song, err := db.GetSong("song1")
		assert.NoError(t, err)
		assert.Equal(t, "Test Song", song.Title)
		assert.Equal(t, "Test Artist", song.Artist)
	})

	t.Run("get non-existent song", func(t *testing.T) {
		_, err := db.GetSong("nonexistent")
		assert.Error(t, err)
	})
}

func TestDatabase_GetAllSongs(t *testing.T) {
	db := NewDatabase()

	// Add multiple songs
	for i := 1; i <= 3; i++ {
		info := &SongInfo{
			ID:    fmt.Sprintf("song%d", i),
			Title: fmt.Sprintf("Song %d", i),
		}
		db.AddSong(info, []fingerprint.Fingerprint{{Hash: uint64(i), TimeOffset: 0.0}})
	}

	songs := db.GetAllSongs()
	assert.Equal(t, 3, len(songs))
}

func TestDatabase_Clear(t *testing.T) {
	db := NewDatabase()

	info := &SongInfo{ID: "song1", Title: "Test"}
	db.AddSong(info, []fingerprint.Fingerprint{{Hash: 123, TimeOffset: 0.0}})

	assert.Equal(t, 1, db.GetSongCount())

	db.Clear()

	assert.Equal(t, 0, db.GetSongCount())
	assert.Equal(t, 0, db.GetFingerprintCount())
}

func TestDatabase_Stats(t *testing.T) {
	db := NewDatabase()

	info := &SongInfo{ID: "song1", Title: "Test"}
	fingerprints := []fingerprint.Fingerprint{
		{Hash: 123, TimeOffset: 0.0},
		{Hash: 456, TimeOffset: 1.0},
		{Hash: 789, TimeOffset: 2.0},
	}
	db.AddSong(info, fingerprints)

	stats := db.Stats()
	assert.Equal(t, 1, stats["song_count"])
	assert.Equal(t, 3, stats["unique_hashes"])
}

func TestDatabase_Concurrency(t *testing.T) {
	db := NewDatabase()

	var wg sync.WaitGroup

	// Concurrent writes
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			info := &SongInfo{
				ID:    fmt.Sprintf("song%d", id),
				Title: fmt.Sprintf("Song %d", id),
			}
			db.AddSong(info, []fingerprint.Fingerprint{{Hash: uint64(id), TimeOffset: 0.0}})
		}(i)
	}

	wg.Wait()
	assert.Equal(t, 10, db.GetSongCount())
}
