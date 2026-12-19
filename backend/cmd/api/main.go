// Command api starts the image-analyzer backend.
package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"

	"image-analyzer/internal/analyzer"
	"image-analyzer/internal/config"
	"image-analyzer/internal/handler"
	"image-analyzer/internal/service"
)

const (
	readTimeout   = 30 * time.Second
	responseGrace = 5 * time.Second
)

func main() {
	if err := run(); err != nil {
		slog.Error("api stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	// A missing .env is expected in production. The parsing error is not
	// logged because it can include the content of the file.
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		slog.Warn("the .env file could not be read, check its format")
	}

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	vision, err := analyzer.NewVision(context.Background(), cfg.VisionAPIKey)
	if err != nil {
		return err
	}
	defer func() { _ = vision.Close() }()

	imageService := service.New(vision, cfg.AnalyzeTimeout)

	server := &http.Server{
		Handler:     handler.NewRouter(imageService, cfg.AllowedOrigin, cfg.MaxUploadBytes),
		ReadTimeout: readTimeout,
		// Leaves time to read the upload and wait for the analysis.
		WriteTimeout: readTimeout + cfg.AnalyzeTimeout + responseGrace,
	}

	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Port))
	if err != nil {
		return fmt.Errorf("opening port: %w", err)
	}
	slog.Info("api listening", "port", cfg.Port)
	return server.Serve(listener)
}
