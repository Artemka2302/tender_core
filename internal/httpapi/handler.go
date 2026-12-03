package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"tender-core/internal/domain"
	"tender-core/internal/extractor"
	"tender-core/internal/tenderflow"
)

const maxRequestBytes = 10 << 20

type Handler struct {
	extractor *extractor.Service
	tenders   TenderGateway
	flow      TenderAnalyzer
}

type TenderGateway interface {
	Search(ctx context.Context, filters json.RawMessage) (json.RawMessage, error)
	GetPurchase(ctx context.Context, purchaseID string) (json.RawMessage, error)
}

type TenderAnalyzer interface {
	Analyze(ctx context.Context, purchaseID string) (tenderflow.AnalyzeResult, error)
	SearchAndAnalyze(ctx context.Context, filters json.RawMessage, limit int) (tenderflow.BatchResult, error)
}

type batchRequest struct {
	Limit   int             `json:"limit"`
	Filters json.RawMessage `json:"filters"`
}

func New(service *extractor.Service) http.Handler {
	return NewWithIntegrations(service, nil, nil)
}

func NewWithIntegrations(
	service *extractor.Service,
	tenders TenderGateway,
	flow TenderAnalyzer,
) http.Handler {
	handler := &Handler{extractor: service, tenders: tenders, flow: flow}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/live", health)
	mux.HandleFunc("GET /health/ready", health)
	mux.HandleFunc("POST /v1/extractions", handler.extract)
	mux.HandleFunc("POST /v1/tenders/search", handler.searchTenders)
	mux.HandleFunc("POST /v1/tenders/search-and-extract", handler.searchAndExtractTenders)
	mux.HandleFunc("GET /v1/tenders/{purchase_id}", handler.getTender)
	mux.HandleFunc("POST /v1/tenders/{purchase_id}/extract", handler.extractTender)
	return mux
}

func health(response http.ResponseWriter, _ *http.Request) {
	writeJSON(response, http.StatusOK, map[string]string{"status": "ok"})
}

func (handler *Handler) extract(response http.ResponseWriter, request *http.Request) {
	request.Body = http.MaxBytesReader(response, request.Body, maxRequestBytes)
	decoder := json.NewDecoder(request.Body)
	decoder.DisallowUnknownFields()

	var input domain.ExtractRequest
	if err := decoder.Decode(&input); err != nil {
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			writeError(response, http.StatusRequestEntityTooLarge, "request_too_large")
			return
		}
		writeError(response, http.StatusBadRequest, "invalid_json")
		return
	}
	if strings.TrimSpace(input.Text) == "" {
		writeError(response, http.StatusBadRequest, "text_is_required")
		return
	}

	result := handler.extractor.Extract(request.Context(), input.TenderID, input.Text)
	writeJSON(response, http.StatusOK, result)
}

func (handler *Handler) searchTenders(response http.ResponseWriter, request *http.Request) {
	if handler.tenders == nil {
		writeError(response, http.StatusServiceUnavailable, "kontur_not_configured")
		return
	}
	request.Body = http.MaxBytesReader(response, request.Body, maxRequestBytes)
	var filters json.RawMessage
	if err := json.NewDecoder(request.Body).Decode(&filters); err != nil || !json.Valid(filters) || !strings.HasPrefix(strings.TrimSpace(string(filters)), "{") {
		writeError(response, http.StatusBadRequest, "invalid_search_filters")
		return
	}
	result, err := handler.tenders.Search(request.Context(), filters)
	if err != nil {
		writeIntegrationError(response, err)
		return
	}
	writeRawJSON(response, http.StatusOK, result)
}

func (handler *Handler) searchAndExtractTenders(response http.ResponseWriter, request *http.Request) {
	if handler.flow == nil {
		writeError(response, http.StatusServiceUnavailable, "tender_flow_not_configured")
		return
	}
	request.Body = http.MaxBytesReader(response, request.Body, maxRequestBytes)
	decoder := json.NewDecoder(request.Body)
	decoder.DisallowUnknownFields()
	var input batchRequest
	if err := decoder.Decode(&input); err != nil {
		writeError(response, http.StatusBadRequest, "invalid_json")
		return
	}
	if !json.Valid(input.Filters) || !strings.HasPrefix(strings.TrimSpace(string(input.Filters)), "{") {
		writeError(response, http.StatusBadRequest, "invalid_search_filters")
		return
	}
	result, err := handler.flow.SearchAndAnalyze(request.Context(), input.Filters, input.Limit)
	if err != nil {
		writeIntegrationError(response, err)
		return
	}
	writeJSON(response, http.StatusOK, result)
}

func (handler *Handler) getTender(response http.ResponseWriter, request *http.Request) {
	if handler.tenders == nil {
		writeError(response, http.StatusServiceUnavailable, "kontur_not_configured")
		return
	}
	result, err := handler.tenders.GetPurchase(request.Context(), request.PathValue("purchase_id"))
	if err != nil {
		writeIntegrationError(response, err)
		return
	}
	writeRawJSON(response, http.StatusOK, result)
}

func (handler *Handler) extractTender(response http.ResponseWriter, request *http.Request) {
	if handler.flow == nil {
		writeError(response, http.StatusServiceUnavailable, "tender_flow_not_configured")
		return
	}
	result, err := handler.flow.Analyze(request.Context(), request.PathValue("purchase_id"))
	if err != nil {
		writeIntegrationError(response, err)
		return
	}
	writeJSON(response, http.StatusOK, result)
}

func writeError(response http.ResponseWriter, status int, code string) {
	writeJSON(response, status, map[string]string{"error": code})
}

func writeIntegrationError(response http.ResponseWriter, err error) {
	writeJSON(response, http.StatusBadGateway, map[string]string{
		"error":  "integration_error",
		"detail": err.Error(),
	})
}

func writeJSON(response http.ResponseWriter, status int, value any) {
	response.Header().Set("Content-Type", "application/json; charset=utf-8")
	response.WriteHeader(status)
	_ = json.NewEncoder(response).Encode(value)
}

func writeRawJSON(response http.ResponseWriter, status int, value json.RawMessage) {
	response.Header().Set("Content-Type", "application/json; charset=utf-8")
	response.WriteHeader(status)
	_, _ = response.Write(value)
}
