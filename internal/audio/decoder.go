package audio

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"os/exec"
	"time"

	"github.com/yourusername/shazam/pkg/utils"
)

// FFmpegTimeout is the maximum time allowed for FFmpeg to decode a file
const FFmpegTimeout = 5 * time.Minute

// AudioData represents decoded audio in PCM format
type AudioData struct {
	Samples    []float64 // Audio samples normalized to [-1.0, 1.0]
	SampleRate int       // Sample rate in Hz (default: 44100)
	Channels   int       // Number of channels (1=mono, 2=stereo)
	Duration   float64   // Duration in seconds
}

// DecodeAudio decodes an audio file to PCM format using ffmpeg
// Supports: MP3, WAV, FLAC, OGG, M4A
func DecodeAudio(filePath string) (*AudioData, error) {
	utils.Log.Debugf("Decoding audio file: %s", filePath)

	// Check if file exists
	if !utils.FileExists(filePath) {
		return nil, fmt.Errorf("file not found: %s", filePath)
	}

	// Create context with timeout to prevent FFmpeg from hanging indefinitely
	ctx, cancel := context.WithTimeout(context.Background(), FFmpegTimeout)
	defer cancel()

	// Use ffmpeg to decode to raw PCM float32 data
	// -f f32le: output format float32 little-endian
	// -ar 44100: resample to 44100 Hz
	// -ac 1: convert to mono
	cmd := exec.CommandContext(ctx,
		"ffmpeg",
		"-i", filePath,
		"-f", "f32le",
		"-ar", "44100",
		"-ac", "1",
		"-",
	)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		utils.Log.Errorf("FFmpeg timeout after %v for file: %s", FFmpegTimeout, filePath)
		return nil, fmt.Errorf("ffmpeg timeout: decoding took longer than %v", FFmpegTimeout)
	}
	if err != nil {
		utils.Log.Errorf("FFmpeg error for file %s: %v - %s", filePath, err, stderr.String())
		return nil, fmt.Errorf("ffmpeg error: %v - %s", err, stderr.String())
	}

	// Read float32 samples from stdout
	reader := bytes.NewReader(stdout.Bytes())
	var samples []float64

	for {
		var sample float32
		err := binary.Read(reader, binary.LittleEndian, &sample)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("error reading audio data: %v", err)
		}

		// Convert float32 to float64 and ensure it's in [-1.0, 1.0]
		normalized := float64(sample)
		if normalized > 1.0 {
			normalized = 1.0
		} else if normalized < -1.0 {
			normalized = -1.0
		}
		samples = append(samples, normalized)
	}

	if len(samples) == 0 {
		return nil, fmt.Errorf("no audio samples decoded from file")
	}

	sampleRate := 44100
	duration := float64(len(samples)) / float64(sampleRate)

	utils.Log.Debugf("Decoded %d samples, duration: %.2fs", len(samples), duration)

	return &AudioData{
		Samples:    samples,
		SampleRate: sampleRate,
		Channels:   1, // Always mono after conversion
		Duration:   duration,
	}, nil
}

// ToMono converts stereo audio to mono by averaging channels
// If already mono, returns a copy of the data
func (a *AudioData) ToMono() *AudioData {
	if a.Channels == 1 {
		// Already mono, return copy
		samplesCopy := make([]float64, len(a.Samples))
		copy(samplesCopy, a.Samples)
		return &AudioData{
			Samples:    samplesCopy,
			SampleRate: a.SampleRate,
			Channels:   1,
			Duration:   a.Duration,
		}
	}

	// Convert stereo to mono by averaging
	monoSamples := make([]float64, len(a.Samples)/2)
	for i := 0; i < len(monoSamples); i++ {
		left := a.Samples[i*2]
		right := a.Samples[i*2+1]
		monoSamples[i] = (left + right) / 2.0
	}

	return &AudioData{
		Samples:    monoSamples,
		SampleRate: a.SampleRate,
		Channels:   1,
		Duration:   float64(len(monoSamples)) / float64(a.SampleRate),
	}
}

// Normalize adjusts the amplitude of all samples to maximize dynamic range
func (a *AudioData) Normalize() {
	if len(a.Samples) == 0 {
		return
	}

	// Find maximum absolute value
	maxAbs := 0.0
	for _, sample := range a.Samples {
		absVal := math.Abs(sample)
		if absVal > maxAbs {
			maxAbs = absVal
		}
	}

	// Avoid division by zero
	if maxAbs == 0.0 {
		return
	}

	// Scale to [-1.0, 1.0]
	scale := 1.0 / maxAbs
	for i := range a.Samples {
		a.Samples[i] *= scale
	}

	utils.Log.Debugf("Normalized audio with scale factor: %.4f", scale)
}

// GetSegment extracts a segment of audio from startTime to endTime (in seconds)
func (a *AudioData) GetSegment(startTime, endTime float64) (*AudioData, error) {
	if startTime < 0 || endTime > a.Duration || startTime >= endTime {
		return nil, fmt.Errorf("invalid time range: %.2f-%.2f (duration: %.2f)", startTime, endTime, a.Duration)
	}

	startSample := int(startTime * float64(a.SampleRate))
	endSample := int(endTime * float64(a.SampleRate))

	if endSample > len(a.Samples) {
		endSample = len(a.Samples)
	}

	segmentSamples := make([]float64, endSample-startSample)
	copy(segmentSamples, a.Samples[startSample:endSample])

	return &AudioData{
		Samples:    segmentSamples,
		SampleRate: a.SampleRate,
		Channels:   a.Channels,
		Duration:   float64(len(segmentSamples)) / float64(a.SampleRate),
	}, nil
}
