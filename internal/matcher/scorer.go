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

	// Apply sigmoid function with higher threshold to reduce false positives
	// Inflection point at 0.5 (50% of fingerprints must match)
	// Slope of 8 for smoother transition
	confidence := 1.0 / (1.0 + math.Exp(-8.0*(ratio-0.5)))

	// Clamp to [0, 1]
	if confidence < 0.0 {
		confidence = 0.0
	}
	if confidence > 1.0 {
		confidence = 1.0
	}

	return confidence
}

// CalculateRobustConfidence calculates confidence using multiple factors
// to reduce false positives from random hash collisions
func CalculateRobustConfidence(alignedMatches, totalMatchesForSong, totalQueryFingerprints int) float64 {
	if totalQueryFingerprints == 0 || totalMatchesForSong == 0 {
		return 0.0
	}

	// Factor 1: Alignment ratio - what percentage of total matches are aligned?
	// This is the PRIMARY indicator - random collisions scatter, real matches cluster
	// A real match should have >40% of matches aligned in the same time bin
	alignmentRatio := float64(alignedMatches) / float64(totalMatchesForSong)

	// Factor 2: Absolute match count
	// More aligned matches = more confidence
	// Using log scale with higher thresholds:
	// 50 matches -> 0.50, 100 matches -> 0.59, 200 matches -> 0.68, 500 matches -> 0.80
	matchCountFactor := math.Log10(float64(alignedMatches)+1) / math.Log10(1001)
	if matchCountFactor > 1.0 {
		matchCountFactor = 1.0
	}

	// Factor 3: Match density - matches per second of query audio
	// Higher density indicates stronger match
	// Assuming ~2100 fingerprints per second, expect ~100-300 matches/sec for good match
	queryDurationSec := float64(totalQueryFingerprints) / 2100.0
	if queryDurationSec < 1.0 {
		queryDurationSec = 1.0
	}
	matchDensity := float64(alignedMatches) / queryDurationSec
	// Normalize: 100 matches/sec = 0.33, 200 matches/sec = 0.67, 300 matches/sec = 1.0
	densityFactor := matchDensity / 300.0
	if densityFactor > 1.0 {
		densityFactor = 1.0
	}

	// Combine factors with weights (stricter)
	// - alignmentRatio is most important (45%) - real matches cluster in time
	// - matchCountFactor rewards absolute matches (30%) - more matches = more certain
	// - densityFactor considers match rate (25%) - good matches have high density
	rawScore := 0.45*alignmentRatio + 0.30*matchCountFactor + 0.25*densityFactor

	// Apply sigmoid for final score, inflection at 0.35 (stricter)
	confidence := 1.0 / (1.0 + math.Exp(-12.0*(rawScore-0.35)))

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
