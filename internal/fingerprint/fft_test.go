package fingerprint

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestComputeSpectrogram(t *testing.T) {
	t.Run("valid audio generates spectrogram", func(t *testing.T) {
		// Generate 1 second of 440 Hz sine wave
		sampleRate := 44100
		duration := 1.0
		frequency := 440.0

		samples := generateSineWave(sampleRate, duration, frequency)

		config := DefaultSpectrogramConfig()
		config.SampleRate = sampleRate

		spec, err := ComputeSpectrogram(samples, config)
		require.NoError(t, err)
		require.NotNil(t, spec)

		timeFrames, freqBins := spec.Dimensions()
		assert.Greater(t, timeFrames, 0)
		assert.Greater(t, freqBins, 0)

		// Check that we have the expected frequency bins
		assert.Equal(t, config.WindowSize/2+1, freqBins)
	})

	t.Run("empty samples error", func(t *testing.T) {
		config := DefaultSpectrogramConfig()
		_, err := ComputeSpectrogram([]float64{}, config)
		assert.Error(t, err)
	})

	t.Run("audio too short error", func(t *testing.T) {
		samples := make([]float64, 100) // Shorter than window size
		config := DefaultSpectrogramConfig()
		_, err := ComputeSpectrogram(samples, config)
		assert.Error(t, err)
	})

	t.Run("invalid window size", func(t *testing.T) {
		samples := make([]float64, 10000)
		config := SpectrogramConfig{
			SampleRate: 44100,
			WindowSize: 0,
			HopSize:    512,
		}
		_, err := ComputeSpectrogram(samples, config)
		assert.Error(t, err)
	})
}

func TestSpectrogram_GetMagnitudeAt(t *testing.T) {
	samples := generateSineWave(44100, 1.0, 440.0)
	config := DefaultSpectrogramConfig()

	spec, err := ComputeSpectrogram(samples, config)
	require.NoError(t, err)

	t.Run("valid indices", func(t *testing.T) {
		mag, err := spec.GetMagnitudeAt(0, 0)
		assert.NoError(t, err)
		assert.NotZero(t, mag)
	})

	t.Run("invalid time index", func(t *testing.T) {
		_, err := spec.GetMagnitudeAt(99999, 0)
		assert.Error(t, err)
	})

	t.Run("invalid frequency index", func(t *testing.T) {
		_, err := spec.GetMagnitudeAt(0, 99999)
		assert.Error(t, err)
	})
}

func TestSpectrogram_Dimensions(t *testing.T) {
	samples := generateSineWave(44100, 0.5, 440.0)
	config := DefaultSpectrogramConfig()

	spec, err := ComputeSpectrogram(samples, config)
	require.NoError(t, err)

	timeFrames, freqBins := spec.Dimensions()
	assert.Greater(t, timeFrames, 0)
	assert.Greater(t, freqBins, 0)
	assert.Equal(t, len(spec.TimeFrames), timeFrames)
	assert.Equal(t, len(spec.Frequencies), freqBins)
}

func TestDefaultSpectrogramConfig(t *testing.T) {
	config := DefaultSpectrogramConfig()
	assert.Equal(t, 44100, config.SampleRate)
	assert.Equal(t, 4096, config.WindowSize)
	assert.Equal(t, 512, config.HopSize)
}

func TestMakeHannWindow(t *testing.T) {
	window := makeHannWindow(1024)
	assert.Equal(t, 1024, len(window))

	// Hann window should start and end near 0
	assert.InDelta(t, 0.0, window[0], 0.01)
	assert.InDelta(t, 0.0, window[len(window)-1], 0.01)

	// Middle should be near 1.0
	assert.InDelta(t, 1.0, window[len(window)/2], 0.1)
}

// Helper function to generate sine wave for testing
func generateSineWave(sampleRate int, duration float64, frequency float64) []float64 {
	numSamples := int(float64(sampleRate) * duration)
	samples := make([]float64, numSamples)

	for i := 0; i < numSamples; i++ {
		t := float64(i) / float64(sampleRate)
		samples[i] = math.Sin(2.0 * math.Pi * frequency * t)
	}

	return samples
}
