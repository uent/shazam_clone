package audio

import (
	"fmt"
	"os"

	"github.com/dhowden/tag"
	"github.com/yourusername/shazam/pkg/utils"
)

// Metadata represents audio file metadata
type Metadata struct {
	Title    string  // Song title
	Artist   string  // Artist name
	Album    string  // Album name
	Year     string  // Release year
	Duration float64 // Duration in seconds
	FilePath string  // Path to the audio file
}

// ExtractMetadata extracts metadata from an audio file
func ExtractMetadata(filePath string) (*Metadata, error) {
	utils.Log.Debugf("Extracting metadata from: %s", filePath)

	// Check if file exists
	if !utils.FileExists(filePath) {
		return nil, fmt.Errorf("file not found: %s", filePath)
	}

	// Open file
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("error opening file: %v", err)
	}
	defer file.Close()

	// Read metadata using dhowden/tag
	m, err := tag.ReadFrom(file)
	if err != nil {
		// If metadata cannot be read, return basic info with filename
		utils.Log.Warnf("Could not read metadata from %s: %v", filePath, err)
		return &Metadata{
			Title:    utils.GenerateSongID(filePath),
			Artist:   "Unknown",
			Album:    "",
			Year:     "",
			Duration: 0, // Will be filled after decoding
			FilePath: filePath,
		}, nil
	}

	title := m.Title()
	if title == "" {
		title = utils.GenerateSongID(filePath)
	}

	artist := m.Artist()
	if artist == "" {
		artist = "Unknown"
	}

	album := m.Album()
	year := fmt.Sprintf("%d", m.Year())
	if year == "0" {
		year = ""
	}

	metadata := &Metadata{
		Title:    title,
		Artist:   artist,
		Album:    album,
		Year:     year,
		Duration: 0, // Will be set after decoding audio
		FilePath: filePath,
	}

	utils.Log.Debugf("Extracted metadata - Title: %s, Artist: %s", metadata.Title, metadata.Artist)

	return metadata, nil
}

// String returns a formatted string representation of metadata
func (m *Metadata) String() string {
	if m.Year != "" {
		return fmt.Sprintf("%s - %s (%s) [%s]", m.Artist, m.Title, m.Album, m.Year)
	}
	if m.Album != "" {
		return fmt.Sprintf("%s - %s (%s)", m.Artist, m.Title, m.Album)
	}
	return fmt.Sprintf("%s - %s", m.Artist, m.Title)
}
