package documents

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"time"

	"tender-core/internal/parserclient"
)

type Attachment struct {
	FileName string `json:"file_name"`
	URL      string `json:"url"`
}

type DownloadResult struct {
	FileName string `json:"file_name"`
	URL      string `json:"url"`
	State    string `json:"state"`
	Size     int    `json:"size_bytes,omitempty"`
	Reason   string `json:"reason,omitempty"`
	Error    string `json:"error,omitempty"`
}

type Downloader struct {
	httpClient        *http.Client
	insecureTLSClient *http.Client
	maxDocuments      int
	maxDocumentBytes  int64
}

var insecureTLSFallbackHosts = map[string]struct{}{
	"estore.gz-spb.ru": {},
	"zakupki.gov.ru":   {},
}

func NewDownloader(timeout time.Duration, maxDocuments int, maxDocumentBytes int64) *Downloader {
	if timeout <= 0 {
		timeout = 2 * time.Minute
	}
	if maxDocuments <= 0 {
		maxDocuments = 20
	}
	if maxDocumentBytes <= 0 {
		maxDocumentBytes = 100 << 20
	}
	checkRedirect := func(request *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return fmt.Errorf("too many redirects")
		}
		return validateURL(request.URL)
	}
	insecureTransport := http.DefaultTransport.(*http.Transport).Clone()
	insecureTransport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} // limited to allowlisted hosts after verified-chain failure
	return &Downloader{
		httpClient: &http.Client{Timeout: timeout, CheckRedirect: checkRedirect},
		insecureTLSClient: &http.Client{
			Timeout: timeout, CheckRedirect: checkRedirect, Transport: insecureTransport,
		},
		maxDocuments:     maxDocuments,
		maxDocumentBytes: maxDocumentBytes,
	}
}

func (downloader *Downloader) Download(
	ctx context.Context,
	attachments []Attachment,
) ([]parserclient.File, []DownloadResult) {
	if len(attachments) > downloader.maxDocuments {
		attachments = attachments[:downloader.maxDocuments]
	}
	files := make([]parserclient.File, 0, len(attachments))
	results := make([]DownloadResult, 0, len(attachments))
	for _, attachment := range attachments {
		result := DownloadResult{FileName: attachment.FileName, URL: attachment.URL}
		file, err := downloader.downloadOne(ctx, attachment)
		if err != nil {
			result.State = "failed"
			result.Error = err.Error()
			results = append(results, result)
			continue
		}
		result.State = "downloaded"
		result.Size = len(file.Data)
		files = append(files, file)
		results = append(results, result)
	}
	return files, results
}

func (downloader *Downloader) downloadOne(
	ctx context.Context,
	attachment Attachment,
) (parserclient.File, error) {
	parsedURL, err := url.Parse(strings.TrimSpace(attachment.URL))
	if err != nil {
		return parserclient.File{}, fmt.Errorf("invalid document URL: %w", err)
	}
	if err := validateURL(parsedURL); err != nil {
		return parserclient.File{}, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, parsedURL.String(), nil)
	if err != nil {
		return parserclient.File{}, err
	}
	request.Header.Set("Accept", "application/octet-stream,*/*")
	request.Header.Set(
		"User-Agent",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/131.0 Safari/537.36",
	)
	request.Header.Set("Referer", documentReferer(parsedURL))
	response, err := downloader.httpClient.Do(request)
	if err != nil && canRetryWithoutTLSVerification(parsedURL.Hostname(), err) {
		response, err = downloader.insecureTLSClient.Do(request.Clone(ctx))
	}
	if err != nil {
		return parserclient.File{}, err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return parserclient.File{}, fmt.Errorf("document source returned HTTP %d", response.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, downloader.maxDocumentBytes+1))
	if err != nil {
		return parserclient.File{}, err
	}
	if int64(len(body)) > downloader.maxDocumentBytes {
		return parserclient.File{}, fmt.Errorf("document exceeds %d bytes", downloader.maxDocumentBytes)
	}
	if len(body) == 0 {
		return parserclient.File{}, fmt.Errorf("document is empty")
	}
	fileName := strings.TrimSpace(attachment.FileName)
	if fileName == "" {
		fileName = fileNameFromResponse(response, parsedURL)
	}
	return parserclient.File{Name: fileName, Data: body}, nil
}

func canRetryWithoutTLSVerification(host string, err error) bool {
	if _, allowed := insecureTLSFallbackHosts[strings.ToLower(host)]; !allowed {
		return false
	}
	var unknownAuthority x509.UnknownAuthorityError
	return errors.As(err, &unknownAuthority)
}

func validateURL(value *url.URL) error {
	if value.Scheme != "http" && value.Scheme != "https" {
		return fmt.Errorf("document URL must use HTTP or HTTPS")
	}
	if value.Hostname() == "" || value.User != nil {
		return fmt.Errorf("document URL is not allowed")
	}
	return nil
}

func documentReferer(value *url.URL) string {
	root := "/"
	parts := strings.Split(strings.Trim(value.Path, "/"), "/")
	if len(parts) > 0 && parts[0] != "" {
		root += parts[0] + "/"
	}
	return value.Scheme + "://" + value.Host + root
}

func fileNameFromResponse(response *http.Response, sourceURL *url.URL) string {
	if _, params, err := mime.ParseMediaType(response.Header.Get("Content-Disposition")); err == nil {
		if name := strings.TrimSpace(params["filename"]); name != "" {
			return name
		}
	}
	name := strings.TrimSpace(sourceURL.Path)
	if slash := strings.LastIndex(name, "/"); slash >= 0 {
		name = name[slash+1:]
	}
	if name == "" {
		return "document"
	}
	return name
}
