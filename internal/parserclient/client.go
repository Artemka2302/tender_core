package parserclient

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"strings"
	"time"
)

const maxParserResponseBytes = 32 << 20

type File struct {
	Name string
	Data []byte
}

type Client struct {
	baseURL     string
	httpClient  *http.Client
	pollEvery   time.Duration
	maxWaitTime time.Duration
}

type JobCreated struct {
	JobID     string `json:"job_id"`
	State     string `json:"state"`
	StatusURL string `json:"status_url"`
	ResultURL string `json:"result_url"`
}

type JobStatus struct {
	JobID           string `json:"job_id"`
	State           string `json:"state"`
	ProgressCurrent int    `json:"progress_current"`
	ProgressTotal   int    `json:"progress_total"`
	Error           string `json:"error"`
}

type ResultSummary struct {
	Total       int `json:"total"`
	Completed   int `json:"completed"`
	Unsupported int `json:"unsupported"`
	Failed      int `json:"failed"`
	Archives    int `json:"archives"`
}

type DocumentResult struct {
	Filename       string `json:"filename"`
	State          string `json:"state"`
	DetectedFormat string `json:"detected_format,omitempty"`
	Category       string `json:"category,omitempty"`
	MarkdownPath   string `json:"markdown_path,omitempty"`
	ErrorCode      string `json:"error_code,omitempty"`
	Error          string `json:"error,omitempty"`
}

type PackageResult struct {
	JobID     string           `json:"job_id"`
	Summary   ResultSummary    `json:"summary"`
	Documents []DocumentResult `json:"documents"`
}

type Output struct {
	JobID           string           `json:"job_id"`
	State           string           `json:"state"`
	Summary         ResultSummary    `json:"summary"`
	Documents       []DocumentResult `json:"documents"`
	ParsedDocuments []ParsedDocument `json:"-"`
	Markdown        string           `json:"-"`
}

type ParsedDocument struct {
	Filename string
	Category string
	Markdown string
}

func New(baseURL string, pollEvery, maxWaitTime time.Duration) *Client {
	if pollEvery <= 0 {
		pollEvery = time.Second
	}
	if maxWaitTime <= 0 {
		maxWaitTime = 30 * time.Minute
	}
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: 0,
		},
		pollEvery:   pollEvery,
		maxWaitTime: maxWaitTime,
	}
}

func (client *Client) Parse(ctx context.Context, files []File) (Output, error) {
	if client.baseURL == "" {
		return Output{}, fmt.Errorf("parser service is not configured")
	}
	if len(files) == 0 {
		return Output{}, fmt.Errorf("at least one document is required")
	}

	created, err := client.createJob(ctx, files)
	if err != nil {
		return Output{}, err
	}

	waitContext, cancel := context.WithTimeout(ctx, client.maxWaitTime)
	defer cancel()
	status, err := client.wait(waitContext, created.JobID)
	if err != nil {
		return Output{}, err
	}
	packageResult, err := client.getResult(ctx, created.JobID)
	if err != nil {
		if status.State == "failed" {
			return Output{JobID: created.JobID, State: status.State}, nil
		}
		return Output{}, err
	}
	markdown, err := client.getMarkdown(ctx, created.JobID)
	if err != nil {
		return Output{}, err
	}
	parsedDocuments := make([]ParsedDocument, 0, len(packageResult.Documents))
	for _, document := range packageResult.Documents {
		if document.State != "completed" || document.MarkdownPath == "" {
			continue
		}
		content, artifactError := client.getArtifact(ctx, created.JobID, document.MarkdownPath)
		if artifactError != nil {
			return Output{}, fmt.Errorf("download parsed document %s: %w", document.Filename, artifactError)
		}
		parsedDocuments = append(parsedDocuments, ParsedDocument{
			Filename: document.Filename,
			Category: document.Category,
			Markdown: content,
		})
	}
	return Output{
		JobID:           created.JobID,
		State:           status.State,
		Summary:         packageResult.Summary,
		Documents:       packageResult.Documents,
		ParsedDocuments: parsedDocuments,
		Markdown:        markdown,
	}, nil
}

func (client *Client) Ready(ctx context.Context) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, client.baseURL+"/health/ready", nil)
	if err != nil {
		return err
	}
	response, err := client.httpClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("parser readiness returned HTTP %d", response.StatusCode)
	}
	return nil
}

func (client *Client) createJob(ctx context.Context, files []File) (JobCreated, error) {
	reader, writer := io.Pipe()
	multipartWriter := multipart.NewWriter(writer)
	go func() {
		var writeError error
		defer func() {
			if writeError != nil {
				_ = writer.CloseWithError(writeError)
				return
			}
			writeError = multipartWriter.Close()
			if writeError != nil {
				_ = writer.CloseWithError(writeError)
				return
			}
			_ = writer.Close()
		}()

		for _, file := range files {
			header := make(textproto.MIMEHeader)
			header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="files"; filename="%s"`, escapeFilename(file.Name)))
			header.Set("Content-Type", "application/octet-stream")
			part, err := multipartWriter.CreatePart(header)
			if err != nil {
				writeError = err
				return
			}
			if _, err = part.Write(file.Data); err != nil {
				writeError = err
				return
			}
		}
	}()

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, client.baseURL+"/v1/documents", reader)
	if err != nil {
		return JobCreated{}, err
	}
	request.Header.Set("Content-Type", multipartWriter.FormDataContentType())
	request.Header.Set("Accept", "application/json")

	var created JobCreated
	if err := client.doJSON(request, &created); err != nil {
		return JobCreated{}, err
	}
	if created.JobID == "" {
		return JobCreated{}, fmt.Errorf("parser returned an empty job id")
	}
	return created, nil
}

func (client *Client) wait(ctx context.Context, jobID string) (JobStatus, error) {
	for {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, client.baseURL+"/v1/documents/"+jobID, nil)
		if err != nil {
			return JobStatus{}, err
		}
		var status JobStatus
		if err := client.doJSON(request, &status); err != nil {
			return JobStatus{}, err
		}
		switch status.State {
		case "completed", "partial", "failed":
			return status, nil
		}
		timer := time.NewTimer(client.pollEvery)
		select {
		case <-ctx.Done():
			timer.Stop()
			return JobStatus{}, ctx.Err()
		case <-timer.C:
		}
	}
}

func (client *Client) getResult(ctx context.Context, jobID string) (PackageResult, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, client.baseURL+"/v1/documents/"+jobID+"/result", nil)
	if err != nil {
		return PackageResult{}, err
	}
	var result PackageResult
	if err := client.doJSON(request, &result); err != nil {
		return PackageResult{}, err
	}
	return result, nil
}

func (client *Client) getMarkdown(ctx context.Context, jobID string) (string, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, client.baseURL+"/v1/documents/"+jobID+"/result.md", nil)
	if err != nil {
		return "", err
	}
	response, err := client.httpClient.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return "", fmt.Errorf("parser markdown returned HTTP %d", response.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxParserResponseBytes+1))
	if err != nil {
		return "", err
	}
	if len(body) > maxParserResponseBytes {
		return "", fmt.Errorf("parser markdown is too large")
	}
	return string(body), nil
}

func (client *Client) getArtifact(ctx context.Context, jobID, artifactPath string) (string, error) {
	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		client.baseURL+"/v1/documents/"+jobID+"/artifacts/"+strings.TrimLeft(artifactPath, "/"),
		nil,
	)
	if err != nil {
		return "", err
	}
	response, err := client.httpClient.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return "", fmt.Errorf("parser artifact returned HTTP %d", response.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxParserResponseBytes+1))
	if err != nil {
		return "", err
	}
	if len(body) > maxParserResponseBytes {
		return "", fmt.Errorf("parser artifact is too large")
	}
	return string(body), nil
}

func (client *Client) doJSON(request *http.Request, target any) error {
	response, err := client.httpClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(response.Body, 4096))
		return fmt.Errorf("parser returned HTTP %d: %s", response.StatusCode, strings.TrimSpace(string(body)))
	}
	decoder := json.NewDecoder(io.LimitReader(response.Body, maxParserResponseBytes))
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("invalid parser response: %w", err)
	}
	return nil
}

func escapeFilename(value string) string {
	value = strings.ReplaceAll(value, "\\", "_")
	value = strings.ReplaceAll(value, `"`, "_")
	value = strings.ReplaceAll(value, "\r", "_")
	value = strings.ReplaceAll(value, "\n", "_")
	if strings.TrimSpace(value) == "" {
		return "document"
	}
	return value
}
