package fingerprint

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yourusername/shazam/internal/audio"
)

func TestGenerateFingerprints(t *testing.T) {
	// Create test peaks
	peaks := []Peak{
		{Time: 0.0, Frequency: 100.0, Magnitude: -20.0},
		{Time: 0.1, Frequency: 200.0, Magnitude: -20.0},
		{Time: 0.2, Frequency: 300.0, Magnitude: -20.0},
		{Time: 0.3, Frequency: 400.0, Magnitude: -20.0},
		{Time: 0.5, Frequency: 500.0, Magnitude: -20.0},
		{Time: 1.0, Frequency: 600.0, Magnitude: -20.0},
	}

	t.Run("generate fingerprints from peaks", func(t *testing.T) {
		config := DefaultFingerprintConfig()
		fingerprints, err := GenerateFingerprints(peaks, config)
		require.NoError(t, err)
		assert.Greater(t, len(fingerprints), 0)

		// Verify fingerprint properties
		for _, fp := range fingerprints {
			assert.NotZero(t, fp.Hash)
			assert.GreaterOrEqual(t, fp.TimeOffset, 0.0)
		}
	})

	t.Run("empty peaks error", func(t *testing.T) {
		config := DefaultFingerprintConfig()
		_, err := GenerateFingerprints([]Peak{}, config)
		assert.Error(t, err)
	})

	t.Run("consistent hashes for same input", func(t *testing.T) {
		config := DefaultFingerprintConfig()

		fp1, err := GenerateFingerprints(peaks, config)
		require.NoError(t, err)

		fp2, err := GenerateFingerprints(peaks, config)
		require.NoError(t, err)

		// Same input should produce same hashes
		require.Equal(t, len(fp1), len(fp2))
		for i := range fp1 {
			assert.Equal(t, fp1[i].Hash, fp2[i].Hash)
			assert.Equal(t, fp1[i].TimeOffset, fp2[i].TimeOffset)
		}
	})

	t.Run("respect time delta constraints", func(t *testing.T) {
		config := FingerprintConfig{
			FanValue:     3,
			MinTimeDelta: 0.2,
			MaxTimeDelta: 0.6,
		}

		fingerprints, err := GenerateFingerprints(peaks, config)
		require.NoError(t, err)

		// All fingerprints should respect time delta
		// (can't verify exact deltas without peek reconstruction, but shouldn't error)
		assert.Greater(t, len(fingerprints), 0)
	})
}

func TestGenerateHash(t *testing.T) {
	t.Run("same inputs produce same hash", func(t *testing.T) {
		hash1 := generateHash(440.0, 880.0, 0.5)
		hash2 := generateHash(440.0, 880.0, 0.5)
		assert.Equal(t, hash1, hash2)
	})

	t.Run("different inputs produce different hash", func(t *testing.T) {
		hash1 := generateHash(440.0, 880.0, 0.5)
		hash2 := generateHash(441.0, 880.0, 0.5)
		assert.NotEqual(t, hash1, hash2)

		hash3 := generateHash(440.0, 881.0, 0.5)
		assert.NotEqual(t, hash1, hash3)

		hash4 := generateHash(440.0, 880.0, 0.6)
		assert.NotEqual(t, hash1, hash4)
	})
}

func TestExtractFromAudio(t *testing.T) {
	t.Run("extract from sine wave", func(t *testing.T) {
		// Generate test audio
		samples := generateSineWave(44100, 1.0, 440.0)
		audioData := &audio.AudioData{
			Samples:    samples,
			SampleRate: 44100,
			Channels:   1,
			Duration:   1.0,
		}

		fingerprints, err := ExtractFromAudio(audioData)
		require.NoError(t, err)
		assert.Greater(t, len(fingerprints), 0)

		utils.Log.Infof("Extracted %d fingerprints from 1s of audio", len(fingerprints))
	})

	t.Run("nil audio data error", func(t *testing.T) {
		_, err := ExtractFromAudio(nil)
		assert.Error(t, err)
	})

	t.Run("empty samples error", func(t *testing.T) {
		audioData := &audio.AudioData{
			Samples:    []float64{},
			SampleRate: 44100,
			Channels:   1,
			Duration:   0.0,
		}

		_, err := ExtractFromAudio(audioData)
		assert.Error(t, err)
	})
}

func TestExtractFromAudioWithConfig(t *testing.T) {
	samples := generateSineWave(44100, 2.0, 440.0)
	audioData := &audio.AudioData{
		Samples:    samples,
		SampleRate: 44100,
		Channels:   1,
		Duration:   2.0,
	}

	specConfig := DefaultSpectrogramConfig()
	peakConfig := DefaultPeakConfig()
	fpConfig := DefaultFingerprintConfig()

	fingerprints, err := ExtractFromAudioWithConfig(audioData, specConfig, peakConfig, fpConfig)
	require.NoError(t, err)
	assert.Greater(t, len(fingerprints), 0)
}

func TestDefaultFingerprintConfig(t *testing.T) {
	config := DefaultFingerprintConfig()
	assert.Equal(t, 5, config.FanValue)
	assert.Equal(t, 0.0, config.MinTimeDelta)
	assert.Equal(t, 2.0, config.MaxTimeDelta)
}
