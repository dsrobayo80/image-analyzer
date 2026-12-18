// Package analyzer describes the content of images using an AI service.
package analyzer

import "context"

// Tag is a label that describes the image, with a confidence from 0 to 1.
type Tag struct {
	Label      string  `json:"label"`
	Confidence float64 `json:"confidence"`
}

// ImageAnalyzer returns the tags that describe an image. It keeps the rest of
// the application independent from the AI provider.
type ImageAnalyzer interface {
	Analyze(ctx context.Context, image []byte) ([]Tag, error)
}
