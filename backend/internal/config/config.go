// Package config loads and validates the backend settings. It is the only
// package that reads environment variables.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultPort           = 8080
	defaultMaxUploadMB    = 5
	defaultAnalyzeSeconds = 15

	bytesPerMB = 1 << 20
)

// Config holds the validated settings of the application.
type Config struct {
	VisionAPIKey   string
	AllowedOrigin  string
	Port           int
	MaxUploadBytes int64
	AnalyzeTimeout time.Duration
}

// Load reads the settings from the environment. It fails if a required
// variable is missing or a number is invalid, so the app never starts with a
// broken configuration.
func Load() (Config, error) {
	apiKey, err := required("VISION_API_KEY")
	if err != nil {
		return Config{}, err
	}
	origin, err := required("ALLOWED_ORIGIN")
	if err != nil {
		return Config{}, err
	}
	port, err := positiveInt("PORT", defaultPort)
	if err != nil {
		return Config{}, err
	}
	maxUploadMB, err := positiveInt("MAX_UPLOAD_MB", defaultMaxUploadMB)
	if err != nil {
		return Config{}, err
	}
	analyzeSeconds, err := positiveInt("ANALYZE_TIMEOUT_SECONDS", defaultAnalyzeSeconds)
	if err != nil {
		return Config{}, err
	}

	return Config{
		VisionAPIKey:   apiKey,
		AllowedOrigin:  origin,
		Port:           port,
		MaxUploadBytes: int64(maxUploadMB) * bytesPerMB,
		AnalyzeTimeout: time.Duration(analyzeSeconds) * time.Second,
	}, nil
}

// String hides the API key so that logging a Config never leaks it.
func (c Config) String() string {
	return fmt.Sprintf(
		"VISION_API_KEY=**** ALLOWED_ORIGIN=%s PORT=%d MAX_UPLOAD_BYTES=%d ANALYZE_TIMEOUT=%s",
		c.AllowedOrigin, c.Port, c.MaxUploadBytes, c.AnalyzeTimeout,
	)
}

func required(name string) (string, error) {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return "", fmt.Errorf("missing required environment variable %s", name)
	}
	return value, nil
}

func positiveInt(name string, fallback int) (int, error) {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		return 0, fmt.Errorf("%s must be a positive integer, got %q", name, raw)
	}
	return value, nil
}
