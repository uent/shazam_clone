package matcher

import (
	"fmt"
	"sort"

	"github.com/yourusername/shazam/internal/database"
	"github.com/yourusername/shazam/internal/fingerprint"
	"github.com/yourusername/shazam/pkg/utils"
)

// MatchResult represents a song match result
type MatchResult struct {
	SongID          string
	Title           string
	Artist          string
	FilePath        string
	ConfidenceScore float64 // 0.0 - 1.0
	MatchOffset     float64 // Offset in the song (seconds)
	NumMatches      int     // Number of fingerprint matches
}

// Matcher matches audio fingerprints against the database
type Matcher struct {
	db                 *database.Database
	minConfidence      float64
	minMatchesRequired int
}

// NewMatcher creates a new matcher
func NewMatcher(db *database.Database) *Matcher {
	return &Matcher{
		db:                 db,
		minConfidence:      0.40, // 40% confidence minimum
		minMatchesRequired: 20,   // At least 20 aligned fingerprints
	}
}

// SetMinConfidence sets the minimum confidence threshold
func (m *Matcher) SetMinConfidence(confidence float64) {
	m.minConfidence = confidence
}

// Match identifies a song from fragment fingerprints
func (m *Matcher) Match(fragmentFingerprints []fingerprint.Fingerprint) (*MatchResult, error) {
	if len(fragmentFingerprints) == 0 {
		return nil, fmt.Errorf("no fingerprints to match")
	}

	utils.Log.Infof("Matching %d fingerprints against database", len(fragmentFingerprints))

	// Query database for matches
	matches, err := m.db.Query(fragmentFingerprints)
	if err != nil {
		return nil, fmt.Errorf("database query failed: %v", err)
	}

	if len(matches) == 0 {
		utils.Log.Warnf("No hash matches found in database")
		return nil, fmt.Errorf("no matches found")
	}

	utils.Log.Infof("Found %d hash matches in database", len(matches))

	// Group matches by song and offset
	songMatches := m.groupMatchesBySong(matches)
	utils.Log.Infof("Matches grouped into %d candidate songs", len(songMatches))

	// Find best match
	var bestResult *MatchResult
	var bestScore float64 = 0.0

	for songID, offsets := range songMatches {
		// Calculate histogram of offsets to find aligned matches
		// Use smaller bin size (0.2s) to reduce random collisions
		binSize := 0.2
		histogram := CalculateOffsetHistogram(offsets, binSize)

		// Find bin with most matches
		var maxMatches int = 0
		var bestOffset float64 = 0.0

		for offset, count := range histogram {
			if count > maxMatches {
				maxMatches = count
				bestOffset = float64(offset) * binSize
			}
		}

		// Calculate robust confidence score using multiple factors
		totalMatchesForSong := len(offsets)
		confidence := CalculateRobustConfidence(maxMatches, totalMatchesForSong, len(fragmentFingerprints))

		// Get song info for logging
		songInfo, err := m.db.GetSong(songID)
		songName := songID
		if err == nil {
			songName = songInfo.Title
		}

		utils.Log.Debugf("Candidate: %s - totalMatches=%d, alignedMatches=%d, confidence=%.4f",
			songName, totalMatchesForSong, maxMatches, confidence)

		// Check if this is the best match so far
		if maxMatches >= m.minMatchesRequired && confidence >= m.minConfidence && confidence > bestScore {
			if err != nil {
				continue
			}

			bestScore = confidence
			bestResult = &MatchResult{
				SongID:          songID,
				Title:           songInfo.Title,
				Artist:          songInfo.Artist,
				FilePath:        songInfo.FilePath,
				ConfidenceScore: confidence,
				MatchOffset:     bestOffset,
				NumMatches:      maxMatches,
			}
		} else if maxMatches < m.minMatchesRequired {
			utils.Log.Debugf("  -> Rejected: alignedMatches (%d) < minRequired (%d)", maxMatches, m.minMatchesRequired)
		} else if confidence < m.minConfidence {
			utils.Log.Debugf("  -> Rejected: confidence (%.4f) < minConfidence (%.4f)", confidence, m.minConfidence)
		}
	}

	if bestResult == nil {
		// Log the best candidate even if rejected
		var bestCandidate string
		var bestCandidateScore float64
		for songID, offsets := range songMatches {
			binSize := 0.2
			histogram := CalculateOffsetHistogram(offsets, binSize)
			var maxMatches int = 0
			for _, count := range histogram {
				if count > maxMatches {
					maxMatches = count
				}
			}
			confidence := CalculateRobustConfidence(maxMatches, len(offsets), len(fragmentFingerprints))
			if confidence > bestCandidateScore {
				bestCandidateScore = confidence
				songInfo, _ := m.db.GetSong(songID)
				if songInfo != nil {
					bestCandidate = songInfo.Title
				} else {
					bestCandidate = songID
				}
			}
		}
		utils.Log.Warnf("No match passed threshold. Best candidate: %s with confidence %.4f (threshold: %.4f)",
			bestCandidate, bestCandidateScore, m.minConfidence)
		return nil, fmt.Errorf("no match above confidence threshold (min: %.2f)", m.minConfidence)
	}

	utils.Log.Infof("Match found: %s - %s (confidence: %.2f%%, alignedMatches: %d)",
		bestResult.Artist, bestResult.Title, bestResult.ConfidenceScore*100, bestResult.NumMatches)

	return bestResult, nil
}

// groupMatchesBySong groups matches by song ID
func (m *Matcher) groupMatchesBySong(matches []database.HashMatch) map[string][]float64 {
	songMatches := make(map[string][]float64)

	for _, match := range matches {
		songMatches[match.SongID] = append(songMatches[match.SongID], match.TimeOffset)
	}

	return songMatches
}

// GetTopMatches returns the top N matching songs
func (m *Matcher) GetTopMatches(fragmentFingerprints []fingerprint.Fingerprint, topN int) ([]*MatchResult, error) {
	if len(fragmentFingerprints) == 0 {
		return nil, fmt.Errorf("no fingerprints to match")
	}

	matches, err := m.db.Query(fragmentFingerprints)
	if err != nil {
		return nil, err
	}

	if len(matches) == 0 {
		return []*MatchResult{}, nil
	}

	songMatches := m.groupMatchesBySong(matches)
	var results []*MatchResult

	for songID, offsets := range songMatches {
		binSize := 0.2
		histogram := CalculateOffsetHistogram(offsets, binSize)

		var maxMatches int = 0
		var bestOffset float64 = 0.0

		for offset, count := range histogram {
			if count > maxMatches {
				maxMatches = count
				bestOffset = float64(offset) * binSize
			}
		}

		totalMatchesForSong := len(offsets)
		confidence := CalculateRobustConfidence(maxMatches, totalMatchesForSong, len(fragmentFingerprints))

		if maxMatches >= m.minMatchesRequired {
			songInfo, err := m.db.GetSong(songID)
			if err != nil {
				continue
			}

			results = append(results, &MatchResult{
				SongID:          songID,
				Title:           songInfo.Title,
				Artist:          songInfo.Artist,
				FilePath:        songInfo.FilePath,
				ConfidenceScore: confidence,
				MatchOffset:     bestOffset,
				NumMatches:      maxMatches,
			})
		}
	}

	// Sort by confidence (descending)
	sort.Slice(results, func(i, j int) bool {
		return results[i].ConfidenceScore > results[j].ConfidenceScore
	})

	// Return top N
	if len(results) > topN {
		results = results[:topN]
	}

	return results, nil
}
