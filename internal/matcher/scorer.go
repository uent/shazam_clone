package matcher

import "math"

// CalculateConfidence calculates a confidence score based on the number of matches
// Returns a value between 0.0 and 1.0
func CalculateConfidence(numMatches, totalFingerprints int) float64 {
	if totalFingerprints == 0 {
		return 0.0
	}

	// Basic confidence: ratio of matches to total fingerprints
	ratio := float64(numMatches) / float64(totalFingerprints)

	// Apply sigmoid function to compress the range nicely
	// This gives better discrimination between good and bad matches
	confidence := 1.0 / (1.0 + math.Exp(-10.0*(ratio-0.3)))

	// Clamp to [0, 1]
	if confidence < 0.0 {
		confidence = 0.0
	}
	if confidence > 1.0 {
		confidence = 1.0
	}

	return confidence
}

// CalculateOffsetHistogram groups time offsets into bins
// Returns a histogram: bin_index -> count
func CalculateOffsetHistogram(offsets []float64, binSize float64) map[int]int {
	histogram := make(map[int]int)

	for _, offset := range offsets {
		// Convert offset to bin index
		bin := int(math.Round(offset / binSize))
		histogram[bin]++
	}

	return histogram
}

// GetBestOffset returns the offset with the most matches
func GetBestOffset(histogram map[int]int, binSize float64) (float64, int) {
	var maxCount int = 0
	var bestBin int = 0

	for bin, count := range histogram {
		if count > maxCount {
			maxCount = count
			bestBin = bin
		}
	}

	return float64(bestBin) * binSize, maxCount
}
