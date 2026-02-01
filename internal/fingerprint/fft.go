package fingerprint

import (
	"fmt"
	"math"
	"runtime/debug"

	"github.com/madelynnblue/go-dsp/fft"
	"github.com/yourusername/shazam/pkg/utils"
)

// SpectrogramConfig holds configuration for spectrogram computation
type SpectrogramConfig struct {
	SampleRate int // Sample rate in Hz (e.g., 44100)
	WindowSize int // FFT window size in samples (e.g., 4096)
	HopSize    int // Hop size for overlapping windows (e.g., 512)
}

// DefaultSpectrogramConfig returns default configuration
func DefaultSpectrogramConfig() SpectrogramConfig {
	return SpectrogramConfig{
		SampleRate: 44100,
		WindowSize: 4096,
		HopSize:    512,
	}
}

// Spectrogram represents the time-frequency representation of audio
type Spectrogram struct {
	TimeFrames  []float64   // Time of each frame (in seconds)
	Frequencies []float64   // Frequency bins (in Hz)
	Magnitudes  [][]float64 // [time][frequency] magnitude values
}

// ComputeSpectrogram calculates the spectrogram using FFT
func ComputeSpectrogram(samples []float64, config SpectrogramConfig) (spectrogram *Spectrogram, err error) {
	// Recover from any panics in FFT library
	defer func() {
		if r := recover(); r != nil {
			stack := debug.Stack()
			utils.Log.Errorf("PANIC in spectrogram computation: %v", r)
			utils.Log.Errorf("Stack trace:\n%s", string(stack))
			err = fmt.Errorf("spectrogram computation panic: %v", r)
			spectrogram = nil
		}
	}()

	if len(samples) == 0 {
		return nil, fmt.Errorf("empty audio samples")
	}

	if config.WindowSize <= 0 || config.HopSize <= 0 {
		return nil, fmt.Errorf("invalid window size or hop size")
	}

	utils.Log.Debugf("Computing spectrogram: %d samples, window=%d, hop=%d",
		len(samples), config.WindowSize, config.HopSize)

	// Calculate number of frames
	numFrames := (len(samples)-config.WindowSize)/config.HopSize + 1
	if numFrames <= 0 {
		return nil, fmt.Errorf("audio too short for given window size")
	}

	// Check for potential memory issues with very long audio
	estimatedMemMB := (numFrames * (config.WindowSize/2 + 1) * 8) / (1024 * 1024)
	if estimatedMemMB > 500 {
		utils.Log.Warnf("Large spectrogram will use ~%d MB of memory", estimatedMemMB)
	}

	// Frequency bins (only positive frequencies, up to Nyquist)
	numFreqBins := config.WindowSize/2 + 1
	frequencies := make([]float64, numFreqBins)
	for i := range frequencies {
		frequencies[i] = float64(i) * float64(config.SampleRate) / float64(config.WindowSize)
	}

	// Time frames
	timeFrames := make([]float64, numFrames)
	magnitudes := make([][]float64, numFrames)

	// Hann window for reducing spectral leakage
	hannWindow := makeHannWindow(config.WindowSize)

	// Process each frame
	for frameIdx := 0; frameIdx < numFrames; frameIdx++ {
		startIdx := frameIdx * config.HopSize
		endIdx := startIdx + config.WindowSize

		// Bounds check to prevent panic
		if endIdx > len(samples) {
			utils.Log.Warnf("Frame %d exceeds sample bounds, stopping at frame %d", frameIdx, frameIdx-1)
			break
		}

		// Extract frame
		frame := make([]float64, config.WindowSize)
		copy(frame, samples[startIdx:endIdx])

		// Apply Hann window
		for i := range frame {
			frame[i] *= hannWindow[i]
		}

		// Compute FFT with additional safety
		spectrum := fft.FFTReal(frame)
		if spectrum == nil {
			return nil, fmt.Errorf("FFT returned nil for frame %d", frameIdx)
		}

		// Calculate magnitudes (only positive frequencies)
		frameMagnitudes := make([]float64, numFreqBins)
		for i := 0; i < numFreqBins && i < len(spectrum); i++ {
			real := real(spectrum[i])
			imag := imag(spectrum[i])
			magnitude := math.Sqrt(real*real + imag*imag)

			// Convert to log scale (dB) to compress dynamic range
			if magnitude > 0 {
				frameMagnitudes[i] = 20 * math.Log10(magnitude + 1e-10)
			} else {
				frameMagnitudes[i] = -100.0 // Very low value for zero magnitude
			}
		}

		timeFrames[frameIdx] = float64(startIdx) / float64(config.SampleRate)
		magnitudes[frameIdx] = frameMagnitudes
	}

	utils.Log.Debugf("Computed spectrogram: %d frames x %d frequency bins", numFrames, numFreqBins)

	return &Spectrogram{
		TimeFrames:  timeFrames,
		Frequencies: frequencies,
		Magnitudes:  magnitudes,
	}, nil
}

// makeHannWindow creates a Hann window of given size
func makeHannWindow(size int) []float64 {
	window := make([]float64, size)
	for i := 0; i < size; i++ {
		window[i] = 0.5 * (1.0 - math.Cos(2.0*math.Pi*float64(i)/float64(size-1)))
	}
	return window
}

// GetMagnitudeAt returns the magnitude at a specific time and frequency
func (s *Spectrogram) GetMagnitudeAt(timeIdx, freqIdx int) (float64, error) {
	if timeIdx < 0 || timeIdx >= len(s.TimeFrames) {
		return 0, fmt.Errorf("time index out of range: %d", timeIdx)
	}
	if freqIdx < 0 || freqIdx >= len(s.Frequencies) {
		return 0, fmt.Errorf("frequency index out of range: %d", freqIdx)
	}
	return s.Magnitudes[timeIdx][freqIdx], nil
}

// Dimensions returns the dimensions of the spectrogram (time frames, frequency bins)
func (s *Spectrogram) Dimensions() (int, int) {
	return len(s.TimeFrames), len(s.Frequencies)
}
