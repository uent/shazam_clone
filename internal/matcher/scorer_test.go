package matcher

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCalculateConfidence(t *testing.T) {
	tests := []struct {
		name               string
		numMatches         int
		totalFingerprints  int
		expectedConfidence float64
		minConfidence      float64
	}{
		{"perfect match", 100, 100, 0.9, 0.9},
		{"good match", 50, 100, 0.5, 0.3},
		{"poor match", 10, 100, 0.1, 0.0},
		{"no matches", 0, 100, 0.0, 0.0},
		{"zero total", 10, 0, 0.0, 0.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			confidence := CalculateConfidence(tt.numMatches, tt.totalFingerprints)
			assert.GreaterOrEqual(t, confidence, tt.minConfidence)
			assert.LessOrEqual(t, confidence, 1.0)
			assert.GreaterOrEqual(t, confidence, 0.0)
		})
	}
}

func TestCalculateOffsetHistogram(t *testing.T) {
	offsets := []float64{1.0, 1.2, 1.5, 2.0, 2.1, 5.0}
	binSize := 0.5

	histogram := CalculateOffsetHistogram(offsets, binSize)

	// Offsets 1.0, 1.2 should be in bin 2 (1.0/0.5 = 2)
	// Offsets 1.5 should be in bin 3
	// Offsets 2.0, 2.1 should be in bin 4
	// Offset 5.0 should be in bin 10

	assert.Greater(t, len(histogram), 0)

	// Check that we have some bins with counts
	totalCount := 0
	for _, count := range histogram {
		totalCount += count
	}
	assert.Equal(t, len(offsets), totalCount)
}

func TestGetBestOffset(t *testing.T) {
	histogram := map[int]int{
		0: 2,
		1: 5,  // Best offset
		2: 3,
		3: 1,
	}

	bestOffset, maxCount := GetBestOffset(histogram, 0.5)
	assert.Equal(t, 5, maxCount)
	assert.Equal(t, 0.5, bestOffset)  // bin 1 * 0.5
}

func TestGetBestOffset_EmptyHistogram(t *testing.T) {
	histogram := map[int]int{}

	bestOffset, maxCount := GetBestOffset(histogram, 0.5)
	assert.Equal(t, 0, maxCount)
	assert.Equal(t, 0.0, bestOffset)
}
