package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"tender-core/internal/documents"
	"tender-core/internal/extractor"
	"tender-core/internal/httpapi"
	"tender-core/internal/kontur"
	"tender-core/internal/parserclient"
	"tender-core/internal/tenderflow"
)

func main() {
	address := os.Getenv("HTTP_ADDR")
	if address == "" {
		address = ":8081"
	}

	extractionService := extractor.New()
	konturClient := kontur.New(
		environment("KONTUR_BASE_URL", "https://api-zakupki.kontur.ru"),
		os.Getenv("KONTUR_API_KEY"),
		durationSeconds("KONTUR_TIMEOUT_SECONDS", 30),
		environmentInt("KONTUR_RETRY_COUNT", 3),
	)
	parserClient := parserclient.New(
		environment("PARSER_BASE_URL", "http://127.0.0.1:8080"),
		durationMilliseconds("PARSER_POLL_INTERVAL_MS", 1000),
		durationSeconds("PARSER_TIMEOUT_SECONDS", 1800),
	)
	downloader := documents.NewDownloader(
		durationSeconds("DOCUMENT_DOWNLOAD_TIMEOUT_SECONDS", 120),
		environmentInt("MAX_DOCUMENTS", 20),
		int64(environmentInt("MAX_DOCUMENT_BYTES", 104857600)),
	)
	flow := tenderflow.New(konturClient, downloader, parserClient, extractionService)

	server := &http.Server{
		Addr:              address,
		Handler:           httpapi.NewWithIntegrations(extractionService, konturClient, flow),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       2 * time.Minute,
		WriteTimeout:      35 * time.Minute,
		IdleTimeout:       60 * time.Second,
	}

	stop, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	go func() {
		<-stop.Done()
		context, release := context.WithTimeout(context.Background(), 10*time.Second)
		defer release()
		if err := server.Shutdown(context); err != nil {
			slog.Error("server shutdown failed", "error", err)
		}
	}()

	slog.Info("server started", "address", address)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func environment(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func environmentInt(name string, fallback int) int {
	value, err := strconv.Atoi(os.Getenv(name))
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}

func durationSeconds(name string, fallback int) time.Duration {
	return time.Duration(environmentInt(name, fallback)) * time.Second
}

func durationMilliseconds(name string, fallback int) time.Duration {
	return time.Duration(environmentInt(name, fallback)) * time.Millisecond
}
