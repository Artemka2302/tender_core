package parserclient

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestParse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/v1/documents":
			if err := request.ParseMultipartForm(1 << 20); err != nil {
				t.Fatalf("multipart parse failed: %v", err)
			}
			files := request.MultipartForm.File["files"]
			if len(files) != 1 || files[0].Filename != "spec.txt" {
				t.Fatalf("unexpected files: %#v", files)
			}
			response.WriteHeader(http.StatusAccepted)
			_, _ = response.Write([]byte(`{"job_id":"job-1","state":"queued"}`))
		case "/v1/documents/job-1":
			_, _ = response.Write([]byte(`{"job_id":"job-1","state":"completed","progress_current":1,"progress_total":1}`))
		case "/v1/documents/job-1/result":
			_, _ = response.Write([]byte(`{"job_id":"job-1","summary":{"total":1,"completed":1,"unsupported":0,"failed":0,"archives":0},"documents":[{"filename":"spec.txt","state":"completed","category":"technical_specification","markdown_path":"documents/one/content.md"}]}`))
		case "/v1/documents/job-1/result.md":
			_, _ = response.Write([]byte("Фанера ФК — 10 листов"))
		case "/v1/documents/job-1/artifacts/documents/one/content.md":
			_, _ = response.Write([]byte("| Наименование | Единица измерения | Количество |\n|---|---|---|\n| Фанера ФК | лист | 10 |"))
		default:
			http.NotFound(response, request)
		}
	}))
	defer server.Close()

	client := New(server.URL, time.Millisecond, time.Second)
	result, err := client.Parse(context.Background(), []File{{Name: "spec.txt", Data: []byte("source")}})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if result.JobID != "job-1" || !strings.Contains(result.Markdown, "Фанера") || result.Summary.Completed != 1 || len(result.ParsedDocuments) != 1 {
		t.Fatalf("unexpected result: %#v", result)
	}
}

func TestParserError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		http.Error(response, "failed", http.StatusServiceUnavailable)
	}))
	defer server.Close()

	client := New(server.URL, time.Millisecond, time.Second)
	_, err := client.Parse(context.Background(), []File{{Name: "spec.txt", Data: []byte("source")}})
	if err == nil || !strings.Contains(err.Error(), fmt.Sprint(http.StatusServiceUnavailable)) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestFailedJobWithoutResultReturnsTerminalOutput(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/v1/documents":
			response.WriteHeader(http.StatusAccepted)
			_, _ = response.Write([]byte(`{"job_id":"job-failed","state":"queued"}`))
		case "/v1/documents/job-failed":
			_, _ = response.Write([]byte(`{"job_id":"job-failed","state":"failed","error":"archive error"}`))
		case "/v1/documents/job-failed/result":
			http.Error(response, `{"detail":"Result not found"}`, http.StatusNotFound)
		default:
			http.NotFound(response, request)
		}
	}))
	defer server.Close()

	client := New(server.URL, time.Millisecond, time.Second)
	result, err := client.Parse(context.Background(), []File{{Name: "broken.7z", Data: []byte("source")}})
	if err != nil {
		t.Fatalf("failed terminal job must be returned without losing the tender: %v", err)
	}
	if result.JobID != "job-failed" || result.State != "failed" {
		t.Fatalf("unexpected terminal output: %#v", result)
	}
}
