package indexer

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/yourusername/shazam/internal/fingerprint"
)

func TestNewIndexer(t *testing.T) {
	config := IndexerConfig{
		MusicDir:   "/test/music",
		OutputPath: "/test/index.db",
	}

	indexer := NewIndexer(config)
	assert.NotNil(t, indexer)
	assert.NotNil(t, indexer.db)
}

func TestIndexer_IndexDirectory(t *testing.T) {
	// This test requires example_music to be present
	exampleDir := "../../example_music"
	if _, err := os.Stat(exampleDir); os.IsNotExist(err) {
		t.Skip("example_music directory not found, skipping test")
	}

	tmpFile := os.TempDir() + "/test_index.db"
	defer os.Remove(tmpFile)

	config := IndexerConfig{
		MusicDir:       exampleDir,
		OutputPath:     tmpFile,
		SpectrogramCfg: fingerprint.DefaultSpectrogramConfig(),
		PeakCfg:        fingerprint.DefaultPeakConfig(),
		FingerprintCfg: fingerprint.DefaultFingerprintConfig(),
	}

	indexer := NewIndexer(config)
	err := indexer.IndexDirectory()
	assert.NoError(t, err)

	// Verify songs were indexed
	assert.Greater(t, indexer.db.GetSongCount(), 0)

	// Verify database file was created
	assert.FileExists(t, tmpFile)
}

func TestIndexer_GetDatabase(t *testing.T) {
	config := IndexerConfig{}
	indexer := NewIndexer(config)
	db := indexer.GetDatabase()
	assert.NotNil(t, db)
	assert.Equal(t, indexer.db, db)
}
