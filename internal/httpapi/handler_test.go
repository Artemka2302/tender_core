package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"tender-core/internal/extractor"
)

func TestExtractionEndpoint(t *testing.T) {
	request := httptest.NewRequest(
		http.MethodPost,
		"/v1/extractions",
		strings.NewReader(`{"tender_id":"1","text":"Фанера ФК — 10 листов"}`),
	)
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	New(extractor.New()).ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", response.Code, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"category":"plywood"`) {
		t.Fatalf("unexpected response: %s", response.Body.String())
	}
}

func TestRejectsEmptyText(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/v1/extractions", strings.NewReader(`{"text":""}`))
	response := httptest.NewRecorder()

	New(extractor.New()).ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", response.Code)
	}
}
