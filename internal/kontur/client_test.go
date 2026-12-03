package kontur

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestSearchAndPurchase(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.Header.Get("X-Kontur-Apikey") != "secret" {
			t.Fatalf("API key header is missing")
		}
		switch request.URL.Path {
		case "/external/v1/search":
			if request.Method != http.MethodPost {
				t.Fatalf("unexpected method %s", request.Method)
			}
			_, _ = response.Write([]byte(`{"PageNumber":1,"TotalCount":1,"Items":[{"Id":"IS1"}]}`))
		case "/external/v1/purchases/IS1":
			_, _ = response.Write([]byte(`{"Id":"IS1","Title":"Фанера"}`))
		default:
			http.NotFound(response, request)
		}
	}))
	defer server.Close()

	client := New(server.URL, "secret", time.Second, 1)
	search, err := client.Search(context.Background(), json.RawMessage(`{"Text":["фанера"]}`))
	if err != nil || !json.Valid(search) {
		t.Fatalf("search failed: %v", err)
	}
	purchase, err := client.GetPurchase(context.Background(), "IS1")
	if err != nil || !json.Valid(purchase) {
		t.Fatalf("purchase failed: %v", err)
	}
}

func TestRequiresConfiguration(t *testing.T) {
	client := New("", "", time.Second, 1)
	_, err := client.GetPurchase(context.Background(), "IS1")
	if err == nil {
		t.Fatal("expected configuration error")
	}
}
