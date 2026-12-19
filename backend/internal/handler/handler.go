// Package handler exposes the HTTP API: it parses requests and writes JSON
// responses.
package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"image-analyzer/internal/analyzer"
	"image-analyzer/internal/service"
	"image-analyzer/internal/validation"
)

const (
	imageField = "image"

	// multipartOverhead leaves room for the form data that surrounds the image.
	multipartOverhead = 64 << 10
	bytesPerMB        = 1 << 20
)

var (
	errMissingImage = errors.New("request has no image")
	errTooLarge     = errors.New("upload is too large")
)

type analyzeResponse struct {
	Tags []analyzer.Tag `json:"tags"`
}

type errorResponse struct {
	Error string `json:"error"`
}

type analyzeHandler struct {
	service        *service.Service
	maxUploadBytes int64
}

// NewRouter returns the API routes, readable only from allowedOrigin when
// called by a browser. Uploads over maxUploadBytes are rejected.
func NewRouter(imageService *service.Service, allowedOrigin string, maxUploadBytes int64) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("POST /api/analyze", &analyzeHandler{service: imageService, maxUploadBytes: maxUploadBytes})
	return withCORS(allowedOrigin, mux)
}

func (h *analyzeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, h.maxUploadBytes+multipartOverhead)

	image, err := readImage(r)
	if err != nil {
		h.writeError(w, err)
		return
	}

	tags, err := h.service.Analyze(r.Context(), image)
	if err != nil {
		// The client left, so this is not an AI failure. The gRPC error does not
		// match context.Canceled, so ask the request instead.
		if r.Context().Err() != nil {
			slog.Info("client canceled the request")
			return
		}
		h.writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, analyzeResponse{Tags: tags})
}

// writeError is the only place that translates errors to HTTP responses. The
// client gets a clear message and the detail stays in the logs.
func (h *analyzeHandler) writeError(w http.ResponseWriter, err error) {
	var status int
	var message string
	switch {
	case errors.Is(err, errMissingImage):
		status, message = http.StatusBadRequest, "Debes enviar una imagen en el campo 'image'."
	case errors.Is(err, validation.ErrEmpty):
		status, message = http.StatusBadRequest, "El archivo está vacío."
	case errors.Is(err, validation.ErrNotImage):
		status, message = http.StatusBadRequest, "El archivo no es una imagen compatible. Usa JPEG, PNG o WEBP."
	case errors.Is(err, errTooLarge):
		status = http.StatusRequestEntityTooLarge
		message = fmt.Sprintf("La imagen supera el tamaño máximo de %d MB.", h.maxUploadBytes/bytesPerMB)
	case errors.Is(err, validation.ErrUnsupportedFormat):
		status, message = http.StatusUnsupportedMediaType, "Formato no soportado. Usa JPEG, PNG o WEBP."
	case errors.Is(err, context.DeadlineExceeded):
		status, message = http.StatusGatewayTimeout, "El análisis tardó demasiado. Inténtalo de nuevo."
	default:
		status, message = http.StatusBadGateway, "No pudimos analizar la imagen. Inténtalo de nuevo."
	}

	level := slog.LevelWarn
	if status >= http.StatusInternalServerError {
		level = slog.LevelError
	}
	slog.Log(context.Background(), level, "analyze request failed", "status", status, "error", err)
	writeJSON(w, status, errorResponse{Error: message})
}

func readImage(r *http.Request) ([]byte, error) {
	file, _, err := r.FormFile(imageField)
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return nil, errTooLarge
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errMissingImage, err)
	}
	defer func() { _ = file.Close() }()

	image, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("reading form file: %w", err)
	}
	return image, nil
}

// withCORS needs no preflight handling: browsers send multipart POST requests
// without custom headers directly.
func withCORS(allowedOrigin string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("writing response", "error", err)
	}
}
