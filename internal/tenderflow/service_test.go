package tenderflow

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"tender-core/internal/documents"
	"tender-core/internal/domain"
	"tender-core/internal/extractor"
	"tender-core/internal/parserclient"
)

type fakePurchases struct{}

func (fakePurchases) Search(_ context.Context, _ json.RawMessage) (json.RawMessage, error) {
	return json.RawMessage(`{
      "PageNumber":1,
      "TotalCount":2,
      "Items":[
        {"Id":"IS1","OrderName":"Поставка фанеры"},
        {"Id":"IS2","OrderName":"Поставка материалов"}
      ]
    }`), nil
}

func (fakePurchases) GetPurchase(_ context.Context, _ string) (json.RawMessage, error) {
	return json.RawMessage(`{
      "Id":"IS1",
      "Title":"Поставка фанеры",
      "InitialSum":{"Price":100000,"Currency":"RUB"},
      "Docs":[{"FileName":"spec.txt","Url":"https://example.com/spec.txt"}]
    }`), nil
}

type fakeDownloader struct{}

func (fakeDownloader) Download(_ context.Context, attachments []documents.Attachment) ([]parserclient.File, []documents.DownloadResult) {
	return []parserclient.File{{Name: attachments[0].FileName, Data: []byte("source")}}, []documents.DownloadResult{{FileName: attachments[0].FileName, URL: attachments[0].URL, State: "downloaded", Size: 6}}
}

type fakeParser struct{}

func (fakeParser) Parse(_ context.Context, _ []parserclient.File) (parserclient.Output, error) {
	return parserclient.Output{
		JobID:   "job-1",
		State:   "completed",
		Summary: parserclient.ResultSummary{Total: 1, Completed: 1},
		ParsedDocuments: []parserclient.ParsedDocument{{
			Filename: "Техническое задание.docx",
			Category: "technical_specification",
			Markdown: "| Наименование материала | Единица измерения | Количество |\n|---|---|---|\n| Фанера ФК | лист | 10 |",
		}},
	}, nil
}

type failingParser struct{}

func (failingParser) Parse(_ context.Context, _ []parserclient.File) (parserclient.Output, error) {
	return parserclient.Output{}, errors.New("parser unavailable")
}

type failingPurchases struct{}

func (failingPurchases) Search(_ context.Context, _ json.RawMessage) (json.RawMessage, error) {
	return json.RawMessage(`{
      "PageNumber":1,
      "TotalCount":1,
      "Items":[{"Id":"IS-FAILED","OrderName":"Поставка фанеры","MaxPrice":250000,"Currency":"RUB","Link":"https://example.com/IS-FAILED"}]
    }`), nil
}

func (failingPurchases) GetPurchase(_ context.Context, _ string) (json.RawMessage, error) {
	return nil, errors.New("purchase card unavailable")
}

type fakeExtractor struct {
	service *extractor.Service
}

func (value fakeExtractor) Extract(ctx context.Context, tenderID, text string) domain.ExtractResult {
	return value.service.Extract(ctx, tenderID, text)
}

func (value fakeExtractor) ExtractDocuments(ctx context.Context, tenderID string, documents []domain.SourceDocument) domain.ExtractResult {
	return value.service.ExtractDocuments(ctx, tenderID, documents)
}

func TestAnalyze(t *testing.T) {
	service := New(fakePurchases{}, fakeDownloader{}, fakeParser{}, fakeExtractor{service: extractor.New()})
	result, err := service.Analyze(context.Background(), "IS1")
	if err != nil {
		t.Fatalf("analyze failed: %v", err)
	}
	if result.State != "completed" || result.Purchase.Budget == nil || *result.Purchase.Budget != 100000 {
		t.Fatalf("unexpected result: %#v", result)
	}
	if result.Extraction == nil || len(result.Extraction.Positions) != 1 {
		t.Fatalf("unexpected extraction: %#v", result.Extraction)
	}
	if result.Extraction.CustomerBudget == nil || result.Extraction.CustomerBudget.Amount != 100000 || result.Extraction.CustomerBudget.Source != "Kontur API: InitialSum" {
		t.Fatalf("API budget was not applied: %#v", result.Extraction.CustomerBudget)
	}
	if result.Tender.Name != "Поставка фанеры" || len(result.Tender.Lots) != 1 || len(result.Tender.Lots[0].Materials) != 1 {
		t.Fatalf("unexpected business response: %#v", result.Tender)
	}
}

func TestSearchAndAnalyzeHonorsLimit(t *testing.T) {
	service := New(fakePurchases{}, fakeDownloader{}, fakeParser{}, fakeExtractor{service: extractor.New()})
	result, err := service.SearchAndAnalyze(context.Background(), json.RawMessage(`{"Text":["фанера"]}`), 1)
	if err != nil {
		t.Fatalf("batch analyze failed: %v", err)
	}
	if result.TotalFound != 2 || result.SelectedCount != 1 || result.ProcessedCount != 1 || len(result.Results) != 1 {
		t.Fatalf("unexpected batch result: %#v", result)
	}
}

func TestCleanDisplayTextDecodesHTMLEntities(t *testing.T) {
	if cleanDisplayText("IP Fabric&amp;IPBB") != "IP Fabric&IPBB" {
		t.Fatal("HTML entity was not decoded")
	}
}

func TestAnalyzeReturnsAPICardWhenDocumentParserFails(t *testing.T) {
	service := New(fakePurchases{}, fakeDownloader{}, failingParser{}, fakeExtractor{service: extractor.New()})
	result, err := service.Analyze(context.Background(), "IS1")
	if err != nil {
		t.Fatalf("parser failure must not remove API card: %v", err)
	}
	if result.Tender.ID != "IS1" || result.Tender.Name != "Поставка фанеры" || result.Tender.Budget == nil || result.State != "documents_parse_failed" {
		t.Fatalf("API fallback is incomplete: %#v", result)
	}
}

func TestBatchKeepsSearchItemWhenPurchaseCardFails(t *testing.T) {
	service := New(failingPurchases{}, fakeDownloader{}, fakeParser{}, fakeExtractor{service: extractor.New()})
	result, err := service.SearchAndAnalyze(context.Background(), json.RawMessage(`{"Text":["фанера"]}`), 1)
	if err != nil {
		t.Fatalf("batch failed: %v", err)
	}
	if len(result.Results) != 1 || result.ProcessedCount != 1 || result.FailedCount != 1 {
		t.Fatalf("failed card disappeared from the batch: %#v", result)
	}
	tender := result.Results[0].Tender
	if tender.ID != "IS-FAILED" || tender.Name != "Поставка фанеры" || tender.Budget == nil || tender.Budget.Amount != 250000 {
		t.Fatalf("search fallback is incomplete: %#v", tender)
	}
}

func TestBatchLimitIsBounded(t *testing.T) {
	if normalizeBatchLimit(0) != 1 || normalizeBatchLimit(MaxBatchSize+100) != MaxBatchSize {
		t.Fatal("batch limit is not bounded")
	}
}

func TestBatchJSONContainsOnlyTenderBusinessData(t *testing.T) {
	service := New(fakePurchases{}, fakeDownloader{}, fakeParser{}, fakeExtractor{service: extractor.New()})
	result, err := service.SearchAndAnalyze(context.Background(), json.RawMessage(`{"Text":["фанера"]}`), 1)
	if err != nil {
		t.Fatalf("batch analyze failed: %v", err)
	}
	payload, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	text := string(payload)
	for _, forbidden := range []string{`"state"`, `"relevance"`, `"downloads"`, `"parser"`, `"extraction"`, `"warnings"`} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("technical field %s leaked into response: %s", forbidden, text)
		}
	}
	if !strings.Contains(text, `"total_found":2`) || !strings.Contains(text, `"tenders"`) || !strings.Contains(text, `"lots"`) || !strings.Contains(text, `"materials"`) {
		t.Fatalf("business fields are missing: %s", text)
	}
}
