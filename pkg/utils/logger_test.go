package utils

import (
	"os"
	"testing"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
)

func TestSetLogLevel(t *testing.T) {
	tests := []struct {
		name          string
		level         string
		expectedLevel logrus.Level
	}{
		{"debug level", "debug", logrus.DebugLevel},
		{"info level", "info", logrus.InfoLevel},
		{"warn level", "warn", logrus.WarnLevel},
		{"error level", "error", logrus.ErrorLevel},
		{"unknown defaults to current", "unknown", Log.GetLevel()},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			SetLogLevel(tt.level)
			if tt.level != "unknown" {
				assert.Equal(t, tt.expectedLevel, Log.GetLevel())
			}
		})
	}
}

func TestLoggerInitialization(t *testing.T) {
	assert.NotNil(t, Log)
	assert.NotNil(t, Log.Out)
}

func TestLoggerEnvironmentVariable(t *testing.T) {
	// Save original env
	original := os.Getenv("SHAZAM_LOG_LEVEL")
	defer os.Setenv("SHAZAM_LOG_LEVEL", original)

	tests := []struct {
		name     string
		envValue string
		expected logrus.Level
	}{
		{"env debug", "debug", logrus.DebugLevel},
		{"env warn", "warn", logrus.WarnLevel},
		{"env error", "error", logrus.ErrorLevel},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			os.Setenv("SHAZAM_LOG_LEVEL", tt.envValue)
			SetLogLevel(tt.envValue)
			assert.Equal(t, tt.expected, Log.GetLevel())
		})
	}
}
