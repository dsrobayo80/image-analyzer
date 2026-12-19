package validation

import (
	"errors"
	"testing"
)

// First bytes that identify each file type.
const (
	jpegContent = "\xFF\xD8\xFF\xE0"
	pngContent  = "\x89PNG\r\n\x1a\n"
	webpContent = "RIFF\x00\x00\x00\x00WEBPVP8 "
	gifContent  = "GIF89a"
)

func TestImageAcceptsJPEG(t *testing.T) {
	assertResult(t, []byte(jpegContent), nil)
}

func TestImageAcceptsPNG(t *testing.T) {
	assertResult(t, []byte(pngContent), nil)
}

func TestImageAcceptsWEBP(t *testing.T) {
	assertResult(t, []byte(webpContent), nil)
}

func TestImageRejectsEmptyFile(t *testing.T) {
	assertResult(t, nil, ErrEmpty)
}

func TestImageRejectsFileThatIsNotAnImage(t *testing.T) {
	assertResult(t, []byte("plain text"), ErrNotImage)
}

func TestImageRejectsUnsupportedFormat(t *testing.T) {
	assertResult(t, []byte(gifContent), ErrUnsupportedFormat)
}

func assertResult(t *testing.T, content []byte, want error) {
	t.Helper()
	if got := Image(content); !errors.Is(got, want) {
		t.Errorf("Image() = %v, want %v", got, want)
	}
}
