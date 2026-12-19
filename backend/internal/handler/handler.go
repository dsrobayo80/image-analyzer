// Package handler exposes the HTTP API: it parses requests and writes JSON
// responses.
package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"image-analyzer/internal/analyzer"
)

const imageField = "image"

type analyzeResponse struct {
	Tags []analyzer.Tag `json:"tags"`
}

type errorResponse struct {
	Error string `json:"error"`
}

type analyzeHandler struct {
	analyzer analyzer.ImageAnalyzer
}

// NewRouter returns the API routes, readable only from allowedOrigin when
// called by a browser.
func NewRouter(imageAnalyzer analyzer.ImageAnalyzer, allowedOrigin string) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("POST /api/analyze", &analyzeHandler{analyzer: imageAnalyzer})
	return withCORS(allowedOrigin, mux)
}

func (h *analyzeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	image, err := readImage(r)
	if err != nil {
		slog.Warn("invalid upload", "error", err)
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "Debes enviar una imagen en el campo 'image'."})
		return
	}

	tags, err := h.analyzer.Analyze(r.Context(), image)
	if err != nil {
		slog.Error("analyzing image", "error", err)
		writeJSON(w, http.StatusBadGateway, errorResponse{Error: "No pudimos analizar la imagen. Inténtalo de nuevo."})
		return
	}

	writeJSON(w, http.StatusOK, analyzeResponse{Tags: tags})
}

func readImage(r *http.Request) ([]byte, error) {
	file, _, err := r.FormFile(imageField)
	if err != nil {
		return nil, fmt.Errorf("getting form file: %w", err)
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
