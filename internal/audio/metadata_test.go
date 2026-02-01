package audio

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExtractMetadata(t *testing.T) {
	// Find an example music file
	testFile := findExampleMusicFile()
	if testFile == "" {
		t.Skip("No example music files found, skipping metadata test")
	}

	t.Run("extract from real file", func(t *testing.T) {
		metadata, err := ExtractMetadata(testFile)
		require.NoError(t, err)
		require.NotNil(t, metadata)

		assert.NotEmpty(t, metadata.Title)
		assert.NotEmpty(t, metadata.FilePath)
		assert.Equal(t, testFile, metadata.FilePath)
		// Artist may be "Unknown" if no metadata
		assert.NotEmpty(t, metadata.Artist)
	})

	t.Run("non-existent file", func(t *testing.T) {
		_, err := ExtractMetadata("/non/existent/file.mp3")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "file not found")
	})

	t.Run("file without metadata", func(t *testing.T) {
		// Create a temporary file without metadata
		tmpFile, err := os.CreateTemp("", "no-metadata-*.dat")
		require.NoError(t, err)
		defer os.Remove(tmpFile.Name())

		tmpFile.WriteString("some data")
		tmpFile.Close()

		metadata, err := ExtractMetadata(tmpFile.Name())
		// Should not error, but return basic metadata
		require.NoError(t, err)
		assert.NotNil(t, metadata)
		assert.NotEmpty(t, metadata.Title)
		assert.Equal(t, "Unknown", metadata.Artist)
	})
}

func TestMetadata_String(t *testing.T) {
	tests := []struct {
		name     string
		metadata *Metadata
		contains []string
	}{
		{
			name: "full metadata",
			metadata: &Metadata{
				Title:  "Bohemian Rhapsody",
				Artist: "Queen",
				Album:  "A Night at the Opera",
				Year:   "1975",
			},
			contains: []string{"Queen", "Bohemian Rhapsody", "A Night at the Opera", "1975"},
		},
		{
			name: "no year",
			metadata: &Metadata{
				Title:  "Song Title",
				Artist: "Artist Name",
				Album:  "Album Name",
				Year:   "",
			},
			contains: []string{"Artist Name", "Song Title", "Album Name"},
		},
		{
			name: "no album",
			metadata: &Metadata{
				Title:  "Song Title",
				Artist: "Artist Name",
				Album:  "",
				Year:   "",
			},
			contains: []string{"Artist Name", "Song Title"},
		},
		{
			name: "minimal",
			metadata: &Metadata{
				Title:  "Unknown",
				Artist: "Unknown",
			},
			contains: []string{"Unknown"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.metadata.String()
			for _, expected := range tt.contains {
				assert.Contains(t, result, expected)
			}
		})
	}
}

func TestMetadataFields(t *testing.T) {
	metadata := &Metadata{
		Title:    "Test Song",
		Artist:   "Test Artist",
		Album:    "Test Album",
		Year:     "2024",
		Duration: 180.5,
		FilePath: "/path/to/song.mp3",
	}

	assert.Equal(t, "Test Song", metadata.Title)
	assert.Equal(t, "Test Artist", metadata.Artist)
	assert.Equal(t, "Test Album", metadata.Album)
	assert.Equal(t, "2024", metadata.Year)
	assert.InDelta(t, 180.5, metadata.Duration, 0.001)
	assert.Equal(t, "/path/to/song.mp3", metadata.FilePath)
}
