// Package service holds the steps needed to analyze an uploaded image.
package service

import (
	"context"
	"time"

	"image-analyzer/internal/analyzer"
	"image-analyzer/internal/validation"
)

// Service validates images before sending them to the AI analyzer.
type Service struct {
	analyzer analyzer.ImageAnalyzer
	timeout  time.Duration
}

// New returns a Service that waits for the analyzer up to timeout.
func New(imageAnalyzer analyzer.ImageAnalyzer, timeout time.Duration) *Service {
	return &Service{analyzer: imageAnalyzer, timeout: timeout}
}

// Analyze returns the tags of a valid image. Invalid files never reach the AI,
// which is billed per request.
func (s *Service) Analyze(ctx context.Context, image []byte) ([]analyzer.Tag, error) {
	if err := validation.Image(image); err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	return s.analyzer.Analyze(ctx, image)
}
