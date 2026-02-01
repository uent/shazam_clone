package fingerprint

import (
	"fmt"
	"sort"

	"github.com/yourusername/shazam/pkg/utils"
)

// Peak represents a local maximum in the spectrogram
type Peak struct {
	Time      float64 // Time in seconds
	Frequency float64 // Frequency in Hz
	Magnitude float64 // Amplitude (dB)
}

// PeakConfig holds configuration for peak detection
type PeakConfig struct {
	MagnitudeThreshold float64 // Minimum magnitude to consider (dB)
	MaxPeaksPerFrame   int     // Maximum peaks to extract per time frame
}

// DefaultPeakConfig returns default configuration
func DefaultPeakConfig() PeakConfig {
	return PeakConfig{
		MagnitudeThreshold: -30.0, // -30 dB threshold
		MaxPeaksPerFrame:   5,     // Top 5 peaks per frame
	}
}

// ExtractPeaks finds local maxima in the spectrogram
func ExtractPeaks(spec *Spectrogram, config PeakConfig) ([]Peak, error) {
	if spec == nil {
		return nil, fmt.Errorf("spectrogram is nil")
	}

	numTimeFrames, numFreqBins := spec.Dimensions()
	if numTimeFrames == 0 || numFreqBins == 0 {
		return nil, fmt.Errorf("empty spectrogram")
	}

	utils.Log.Debugf("Extracting peaks from %dx%d spectrogram", numTimeFrames, numFreqBins)

	var allPeaks []Peak

	// Process each time frame
	for timeIdx := 0; timeIdx < numTimeFrames; timeIdx++ {
		framePeaks := make([]Peak, 0, config.MaxPeaksPerFrame)

		// Find peaks in this frame (local maxima in frequency dimension)
		for freqIdx := 1; freqIdx < numFreqBins-1; freqIdx++ {
			magnitude := spec.Magnitudes[timeIdx][freqIdx]

			// Check if above threshold
			if magnitude < config.MagnitudeThreshold {
				continue
			}

			// Check if local maximum (higher than neighbors)
			prevMag := spec.Magnitudes[timeIdx][freqIdx-1]
			nextMag := spec.Magnitudes[timeIdx][freqIdx+1]

			if magnitude > prevMag && magnitude > nextMag {
				// This is a peak
				peak := Peak{
					Time:      spec.TimeFrames[timeIdx],
					Frequency: spec.Frequencies[freqIdx],
					Magnitude: magnitude,
				}
				framePeaks = append(framePeaks, peak)
			}
		}

		// Sort peaks by magnitude (descending) and keep top N
		sort.Slice(framePeaks, func(i, j int) bool {
			return framePeaks[i].Magnitude > framePeaks[j].Magnitude
		})

		// Keep only top peaks
		if len(framePeaks) > config.MaxPeaksPerFrame {
			framePeaks = framePeaks[:config.MaxPeaksPerFrame]
		}

		allPeaks = append(allPeaks, framePeaks...)
	}

	// Sort all peaks by time
	sort.Slice(allPeaks, func(i, j int) bool {
		return allPeaks[i].Time < allPeaks[j].Time
	})

	utils.Log.Debugf("Extracted %d peaks total", len(allPeaks))

	return allPeaks, nil
}

// FilterPeaksByFrequency filters peaks within a frequency range
func FilterPeaksByFrequency(peaks []Peak, minFreq, maxFreq float64) []Peak {
	filtered := make([]Peak, 0, len(peaks))
	for _, peak := range peaks {
		if peak.Frequency >= minFreq && peak.Frequency <= maxFreq {
			filtered = append(filtered, peak)
		}
	}
	return filtered
}

// FilterPeaksByTime filters peaks within a time range
func FilterPeaksByTime(peaks []Peak, minTime, maxTime float64) []Peak {
	filtered := make([]Peak, 0, len(peaks))
	for _, peak := range peaks {
		if peak.Time >= minTime && peak.Time <= maxTime {
			filtered = append(filtered, peak)
		}
	}
	return filtered
}
