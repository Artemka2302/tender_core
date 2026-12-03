package documents

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDownloaderSendsSourceReferer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		expected := "http://" + request.Host + "/RussianPost/"
		if request.Referer() != expected {
			t.Fatalf("expected referer %q, got %q", expected, request.Referer())
		}
		_, _ = response.Write([]byte("document"))
	}))
	defer server.Close()

	downloader := NewDownloader(time.Second, 1, 1024)
	files, results := downloader.Download(context.Background(), []Attachment{{
		FileName: "spec.docx",
		URL:      server.URL + "/RussianPost/File/DownloadFile?fid=1",
	}})
	if len(files) != 1 || string(files[0].Data) != "document" {
		t.Fatalf("unexpected files: %#v", files)
	}
	if len(results) != 1 || results[0].State != "downloaded" || strings.TrimSpace(results[0].Error) != "" {
		t.Fatalf("unexpected result: %#v", results)
	}
}

func TestDownloaderUsesScopedTLSFallbackForAllowlistedHost(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		_, _ = response.Write([]byte("document"))
	}))
	defer server.Close()

	insecureTLSFallbackHosts["127.0.0.1"] = struct{}{}
	defer delete(insecureTLSFallbackHosts, "127.0.0.1")

	downloader := NewDownloader(time.Second, 1, 1024)
	files, results := downloader.Download(context.Background(), []Attachment{{
		FileName: "spec.docx",
		URL:      server.URL + "/document",
	}})

	if len(files) != 1 || len(results) != 1 || results[0].State != "downloaded" {
		t.Fatalf("allowlisted TLS fallback did not download the document: files=%#v results=%#v", files, results)
	}
}
