package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"image-analyzer/internal/analyzer"
	"image-analyzer/internal/validation"
)

const jpegContent = "\xFF\xD8\xFF\xE0"

func TestAnalyzeReturnsTagsForValidImage(t *testing.T) {
	mock := &mockAnalyzer{tags: []analyzer.Tag{{Label: "Dog", Confidence: 0.98}}}

	tags, err := New(mock, time.Second).Analyze(context.Background(), []byte(jpegContent))
	if err != nil {
		t.Fatalf("Analyze() error: %v", err)
	}

	if len(tags) != 1 || tags[0].Label != "Dog" {
		t.Errorf("tags = %+v, want the ones from the analyzer", tags)
	}
}

func TestAnalyzeDoesNotCallAnalyzerForInvalidFile(t *testing.T) {
	mock := &mockAnalyzer{}

	_, err := New(mock, time.Second).Analyze(context.Background(), []byte("plain text"))

	if !errors.Is(err, validation.ErrNotImage) {
		t.Errorf("error = %v, want ErrNotImage", err)
	}
	if mock.called {
		t.Error("the analyzer was called with an invalid file")
	}
}

func TestAnalyzeReturnsAnalyzerError(t *testing.T) {
	analyzerErr := errors.New("vision failed")

	_, err := New(&mockAnalyzer{err: analyzerErr}, time.Second).Analyze(context.Background(), []byte(jpegContent))

	if !errors.Is(err, analyzerErr) {
		t.Errorf("error = %v, want %v", err, analyzerErr)
	}
}

func TestAnalyzeStopsWaitingAfterTimeout(t *testing.T) {
	_, err := New(slowAnalyzer{}, time.Millisecond).Analyze(context.Background(), []byte(jpegContent))

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("error = %v, want DeadlineExceeded", err)
	}
}

type mockAnalyzer struct {
	tags   []analyzer.Tag
	err    error
	called bool
}

func (m *mockAnalyzer) Analyze(context.Context, []byte) ([]analyzer.Tag, error) {
	m.called = true
	return m.tags, m.err
}

// slowAnalyzer never answers, so it only returns when the context ends.
type slowAnalyzer struct{}

func (slowAnalyzer) Analyze(ctx context.Context, _ []byte) ([]analyzer.Tag, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}
