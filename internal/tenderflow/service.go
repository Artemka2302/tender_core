package tenderflow

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"strings"

	"tender-core/internal/documents"
	"tender-core/internal/domain"
	"tender-core/internal/parserclient"
)

type PurchaseClient interface {
	Search(ctx context.Context, filters json.RawMessage) (json.RawMessage, error)
	GetPurchase(ctx context.Context, purchaseID string) (json.RawMessage, error)
}

type Parser interface {
	Parse(ctx context.Context, files []parserclient.File) (parserclient.Output, error)
}

type TextExtractor interface {
	Extract(ctx context.Context, tenderID, text string) domain.ExtractResult
	ExtractDocuments(ctx context.Context, tenderID string, documents []domain.SourceDocument) domain.ExtractResult
}

type DocumentDownloader interface {
	Download(ctx context.Context, attachments []documents.Attachment) ([]parserclient.File, []documents.DownloadResult)
}

type Service struct {
	purchases  PurchaseClient
	downloader DocumentDownloader
	parser     Parser
	extractor  TextExtractor
}

type PurchaseSummary struct {
	ID                string   `json:"id"`
	Title             string   `json:"title,omitempty"`
	Link              string   `json:"link,omitempty"`
	Budget            *float64 `json:"budget,omitempty"`
	Currency          string   `json:"currency,omitempty"`
	DocumentsFound    int      `json:"documents_found"`
	DocumentsSelected int      `json:"documents_selected"`
}

type ParserSummary struct {
	JobID     string                        `json:"job_id"`
	State     string                        `json:"state"`
	Summary   parserclient.ResultSummary    `json:"summary"`
	Documents []parserclient.DocumentResult `json:"documents"`
}

type AnalyzeResult struct {
	Tender           TenderView                 `json:"-"`
	State            string                     `json:"-"`
	Purchase         PurchaseSummary            `json:"-"`
	Downloads        []documents.DownloadResult `json:"-"`
	SkippedDocuments []documents.DownloadResult `json:"-"`
	Parser           *ParserSummary             `json:"-"`
	Extraction       *domain.ExtractResult      `json:"-"`
}

const MaxBatchSize = 10

type SearchItem struct {
	ID                 string   `json:"Id"`
	NotificationNumber string   `json:"NotificationNumber,omitempty"`
	OrderName          string   `json:"OrderName,omitempty"`
	MaxPrice           *float64 `json:"MaxPrice,omitempty"`
	Currency           string   `json:"Currency,omitempty"`
	Link               string   `json:"Link,omitempty"`
}

type searchResponse struct {
	PageNumber int          `json:"PageNumber"`
	TotalCount int          `json:"TotalCount"`
	Items      []SearchItem `json:"Items"`
}

type BatchError struct {
	PurchaseID string `json:"purchase_id,omitempty"`
	Error      string `json:"error"`
}

type BatchResult struct {
	State          string          `json:"-"`
	PageNumber     int             `json:"-"`
	TotalFound     int             `json:"-"`
	Limit          int             `json:"-"`
	SelectedCount  int             `json:"-"`
	ProcessedCount int             `json:"-"`
	FailedCount    int             `json:"-"`
	Results        []AnalyzeResult `json:"-"`
	Errors         []BatchError    `json:"-"`
}

func (result AnalyzeResult) MarshalJSON() ([]byte, error) {
	return json.Marshal(result.Tender)
}

func (result BatchResult) MarshalJSON() ([]byte, error) {
	tenders := make([]TenderView, 0, len(result.Results))
	for _, analyzed := range result.Results {
		tenders = append(tenders, analyzed.Tender)
	}
	response := struct {
		TotalFound int          `json:"total_found"`
		Tenders    []TenderView `json:"tenders"`
	}{
		TotalFound: result.TotalFound,
		Tenders:    tenders,
	}
	return json.Marshal(response)
}

func New(
	purchases PurchaseClient,
	downloader DocumentDownloader,
	parser Parser,
	extractor TextExtractor,
) *Service {
	return &Service{
		purchases:  purchases,
		downloader: downloader,
		parser:     parser,
		extractor:  extractor,
	}
}

func (service *Service) SearchAndAnalyze(
	ctx context.Context,
	filters json.RawMessage,
	limit int,
) (BatchResult, error) {
	limit = normalizeBatchLimit(limit)
	rawSearch, err := service.purchases.Search(ctx, filters)
	if err != nil {
		return BatchResult{}, fmt.Errorf("search purchases: %w", err)
	}
	var found searchResponse
	if err := json.Unmarshal(rawSearch, &found); err != nil {
		return BatchResult{}, fmt.Errorf("decode search response: %w", err)
	}

	selected := make([]SearchItem, 0, limit)
	seen := make(map[string]struct{}, limit)
	for _, item := range found.Items {
		item.ID = strings.TrimSpace(item.ID)
		if item.ID == "" {
			continue
		}
		if _, exists := seen[item.ID]; exists {
			continue
		}
		seen[item.ID] = struct{}{}
		selected = append(selected, item)
		if len(selected) == limit {
			break
		}
	}

	result := BatchResult{
		State:         "completed",
		PageNumber:    found.PageNumber,
		TotalFound:    found.TotalCount,
		Limit:         limit,
		SelectedCount: len(selected),
		Results:       make([]AnalyzeResult, 0, len(selected)),
	}
	for _, item := range selected {
		analyzed, analyzeError := service.Analyze(ctx, item.ID)
		if analyzeError != nil {
			result.Errors = append(result.Errors, BatchError{PurchaseID: item.ID, Error: analyzeError.Error()})
			result.Results = append(result.Results, AnalyzeResult{
				Tender: tenderFromSearchItem(item),
				State:  "processing_failed",
			})
			result.State = "partial"
			continue
		}
		result.Results = append(result.Results, analyzed)
		if analyzed.State != "completed" {
			result.State = "partial"
		}
	}
	result.ProcessedCount = len(result.Results)
	result.FailedCount = len(result.Errors)
	if result.FailedCount > 0 {
		result.State = "partial"
	}
	return result, nil
}

func (service *Service) Analyze(ctx context.Context, purchaseID string) (AnalyzeResult, error) {
	rawCard, err := service.purchases.GetPurchase(ctx, purchaseID)
	if err != nil {
		return AnalyzeResult{}, fmt.Errorf("load purchase: %w", err)
	}
	var card map[string]any
	if err := json.Unmarshal(rawCard, &card); err != nil {
		return AnalyzeResult{}, fmt.Errorf("decode purchase: %w", err)
	}
	attachments := documents.FindAttachments(card)
	apiPositions := extractAPIPositions(card)
	apiDeliveryAddress := extractAPIDeliveryAddress(card)
	result := AnalyzeResult{
		State:     "documents_not_found",
		Purchase:  summarizePurchase(purchaseID, card, len(attachments)),
		Downloads: []documents.DownloadResult{},
	}
	result.Tender = buildTenderView(card, result.Purchase)
	baseExtraction := domain.ExtractResult{
		TenderID:        strings.TrimSpace(purchaseID),
		Positions:       apiPositions,
		DeliveryAddress: apiDeliveryAddress,
	}
	applyAPIBudget(&baseExtraction, result.Purchase)

	needs := documents.SelectionNeeds{
		Positions: true,
		Prices:    true,
		Delivery:  true,
		Payment:   true,
	}
	selection := documents.SelectAttachments(attachments, needs)
	result.Purchase.DocumentsSelected = len(selection.Selected)
	result.SkippedDocuments = selection.Skipped
	if len(selection.Selected) == 0 {
		result.Extraction = &baseExtraction
		applyExtractionToTender(&result.Tender, baseExtraction, nil)
		if len(apiPositions) > 0 {
			result.State = "completed"
		}
		return result, nil
	}

	files, downloads := service.downloader.Download(ctx, selection.Selected)
	result.Downloads = downloads
	if len(files) == 0 {
		result.Extraction = &baseExtraction
		applyExtractionToTender(&result.Tender, baseExtraction, nil)
		result.State = "documents_download_failed"
		return result, nil
	}

	parsed, err := service.parser.Parse(ctx, files)
	if err != nil {
		result.Extraction = &baseExtraction
		applyExtractionToTender(&result.Tender, baseExtraction, nil)
		result.State = "documents_parse_failed"
		return result, nil
	}
	result.Parser = &ParserSummary{
		JobID:     parsed.JobID,
		State:     parsed.State,
		Summary:   parsed.Summary,
		Documents: parsed.Documents,
	}
	sourceDocuments := make([]domain.SourceDocument, 0, len(parsed.ParsedDocuments))
	for _, document := range parsed.ParsedDocuments {
		sourceDocuments = append(sourceDocuments, domain.SourceDocument{
			Filename: document.Filename,
			Category: document.Category,
			Text:     document.Markdown,
		})
	}
	documentExtraction := service.extractor.ExtractDocuments(ctx, purchaseID, sourceDocuments)
	documentPositions := append([]domain.Position{}, documentExtraction.Positions...)
	extraction := documentExtraction
	extraction.Positions = mergePositions(apiPositions, extraction.Positions)
	if len(extraction.Positions) > 0 {
		extraction.Warnings = removeWarning(extraction.Warnings, "positions_not_found")
	}
	extraction.DeliveryAddress = preferFact(apiDeliveryAddress, extraction.DeliveryAddress)
	applyAPIBudget(&extraction, result.Purchase)
	result.Extraction = &extraction
	applyExtractionToTender(&result.Tender, extraction, documentPositions)
	result.State = "completed"
	if parsed.State == "partial" || parsed.State == "failed" || parsed.Summary.Failed > 0 {
		result.State = "partial"
	}
	if len(extraction.Positions) == 0 {
		result.State = "text_extracted_without_positions"
	}
	return result, nil
}

func tenderFromSearchItem(item SearchItem) TenderView {
	view := TenderView{
		ID:   strings.TrimSpace(item.ID),
		Name: cleanDisplayText(item.OrderName),
		URL:  strings.TrimSpace(item.Link),
		Lots: []LotView{},
	}
	if item.MaxPrice != nil {
		currency := strings.TrimSpace(item.Currency)
		if currency == "" {
			currency = "RUB"
		}
		view.Budget = &MoneyView{Amount: *item.MaxPrice, Currency: currency}
	}
	return view
}

func removeWarning(warnings []string, target string) []string {
	result := warnings[:0]
	for _, warning := range warnings {
		if warning != target {
			result = append(result, warning)
		}
	}
	return result
}

func applyAPIBudget(extraction *domain.ExtractResult, purchase PurchaseSummary) {
	if purchase.Budget == nil {
		return
	}
	currency := purchase.Currency
	if currency == "" {
		currency = "RUB"
	}
	extraction.CustomerBudget = &domain.MoneyFact{
		Amount:   *purchase.Budget,
		Currency: currency,
		Source:   "Kontur API: InitialSum",
	}
}

func summarizePurchase(purchaseID string, card map[string]any, documentCount int) PurchaseSummary {
	summary := PurchaseSummary{
		ID:             firstString(card, "Id", "ID", "id"),
		Title:          firstString(card, "Title", "OrderName", "Name"),
		Link:           firstString(card, "Link", "link"),
		DocumentsFound: documentCount,
	}
	if summary.ID == "" {
		summary.ID = strings.TrimSpace(purchaseID)
	}
	if initialSum, ok := card["InitialSum"].(map[string]any); ok {
		summary.Budget = firstFloat(initialSum, "Price", "Amount", "RubPrice")
		summary.Currency = firstString(initialSum, "Currency", "CurrencyCode")
	}
	return summary
}

func normalizeBatchLimit(limit int) int {
	if limit <= 0 {
		return 1
	}
	if limit > MaxBatchSize {
		return MaxBatchSize
	}
	return limit
}

func firstString(value map[string]any, keys ...string) string {
	for _, key := range keys {
		if text, ok := value[key].(string); ok && strings.TrimSpace(text) != "" {
			return cleanDisplayText(text)
		}
	}
	return ""
}

func cleanDisplayText(value string) string {
	return strings.TrimSpace(html.UnescapeString(strings.TrimSpace(value)))
}

func firstFloat(value map[string]any, keys ...string) *float64 {
	for _, key := range keys {
		switch number := value[key].(type) {
		case float64:
			return &number
		case json.Number:
			if parsed, err := number.Float64(); err == nil {
				return &parsed
			}
		}
	}
	return nil
}
