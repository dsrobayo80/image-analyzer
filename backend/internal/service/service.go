// Package service holds the steps needed to analyze an uploaded image.
package service

import (
	"context"

	"image-analyzer/internal/analyzer"
	"image-analyzer/internal/validation"
)

// Service validates images before sending them to the AI analyzer.
type Service struct {
	analyzer analyzer.ImageAnalyzer
}

// New returns a Service that uses the given analyzer.
func New(imageAnalyzer analyzer.ImageAnalyzer) *Service {
	return &Service{analyzer: imageAnalyzer}
}

// Analyze returns the tags of a valid image. Invalid files never reach the AI,
// which is billed per request.
func (s *Service) Analyze(ctx context.Context, image []byte) ([]analyzer.Tag, error) {
	if err := validation.Image(image); err != nil {
		return nil, err
	}
	return s.analyzer.Analyze(ctx, image)
}
