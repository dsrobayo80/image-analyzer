package config

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

const fakeAPIKey = "fake-key-for-tests"

func TestLoadReadsAllVariables(t *testing.T) {
	setValidEnv(t)

	got, err := Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	want := Config{
		VisionAPIKey:   fakeAPIKey,
		AllowedOrigin:  "http://localhost:5173",
		Port:           9090,
		MaxUploadBytes: 2 * 1024 * 1024,
		AnalyzeTimeout: 30 * time.Second,
	}
	if got != want {
		t.Errorf("Load() = %v, want %v", got, want)
	}
}

func TestLoadUsesDefaultsForOptionalVariables(t *testing.T) {
	setValidEnv(t)
	t.Setenv("PORT", "")
	t.Setenv("MAX_UPLOAD_MB", "")
	t.Setenv("ANALYZE_TIMEOUT_SECONDS", "")

	got, err := Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	if got.Port != 8080 {
		t.Errorf("Port = %d, want 8080", got.Port)
	}
	if got.MaxUploadBytes != 5*1024*1024 {
		t.Errorf("MaxUploadBytes = %d, want 5 MB", got.MaxUploadBytes)
	}
	if got.AnalyzeTimeout != 15*time.Second {
		t.Errorf("AnalyzeTimeout = %s, want 15s", got.AnalyzeTimeout)
	}
}

func TestLoadFailsWithoutAPIKey(t *testing.T) {
	setValidEnv(t)
	t.Setenv("VISION_API_KEY", "")

	assertLoadFailsMentioning(t, "VISION_API_KEY")
}

func TestLoadFailsWithoutAllowedOrigin(t *testing.T) {
	setValidEnv(t)
	t.Setenv("ALLOWED_ORIGIN", "")

	assertLoadFailsMentioning(t, "ALLOWED_ORIGIN")
}

func TestLoadFailsWhenPortIsNotANumber(t *testing.T) {
	setValidEnv(t)
	t.Setenv("PORT", "abc")

	assertLoadFailsMentioning(t, "PORT")
}

func TestLoadFailsWhenMaxUploadIsZero(t *testing.T) {
	setValidEnv(t)
	t.Setenv("MAX_UPLOAD_MB", "0")

	assertLoadFailsMentioning(t, "MAX_UPLOAD_MB")
}

func TestStringHidesAPIKey(t *testing.T) {
	cfg := Config{VisionAPIKey: fakeAPIKey, Port: 8080}

	got := fmt.Sprintf("%v %+v %s", cfg, cfg, &cfg)

	if strings.Contains(got, fakeAPIKey) {
		t.Error("formatted Config contains the API key")
	}
	if !strings.Contains(got, "VISION_API_KEY=****") {
		t.Errorf("formatted Config = %q, want the key masked", got)
	}
}

// setValidEnv sets every variable so tests do not depend on the machine.
func setValidEnv(t *testing.T) {
	t.Helper()
	t.Setenv("VISION_API_KEY", fakeAPIKey)
	t.Setenv("ALLOWED_ORIGIN", "http://localhost:5173")
	t.Setenv("PORT", "9090")
	t.Setenv("MAX_UPLOAD_MB", "2")
	t.Setenv("ANALYZE_TIMEOUT_SECONDS", "30")
}

func assertLoadFailsMentioning(t *testing.T, variable string) {
	t.Helper()
	_, err := Load()
	if err == nil {
		t.Fatalf("Load() succeeded, want an error mentioning %s", variable)
	}
	if !strings.Contains(err.Error(), variable) {
		t.Errorf("error %q does not mention %s", err, variable)
	}
}
