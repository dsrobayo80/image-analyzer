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
	"time"

	"image-analyzer/internal/analyzer"
	"image-analyzer/internal/service"
)

const (
	testOrigin   = "http://localhost:5173"
	testMaxBytes = 2 * bytesPerMB
	jpegContent  = "\xFF\xD8\xFF\xE0"
)

func TestAnalyzeReturnsTagsFromAnalyzer(t *testing.T) {
	mock := &mockAnalyzer{tags: []analyzer.Tag{{Label: "Dog", Confidence: 0.98}}}

	rec := send(mock, newUpload(t, "image", jpegContent))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	want := `{"tags":[{"label":"Dog","confidence":0.98}]}`
	if got := strings.TrimSpace(rec.Body.String()); got != want {
		t.Errorf("body = %s, want %s", got, want)
	}
	if got := string(mock.received); got != jpegContent {
		t.Errorf("analyzer received %q, want the uploaded content", got)
	}
}

func TestAnalyzeRejectsRequestWithoutImage(t *testing.T) {
	rec := send(&mockAnalyzer{}, newUpload(t, "other", jpegContent))

	assertError(t, rec, http.StatusBadRequest, "Debes enviar una imagen")
}

func TestAnalyzeRejectsEmptyFile(t *testing.T) {
	rec := send(&mockAnalyzer{}, newUpload(t, "image", ""))

	assertError(t, rec, http.StatusBadRequest, "El archivo está vacío.")
}

func TestAnalyzeRejectsFileThatIsNotAnImage(t *testing.T) {
	rec := send(&mockAnalyzer{}, newUpload(t, "image", "plain text"))

	assertError(t, rec, http.StatusBadRequest, "El archivo no es una imagen compatible.")
}

func TestAnalyzeRejectsUnsupportedFormat(t *testing.T) {
	rec := send(&mockAnalyzer{}, newUpload(t, "image", "GIF89a"))

	assertError(t, rec, http.StatusUnsupportedMediaType, "Formato no soportado.")
}

func TestAnalyzeStopsReadingUploadOverTheLimit(t *testing.T) {
	mock := &mockAnalyzer{}

	rec := send(mock, newUpload(t, "image", strings.Repeat("x", testMaxBytes+multipartOverhead)))

	assertError(t, rec, http.StatusRequestEntityTooLarge, "La imagen supera el tamaño máximo de 2 MB.")
	if mock.received != nil {
		t.Error("the analyzer received an upload over the limit")
	}
}

func TestAnalyzeHidesInternalErrorWhenAnalyzerFails(t *testing.T) {
	mock := &mockAnalyzer{err: errors.New("internal detail")}

	rec := send(mock, newUpload(t, "image", jpegContent))

	if rec.Code != http.StatusBadGateway {
		t.Errorf("status = %d, want 502", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "internal detail") {
		t.Error("response exposes the internal error")
	}
}

func TestAnalyzeReportsTimeout(t *testing.T) {
	rec := send(&mockAnalyzer{err: context.DeadlineExceeded}, newUpload(t, "image", jpegContent))

	assertError(t, rec, http.StatusGatewayTimeout, "El análisis tardó demasiado.")
}

func TestAnalyzeDoesNotReportCanceledRequestAsFailure(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := newUpload(t, "image", jpegContent).WithContext(ctx)

	rec := send(&mockAnalyzer{err: errors.New("rpc canceled")}, req)

	if rec.Body.Len() != 0 {
		t.Errorf("body = %s, want no error response", rec.Body)
	}
}

func TestRouterAllowsOnlyConfiguredOrigin(t *testing.T) {
	req := newUpload(t, "image", jpegContent)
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

func assertError(t *testing.T, rec *httptest.ResponseRecorder, status int, message string) {
	t.Helper()
	if rec.Code != status {
		t.Errorf("status = %d, want %d", rec.Code, status)
	}
	if want := `{"error":"` + message; !strings.HasPrefix(rec.Body.String(), want) {
		t.Errorf("body = %s, want it to start with %s", rec.Body, want)
	}
}

func send(imageAnalyzer analyzer.ImageAnalyzer, req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	NewRouter(service.New(imageAnalyzer, time.Second), testOrigin, testMaxBytes).ServeHTTP(rec, req)
	return rec
}
