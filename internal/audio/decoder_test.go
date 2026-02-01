package audio

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDecodeAudio(t *testing.T) {
	// Skip test if FFmpeg is not installed
	if !commandExists("ffmpeg") {
		t.Skip("FFmpeg not installed, skipping decoder tests")
	}

	// Use example_music files for testing
	testFile := findExampleMusicFile()
	if testFile == "" {
		t.Skip("No example music files found, skipping test")
	}

	t.Run("successful decode", func(t *testing.T) {
		audioData, err := DecodeAudio(testFile)
		require.NoError(t, err)
		require.NotNil(t, audioData)

		assert.Equal(t, 44100, audioData.SampleRate)
		assert.Equal(t, 1, audioData.Channels)
		assert.Greater(t, len(audioData.Samples), 0)
		assert.Greater(t, audioData.Duration, 0.0)

		// Verify samples are in valid range
		for i, sample := range audioData.Samples {
			assert.GreaterOrEqual(t, sample, -1.0, "Sample %d out of range (low)", i)
			assert.LessOrEqual(t, sample, 1.0, "Sample %d out of range (high)", i)
		}
	})

	t.Run("non-existent file", func(t *testing.T) {
		_, err := DecodeAudio("/non/existent/file.mp3")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "file not found")
	})

	t.Run("invalid file format", func(t *testing.T) {
		// Create a temporary text file
		tmpFile, err := os.CreateTemp("", "invalid-*.txt")
		require.NoError(t, err)
		defer os.Remove(tmpFile.Name())

		tmpFile.WriteString("not an audio file")
		tmpFile.Close()

		_, err = DecodeAudio(tmpFile.Name())
		assert.Error(t, err)
	})
}

func TestAudioData_ToMono(t *testing.T) {
	t.Run("already mono", func(t *testing.T) {
		original := &AudioData{
			Samples:    []float64{0.1, 0.2, 0.3, 0.4},
			SampleRate: 44100,
			Channels:   1,
			Duration:   4.0 / 44100.0,
		}

		mono := original.ToMono()
		assert.Equal(t, 1, mono.Channels)
		assert.Equal(t, len(original.Samples), len(mono.Samples))
		assert.Equal(t, original.Samples, mono.Samples)
	})

	t.Run("stereo to mono", func(t *testing.T) {
		stereo := &AudioData{
			Samples:    []float64{0.5, 0.3, 0.7, 0.1}, // L,R,L,R
			SampleRate: 44100,
			Channels:   2,
			Duration:   2.0 / 44100.0,
		}

		mono := stereo.ToMono()
		assert.Equal(t, 1, mono.Channels)
		assert.Equal(t, 2, len(mono.Samples))
		assert.InDelta(t, 0.4, mono.Samples[0], 0.001) // (0.5+0.3)/2
		assert.InDelta(t, 0.4, mono.Samples[1], 0.001) // (0.7+0.1)/2
	})
}

func TestAudioData_Normalize(t *testing.T) {
	t.Run("normalize varying amplitudes", func(t *testing.T) {
		audio := &AudioData{
			Samples:    []float64{0.1, 0.2, 0.5, -0.3},
			SampleRate: 44100,
			Channels:   1,
		}

		audio.Normalize()

		// Max absolute value should be 1.0 (or close to it)
		maxAbs := 0.0
		for _, sample := range audio.Samples {
			absVal := math.Abs(sample)
			if absVal > maxAbs {
				maxAbs = absVal
			}
		}
		assert.InDelta(t, 1.0, maxAbs, 0.001)
	})

	t.Run("normalize zero amplitude", func(t *testing.T) {
		audio := &AudioData{
			Samples:    []float64{0.0, 0.0, 0.0},
			SampleRate: 44100,
			Channels:   1,
		}

		audio.Normalize()
		// Should not crash or modify samples
		assert.Equal(t, []float64{0.0, 0.0, 0.0}, audio.Samples)
	})

	t.Run("normalize empty samples", func(t *testing.T) {
		audio := &AudioData{
			Samples:    []float64{},
			SampleRate: 44100,
			Channels:   1,
		}

		audio.Normalize()
		// Should not crash
		assert.Empty(t, audio.Samples)
	})
}

func TestAudioData_GetSegment(t *testing.T) {
	// Create test audio: 1 second at 44100 Hz = 44100 samples
	samples := make([]float64, 44100)
	for i := range samples {
		samples[i] = 0.5
	}

	audio := &AudioData{
		Samples:    samples,
		SampleRate: 44100,
		Channels:   1,
		Duration:   1.0,
	}

	t.Run("valid segment", func(t *testing.T) {
		segment, err := audio.GetSegment(0.0, 0.5)
		require.NoError(t, err)

		expectedSamples := 44100 / 2
		assert.Equal(t, expectedSamples, len(segment.Samples))
		assert.InDelta(t, 0.5, segment.Duration, 0.01)
	})

	t.Run("invalid time range - negative start", func(t *testing.T) {
		_, err := audio.GetSegment(-0.1, 0.5)
		assert.Error(t, err)
	})

	t.Run("invalid time range - end beyond duration", func(t *testing.T) {
		_, err := audio.GetSegment(0.0, 2.0)
		assert.Error(t, err)
	})

	t.Run("invalid time range - start after end", func(t *testing.T) {
		_, err := audio.GetSegment(0.5, 0.2)
		assert.Error(t, err)
	})
}

// Helper functions

func commandExists(cmd string) bool {
	_, err := os.LookPath(cmd)
	return err == nil
}

func findExampleMusicFile() string {
	// Try to find an example music file
	exampleDir := filepath.Join("..", "..", "example_music")
	if _, err := os.Stat(exampleDir); os.IsNotExist(err) {
		exampleDir = "../../example_music"
	}

	entries, err := os.ReadDir(exampleDir)
	if err != nil {
		return ""
	}

	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".flac" {
			return filepath.Join(exampleDir, entry.Name())
		}
	}
	return ""
}
