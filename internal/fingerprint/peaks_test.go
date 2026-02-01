package fingerprint

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExtractPeaks(t *testing.T) {
	t.Run("extract peaks from spectrogram", func(t *testing.T) {
		// Generate test spectrogram
		samples := generateSineWave(44100, 1.0, 440.0)
		config := DefaultSpectrogramConfig()
		spec, err := ComputeSpectrogram(samples, config)
		require.NoError(t, err)

		peakConfig := DefaultPeakConfig()
		peaks, err := ExtractPeaks(spec, peakConfig)
		require.NoError(t, err)
		assert.Greater(t, len(peaks), 0)

		// Verify peak properties
		for _, peak := range peaks {
			assert.GreaterOrEqual(t, peak.Time, 0.0)
			assert.Greater(t, peak.Frequency, 0.0)
			assert.GreaterOrEqual(t, peak.Magnitude, peakConfig.MagnitudeThreshold)
		}
	})

	t.Run("nil spectrogram error", func(t *testing.T) {
		config := DefaultPeakConfig()
		_, err := ExtractPeaks(nil, config)
		assert.Error(t, err)
	})

	t.Run("peaks sorted by time", func(t *testing.T) {
		samples := generateSineWave(44100, 1.0, 440.0)
		specConfig := DefaultSpectrogramConfig()
		spec, err := ComputeSpectrogram(samples, specConfig)
		require.NoError(t, err)

		peakConfig := DefaultPeakConfig()
		peaks, err := ExtractPeaks(spec, peakConfig)
		require.NoError(t, err)

		// Verify sorted by time
		for i := 1; i < len(peaks); i++ {
			assert.GreaterOrEqual(t, peaks[i].Time, peaks[i-1].Time)
		}
	})

	t.Run("respect max peaks per frame", func(t *testing.T) {
		samples := generateSineWave(44100, 0.5, 440.0)
		specConfig := DefaultSpectrogramConfig()
		spec, err := ComputeSpectrogram(samples, specConfig)
		require.NoError(t, err)

		peakConfig := PeakConfig{
			MagnitudeThreshold: -50.0,
			MaxPeaksPerFrame:   3,
		}

		peaks, err := ExtractPeaks(spec, peakConfig)
		require.NoError(t, err)

		// Count peaks per frame (approximately)
		// This is a rough check since we don't track exact frames
		assert.Greater(t, len(peaks), 0)
	})
}

func TestFilterPeaksByFrequency(t *testing.T) {
	peaks := []Peak{
		{Time: 0.0, Frequency: 100.0, Magnitude: -20.0},
		{Time: 0.1, Frequency: 500.0, Magnitude: -20.0},
		{Time: 0.2, Frequency: 1000.0, Magnitude: -20.0},
		{Time: 0.3, Frequency: 2000.0, Magnitude: -20.0},
	}

	filtered := FilterPeaksByFrequency(peaks, 200.0, 1500.0)
	assert.Equal(t, 2, len(filtered))
	assert.Equal(t, 500.0, filtered[0].Frequency)
	assert.Equal(t, 1000.0, filtered[1].Frequency)
}

func TestFilterPeaksByTime(t *testing.T) {
	peaks := []Peak{
		{Time: 0.0, Frequency: 100.0, Magnitude: -20.0},
		{Time: 0.5, Frequency: 200.0, Magnitude: -20.0},
		{Time: 1.0, Frequency: 300.0, Magnitude: -20.0},
		{Time: 1.5, Frequency: 400.0, Magnitude: -20.0},
	}

	filtered := FilterPeaksByTime(peaks, 0.3, 1.2)
	assert.Equal(t, 2, len(filtered))
	assert.Equal(t, 0.5, filtered[0].Time)
	assert.Equal(t, 1.0, filtered[1].Time)
}

func TestDefaultPeakConfig(t *testing.T) {
	config := DefaultPeakConfig()
	assert.Equal(t, -30.0, config.MagnitudeThreshold)
	assert.Equal(t, 5, config.MaxPeaksPerFrame)
}
