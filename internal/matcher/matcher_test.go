package matcher

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yourusername/shazam/internal/database"
	"github.com/yourusername/shazam/internal/fingerprint"
)

func TestNewMatcher(t *testing.T) {
	db := database.NewDatabase()
	matcher := NewMatcher(db)
	assert.NotNil(t, matcher)
	assert.Equal(t, 0.15, matcher.minConfidence)
	assert.Equal(t, 5, matcher.minMatchesRequired)
}

func TestMatcher_Match(t *testing.T) {
	// Create database with a test song
	db := database.NewDatabase()
	songInfo := &database.SongInfo{
		ID:       "test_song",
		Title:    "Test Song",
		Artist:   "Test Artist",
		FilePath: "/test/song.mp3",
		Duration: 180.0,
	}

	// Add fingerprints
	fingerprints := []fingerprint.Fingerprint{
		{Hash: 1001, TimeOffset: 10.0},
		{Hash: 1002, TimeOffset: 10.5},
		{Hash: 1003, TimeOffset: 11.0},
		{Hash: 1004, TimeOffset: 11.5},
		{Hash: 1005, TimeOffset: 12.0},
		{Hash: 1006, TimeOffset: 12.5},
	}
	db.AddSong(songInfo, fingerprints)

	matcher := NewMatcher(db)

	t.Run("match with good fingerprints", func(t *testing.T) {
		// Query with matching fingerprints (simulating a fragment)
		queryFingerprints := []fingerprint.Fingerprint{
			{Hash: 1001, TimeOffset: 0.0},
			{Hash: 1002, TimeOffset: 0.5},
			{Hash: 1003, TimeOffset: 1.0},
			{Hash: 1004, TimeOffset: 1.5},
		}

		result, err := matcher.Match(queryFingerprints)
		require.NoError(t, err)
		assert.Equal(t, "test_song", result.SongID)
		assert.Equal(t, "Test Song", result.Title)
		assert.Greater(t, result.ConfidenceScore, 0.0)
	})

	t.Run("no matches", func(t *testing.T) {
		queryFingerprints := []fingerprint.Fingerprint{
			{Hash: 9999, TimeOffset: 0.0},
		}

		_, err := matcher.Match(queryFingerprints)
		assert.Error(t, err)
	})

	t.Run("empty fingerprints", func(t *testing.T) {
		_, err := matcher.Match([]fingerprint.Fingerprint{})
		assert.Error(t, err)
	})
}

func TestMatcher_SetMinConfidence(t *testing.T) {
	db := database.NewDatabase()
	matcher := NewMatcher(db)

	matcher.SetMinConfidence(0.5)
	assert.Equal(t, 0.5, matcher.minConfidence)
}
