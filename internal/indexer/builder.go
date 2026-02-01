package indexer

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/yourusername/shazam/internal/audio"
	"github.com/yourusername/shazam/internal/database"
	"github.com/yourusername/shazam/internal/fingerprint"
	"github.com/yourusername/shazam/pkg/utils"
)

// IndexerConfig holds configuration for the indexer
type IndexerConfig struct {
	MusicDir       string
	OutputPath     string
	SpectrogramCfg fingerprint.SpectrogramConfig
	PeakCfg        fingerprint.PeakConfig
	FingerprintCfg fingerprint.FingerprintConfig
}

// Indexer indexes a music library
type Indexer struct {
	config IndexerConfig
	db     *database.Database
}

// NewIndexer creates a new indexer
func NewIndexer(config IndexerConfig) *Indexer {
	return &Indexer{
		config: config,
		db:     database.NewDatabase(),
	}
}

// IndexDirectory processes all audio files in a directory recursively
func (idx *Indexer) IndexDirectory() error {
	utils.Log.Infof("Indexing directory: %s", idx.config.MusicDir)

	if !utils.FileExists(idx.config.MusicDir) {
		return fmt.Errorf("music directory not found: %s", idx.config.MusicDir)
	}

	var audioFiles []string

	// Walk directory to find audio files
	err := filepath.Walk(idx.config.MusicDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() && utils.IsAudioFile(path) {
			audioFiles = append(audioFiles, path)
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("failed to walk directory: %v", err)
	}

	utils.Log.Infof("Found %d audio files", len(audioFiles))

	// Index each file
	indexed := 0
	for i, filePath := range audioFiles {
		utils.Log.Infof("[%d/%d] Indexing: %s", i+1, len(audioFiles), filepath.Base(filePath))

		err := idx.IndexFile(filePath)
		if err != nil {
			utils.Log.Warnf("Failed to index %s: %v", filePath, err)
			continue
		}

		indexed++
	}

	utils.Log.Infof("Successfully indexed %d/%d files", indexed, len(audioFiles))

	// Save database to disk
	if idx.config.OutputPath != "" {
		err = idx.db.SaveToFile(idx.config.OutputPath)
		if err != nil {
			return fmt.Errorf("failed to save database: %v", err)
		}
	}

	return nil
}

// IndexFile processes a single audio file
func (idx *Indexer) IndexFile(filePath string) error {
	// Extract metadata
	metadata, err := audio.ExtractMetadata(filePath)
	if err != nil {
		return fmt.Errorf("metadata extraction failed: %v", err)
	}

	// Decode audio
	audioData, err := audio.DecodeAudio(filePath)
	if err != nil {
		return fmt.Errorf("audio decoding failed: %v", err)
	}

	// Update metadata duration
	metadata.Duration = audioData.Duration

	// Extract fingerprints
	fingerprints, err := fingerprint.ExtractFromAudioWithConfig(
		audioData,
		idx.config.SpectrogramCfg,
		idx.config.PeakCfg,
		idx.config.FingerprintCfg,
	)
	if err != nil {
		return fmt.Errorf("fingerprint extraction failed: %v", err)
	}

	// Create song info
	songInfo := &database.SongInfo{
		ID:       utils.GenerateSongID(filePath),
		Title:    metadata.Title,
		Artist:   metadata.Artist,
		FilePath: filePath,
		Duration: metadata.Duration,
	}

	// Add to database
	err = idx.db.AddSong(songInfo, fingerprints)
	if err != nil {
		return fmt.Errorf("failed to add to database: %v", err)
	}

	return nil
}

// GetDatabase returns the indexer's database
func (idx *Indexer) GetDatabase() *database.Database {
	return idx.db
}
