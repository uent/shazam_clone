package fingerprint

import (
	"fmt"

	"github.com/yourusername/shazam/internal/audio"
	"github.com/yourusername/shazam/pkg/utils"
)

// Fingerprint represents a unique hash of audio characteristics
type Fingerprint struct {
	Hash       uint64  // Combinatorial hash of peak pair
	TimeOffset float64 // Time offset in the song (seconds)
}

// FingerprintConfig holds configuration for fingerprint generation
type FingerprintConfig struct {
	FanValue     int     // Number of forward peaks to combine with each anchor
	MinTimeDelta float64 // Minimum time delta between peaks (seconds)
	MaxTimeDelta float64 // Maximum time delta between peaks (seconds)
}

// DefaultFingerprintConfig returns default configuration
func DefaultFingerprintConfig() FingerprintConfig {
	return FingerprintConfig{
		FanValue:     5,    // Combine each peak with next 5 peaks
		MinTimeDelta: 0.0,  // No minimum
		MaxTimeDelta: 2.0,  // Max 2 seconds apart
	}
}

// GenerateFingerprints creates fingerprint hashes from peaks
func GenerateFingerprints(peaks []Peak, config FingerprintConfig) ([]Fingerprint, error) {
	if len(peaks) == 0 {
		return nil, fmt.Errorf("no peaks provided")
	}

	utils.Log.Debugf("Generating fingerprints from %d peaks", len(peaks))

	var fingerprints []Fingerprint

	// For each peak (anchor), combine with future peaks
	for i := 0; i < len(peaks); i++ {
		anchor := peaks[i]

		// Combine with next FanValue peaks
		for j := 1; j <= config.FanValue && i+j < len(peaks); j++ {
			target := peaks[i+j]

			// Calculate time delta
			timeDelta := target.Time - anchor.Time

			// Check if within valid time range
			if timeDelta < config.MinTimeDelta || timeDelta > config.MaxTimeDelta {
				continue
			}

			// Generate hash from peak pair
			hash := generateHash(anchor.Frequency, target.Frequency, timeDelta)

			fingerprint := Fingerprint{
				Hash:       hash,
				TimeOffset: anchor.Time,
			}

			fingerprints = append(fingerprints, fingerprint)
		}
	}

	utils.Log.Debugf("Generated %d fingerprints", len(fingerprints))

	return fingerprints, nil
}

// generateHash creates a unique hash from two frequencies and time delta
// Hash format: freq1 (20 bits) | freq2 (20 bits) | timeDelta (24 bits)
func generateHash(freq1, freq2, timeDelta float64) uint64 {
	// Quantize frequencies to integers (Hz)
	f1 := uint64(freq1)
	f2 := uint64(freq2)

	// Quantize time delta to milliseconds
	dt := uint64(timeDelta * 1000)

	// Combine into 64-bit hash
	// Use bit shifting to pack values
	hash := (f1 & 0xFFFFF) << 44 |  // 20 bits for freq1
		(f2 & 0xFFFFF) << 24 | // 20 bits for freq2
		(dt & 0xFFFFFF) // 24 bits for time delta

	return hash
}

// ExtractFromAudio is a convenience function that extracts fingerprints from audio data
// It performs the entire pipeline: FFT -> peaks -> fingerprints
func ExtractFromAudio(audioData *audio.AudioData) ([]Fingerprint, error) {
	// Use default configurations
	specConfig := DefaultSpectrogramConfig()
	peakConfig := DefaultPeakConfig()
	fpConfig := DefaultFingerprintConfig()

	// Override sample rate from audio
	specConfig.SampleRate = audioData.SampleRate

	return ExtractFromAudioWithConfig(audioData, specConfig, peakConfig, fpConfig)
}

// ExtractFromAudioWithConfig extracts fingerprints with custom configurations
func ExtractFromAudioWithConfig(
	audioData *audio.AudioData,
	specConfig SpectrogramConfig,
	peakConfig PeakConfig,
	fpConfig FingerprintConfig,
) ([]Fingerprint, error) {
	if audioData == nil || len(audioData.Samples) == 0 {
		return nil, fmt.Errorf("empty audio data")
	}

	utils.Log.Infof("Extracting fingerprints from %.2fs of audio", audioData.Duration)

	// Step 1: Compute spectrogram
	spec, err := ComputeSpectrogram(audioData.Samples, specConfig)
	if err != nil {
		return nil, fmt.Errorf("spectrogram computation failed: %v", err)
	}

	// Step 2: Extract peaks
	peaks, err := ExtractPeaks(spec, peakConfig)
	if err != nil {
		return nil, fmt.Errorf("peak extraction failed: %v", err)
	}

	if len(peaks) == 0 {
		return nil, fmt.Errorf("no peaks found in audio")
	}

	// Step 3: Generate fingerprints
	fingerprints, err := GenerateFingerprints(peaks, fpConfig)
	if err != nil {
		return nil, fmt.Errorf("fingerprint generation failed: %v", err)
	}

	utils.Log.Infof("Extracted %d fingerprints (%.1f per second)",
		len(fingerprints), float64(len(fingerprints))/audioData.Duration)

	return fingerprints, nil
}
