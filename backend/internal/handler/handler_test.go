package handler

import (
	"bytes"
	"context"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"image-analyzer/internal/analyzer"
)

const testOrigin = "http://localhost:5173"

func TestAnalyzeReturnsTagsFromAnalyzer(t *testing.T) {
	mock := &mockAnalyzer{tags: []analyzer.Tag{{Label: "Dog", Confidence: 0.98}}}

	rec := send(mock, newUpload(t, "image", "image content"))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	want := `{"tags":[{"label":"Dog","confidence":0.98}]}`
	if got := strings.TrimSpace(rec.Body.String()); got != want {
		t.Errorf("body = %s, want %s", got, want)
	}
	if got := string(mock.received); got != "image content" {
		t.Errorf("analyzer received %q, want the uploaded content", got)
	}
}

func TestAnalyzeRejectsRequestWithoutImage(t *testing.T) {
	rec := send(&mockAnalyzer{}, newUpload(t, "other", "image content"))

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"error":"Debes enviar una imagen`) {
		t.Errorf("body = %s, want a clear error message", rec.Body)
	}
}

func TestAnalyzeHidesInternalErrorWhenAnalyzerFails(t *testing.T) {
	mock := &mockAnalyzer{err: errors.New("internal detail")}

	rec := send(mock, newUpload(t, "image", "image content"))

	if rec.Code != http.StatusBadGateway {
		t.Errorf("status = %d, want 502", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "internal detail") {
		t.Error("response exposes the internal error")
	}
}

func TestRouterAllowsOnlyConfiguredOrigin(t *testing.T) {
	req := newUpload(t, "image", "image content")
	req.Header.Set("Origin", "http://other-site.com")

	rec := send(&mockAnalyzer{}, req)

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != testOrigin {
		t.Errorf("Access-Control-Allow-Origin = %q, want %q", got, testOrigin)
	}
}

type mockAnalyzer struct {
	tags     []analyzer.Tag
	err      error
	received []byte
}

func (m *mockAnalyzer) Analyze(_ context.Context, image []byte) ([]analyzer.Tag, error) {
	m.received = image
	return m.tags, m.err
}

func newUpload(t *testing.T, field, content string) *http.Request {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreateFormFile(field, "car.jpg")
	if err != nil {
		t.Fatalf("creating form file: %v", err)
	}
	if _, err := part.Write([]byte(content)); err != nil {
		t.Fatalf("writing form file: %v", err)
	}
	if err := form.Close(); err != nil {
		t.Fatalf("closing form: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/analyze", &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	return req
}

func send(imageAnalyzer analyzer.ImageAnalyzer, req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	NewRouter(imageAnalyzer, testOrigin).ServeHTTP(rec, req)
	return rec
}
