// Package validation checks uploaded files before they reach the AI service.
package validation

import (
	"errors"
	"net/http"
	"strings"
)

// Reasons to reject an uploaded file.
var (
	ErrEmpty             = errors.New("file is empty")
	ErrNotImage          = errors.New("file is not an image")
	ErrUnsupportedFormat = errors.New("image format is not supported")
)

// Image checks that a file is a supported image. The type comes from its
// content because the extension and the Content-Type header can be forged.
func Image(content []byte) error {
	if len(content) == 0 {
		return ErrEmpty
	}

	contentType := http.DetectContentType(content)
	switch contentType {
	case "image/jpeg", "image/png", "image/webp":
		return nil
	}
	if strings.HasPrefix(contentType, "image/") {
		return ErrUnsupportedFormat
	}
	return ErrNotImage
}
