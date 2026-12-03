package kontur

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const maxResponseBytes = 32 << 20

type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
	retries    int
}

type Error struct {
	StatusCode int
	Message    string
}

func (err *Error) Error() string {
	if err.StatusCode == 0 {
		return err.Message
	}
	return fmt.Sprintf("Kontur API returned HTTP %d: %s", err.StatusCode, err.Message)
}

func New(baseURL, apiKey string, timeout time.Duration, retries int) *Client {
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	if retries < 1 {
		retries = 1
	}
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		apiKey:  strings.TrimSpace(apiKey),
		httpClient: &http.Client{
			Timeout: timeout,
		},
		retries: retries,
	}
}

func (client *Client) Search(ctx context.Context, filters json.RawMessage) (json.RawMessage, error) {
	if !json.Valid(filters) {
		return nil, &Error{Message: "search filters are not valid JSON"}
	}
	return client.request(ctx, http.MethodPost, "/external/v1/search", filters)
}

func (client *Client) GetPurchase(ctx context.Context, purchaseID string) (json.RawMessage, error) {
	purchaseID = strings.TrimSpace(purchaseID)
	if purchaseID == "" {
		return nil, &Error{Message: "purchase id is required"}
	}
	path := "/external/v1/purchases/" + url.PathEscape(purchaseID)
	return client.request(ctx, http.MethodGet, path, nil)
}

func (client *Client) GetLimitGroups(ctx context.Context) (json.RawMessage, error) {
	return client.request(ctx, http.MethodGet, "/external/v1/limitGroups", nil)
}

func (client *Client) request(
	ctx context.Context,
	method string,
	path string,
	body []byte,
) (json.RawMessage, error) {
	if client.baseURL == "" || client.apiKey == "" {
		return nil, &Error{Message: "Kontur API is not configured"}
	}

	var lastError error
	for attempt := 1; attempt <= client.retries; attempt++ {
		var requestBody io.Reader
		if body != nil {
			requestBody = bytes.NewReader(body)
		}
		request, err := http.NewRequestWithContext(ctx, method, client.baseURL+path, requestBody)
		if err != nil {
			return nil, err
		}
		request.Header.Set("Accept", "application/json")
		request.Header.Set("X-Kontur-Apikey", client.apiKey)
		if body != nil {
			request.Header.Set("Content-Type", "application/json")
		}

		response, err := client.httpClient.Do(request)
		if err != nil {
			lastError = err
			if attempt < client.retries && waitForRetry(ctx, attempt) {
				continue
			}
			return nil, err
		}
		responseBody, readError := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes+1))
		_ = response.Body.Close()
		if readError != nil {
			return nil, readError
		}
		if len(responseBody) > maxResponseBytes {
			return nil, &Error{StatusCode: response.StatusCode, Message: "response is too large"}
		}

		if response.StatusCode == http.StatusTooManyRequests || response.StatusCode >= 500 {
			lastError = &Error{StatusCode: response.StatusCode, Message: responseMessage(responseBody)}
			if attempt < client.retries && waitForRetry(ctx, attempt) {
				continue
			}
			return nil, lastError
		}
		if response.StatusCode < 200 || response.StatusCode >= 300 {
			return nil, &Error{StatusCode: response.StatusCode, Message: responseMessage(responseBody)}
		}
		if !json.Valid(responseBody) {
			return nil, &Error{StatusCode: response.StatusCode, Message: "response is not valid JSON"}
		}
		return json.RawMessage(responseBody), nil
	}
	return nil, lastError
}

func responseMessage(body []byte) string {
	var value map[string]any
	if json.Unmarshal(body, &value) == nil {
		for _, key := range []string{"detail", "title", "message"} {
			if message, ok := value[key].(string); ok && message != "" {
				return message
			}
		}
	}
	message := strings.TrimSpace(string(body))
	if len(message) > 500 {
		message = message[:500]
	}
	return message
}

func waitForRetry(ctx context.Context, attempt int) bool {
	delay := time.Duration(attempt) * 500 * time.Millisecond
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
