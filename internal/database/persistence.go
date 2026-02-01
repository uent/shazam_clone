package database

import (
	"encoding/gob"
	"fmt"
	"os"

	"github.com/yourusername/shazam/pkg/utils"
)

// SaveToFile serializes the database to disk using gob encoding
func (db *Database) SaveToFile(path string) error {
	db.mu.RLock()
	defer db.mu.RUnlock()

	utils.Log.Infof("Saving database to %s", path)

	// Create file
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create file: %v", err)
	}
	defer file.Close()

	// Create gob encoder
	encoder := gob.NewEncoder(file)

	// Encode the database structure
	data := struct {
		Index map[uint64][]HashMatch
		Songs map[string]*SongInfo
	}{
		Index: db.index,
		Songs: db.songs,
	}

	err = encoder.Encode(data)
	if err != nil {
		return fmt.Errorf("failed to encode database: %v", err)
	}

	stats := db.Stats()
	utils.Log.Infof("Database saved: %d songs, %d unique hashes",
		stats["song_count"], stats["unique_hashes"])

	return nil
}

// LoadFromFile deserializes the database from disk
func LoadFromFile(path string) (*Database, error) {
	utils.Log.Infof("Loading database from %s", path)

	// Check if file exists
	if !utils.FileExists(path) {
		return nil, fmt.Errorf("database file not found: %s", path)
	}

	// Open file
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %v", err)
	}
	defer file.Close()

	// Create gob decoder
	decoder := gob.NewDecoder(file)

	// Decode the database structure
	var data struct {
		Index map[uint64][]HashMatch
		Songs map[string]*SongInfo
	}

	err = decoder.Decode(&data)
	if err != nil {
		return nil, fmt.Errorf("failed to decode database: %v", err)
	}

	// Create new database with loaded data
	db := &Database{
		index: data.Index,
		songs: data.Songs,
	}

	stats := db.Stats()
	utils.Log.Infof("Database loaded: %d songs, %d unique hashes",
		stats["song_count"], stats["unique_hashes"])

	return db, nil
}
