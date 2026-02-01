package database

import (
	"fmt"
	"sync"

	"github.com/yourusername/shazam/internal/fingerprint"
	"github.com/yourusername/shazam/pkg/utils"
)

// SongInfo contains metadata about an indexed song
type SongInfo struct {
	ID       string
	Title    string
	Artist   string
	FilePath string
	Duration float64
}

// HashMatch represents a match for a hash in the database
type HashMatch struct {
	SongID     string
	TimeOffset float64 // Offset in the song where this hash occurs
}

// Database represents the in-memory fingerprint database
type Database struct {
	// Index: hash -> list of matches
	index map[uint64][]HashMatch

	// Songs: song_id -> song info
	songs map[string]*SongInfo

	// Mutex for thread-safe operations
	mu sync.RWMutex
}

// NewDatabase creates a new empty database
func NewDatabase() *Database {
	return &Database{
		index: make(map[uint64][]HashMatch),
		songs: make(map[string]*SongInfo),
	}
}

// AddSong adds a song and its fingerprints to the database
func (db *Database) AddSong(info *SongInfo, fingerprints []fingerprint.Fingerprint) error {
	if info == nil {
		return fmt.Errorf("song info is nil")
	}
	if info.ID == "" {
		return fmt.Errorf("song ID cannot be empty")
	}

	db.mu.Lock()
	defer db.mu.Unlock()

	// Check if song already exists
	if _, exists := db.songs[info.ID]; exists {
		return fmt.Errorf("song with ID %s already exists", info.ID)
	}

	// Add song info
	db.songs[info.ID] = info

	// Add fingerprints to index
	for _, fp := range fingerprints {
		match := HashMatch{
			SongID:     info.ID,
			TimeOffset: fp.TimeOffset,
		}

		db.index[fp.Hash] = append(db.index[fp.Hash], match)
	}

	utils.Log.Infof("Added song '%s' with %d fingerprints", info.Title, len(fingerprints))

	return nil
}

// MaxMatchesPerQuery limits the total number of matches to prevent memory exhaustion
const MaxMatchesPerQuery = 500000

// Query searches for matching hashes in the database
func (db *Database) Query(fingerprints []fingerprint.Fingerprint) ([]HashMatch, error) {
	if len(fingerprints) == 0 {
		return nil, fmt.Errorf("no fingerprints to query")
	}

	utils.Log.Debugf("Querying database with %d fingerprints", len(fingerprints))

	db.mu.RLock()
	defer db.mu.RUnlock()

	// Pre-allocate with estimated capacity to reduce allocations
	// Estimate ~2 matches per fingerprint on average
	estimatedCapacity := len(fingerprints) * 2
	if estimatedCapacity > MaxMatchesPerQuery {
		estimatedCapacity = MaxMatchesPerQuery
	}
	allMatches := make([]HashMatch, 0, estimatedCapacity)

	matchCount := 0
	hashHits := 0

	// Find matches for each fingerprint hash
	for _, fp := range fingerprints {
		if matches, found := db.index[fp.Hash]; found {
			hashHits++
			// Add the query time offset to each match for alignment
			for _, match := range matches {
				if matchCount >= MaxMatchesPerQuery {
					utils.Log.Warnf("Query reached max matches limit (%d), stopping early", MaxMatchesPerQuery)
					goto done
				}
				matchWithOffset := HashMatch{
					SongID:     match.SongID,
					TimeOffset: match.TimeOffset - fp.TimeOffset,
				}
				allMatches = append(allMatches, matchWithOffset)
				matchCount++
			}
		}
	}

done:
	utils.Log.Debugf("Query complete: %d hash hits, %d total matches", hashHits, len(allMatches))

	return allMatches, nil
}

// GetSong retrieves song information by ID
func (db *Database) GetSong(id string) (*SongInfo, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	song, exists := db.songs[id]
	if !exists {
		return nil, fmt.Errorf("song with ID %s not found", id)
	}

	return song, nil
}

// GetAllSongs returns all songs in the database
func (db *Database) GetAllSongs() []*SongInfo {
	db.mu.RLock()
	defer db.mu.RUnlock()

	songs := make([]*SongInfo, 0, len(db.songs))
	for _, song := range db.songs {
		songs = append(songs, song)
	}

	return songs
}

// GetSongCount returns the number of songs in the database
func (db *Database) GetSongCount() int {
	db.mu.RLock()
	defer db.mu.RUnlock()

	return len(db.songs)
}

// GetFingerprintCount returns the total number of fingerprint hashes
func (db *Database) GetFingerprintCount() int {
	db.mu.RLock()
	defer db.mu.RUnlock()

	return len(db.index)
}

// Clear removes all data from the database
func (db *Database) Clear() {
	db.mu.Lock()
	defer db.mu.Unlock()

	db.index = make(map[uint64][]HashMatch)
	db.songs = make(map[string]*SongInfo)

	utils.Log.Info("Database cleared")
}

// Stats returns statistics about the database
func (db *Database) Stats() map[string]interface{} {
	db.mu.RLock()
	defer db.mu.RUnlock()

	totalMatches := 0
	for _, matches := range db.index {
		totalMatches += len(matches)
	}

	return map[string]interface{}{
		"song_count":        len(db.songs),
		"unique_hashes":     len(db.index),
		"total_hash_matches": totalMatches,
		"avg_matches_per_hash": float64(totalMatches) / float64(len(db.index)),
	}
}
