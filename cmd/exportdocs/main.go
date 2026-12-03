package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"tender-core/internal/documents"
	"tender-core/internal/kontur"
	"tender-core/internal/parserclient"
)

type searchItem struct {
	ID        string `json:"Id"`
	OrderName string `json:"OrderName"`
	Link      string `json:"Link"`
}

type searchResponse struct {
	TotalCount int          `json:"TotalCount"`
	Items      []searchItem `json:"Items"`
}

type documentRecord struct {
	Filename     string `json:"filename"`
	State        string `json:"state"`
	Category     string `json:"category,omitempty"`
	MarkdownFile string `json:"markdown_file,omitempty"`
	Error        string `json:"error,omitempty"`
}

type tenderRecord struct {
	Number          int                        `json:"number"`
	ID              string                     `json:"id"`
	Name            string                     `json:"name"`
	URL             string                     `json:"url,omitempty"`
	Folder          string                     `json:"folder"`
	Attachments     int                        `json:"attachments_found"`
	Downloaded      int                        `json:"documents_downloaded"`
	DownloadResults []documents.DownloadResult `json:"download_results"`
	ParserJobID     string                     `json:"parser_job_id,omitempty"`
	ParserJobIDs    []string                   `json:"parser_job_ids,omitempty"`
	ParserState     string                     `json:"parser_state,omitempty"`
	Documents       []documentRecord           `json:"documents"`
	Error           string                     `json:"error,omitempty"`
}

type exportManifest struct {
	CreatedAt  string         `json:"created_at"`
	Query      string         `json:"query"`
	DateFrom   string         `json:"date_from"`
	DateTo     string         `json:"date_to"`
	TotalFound int            `json:"total_found"`
	Selected   int            `json:"selected"`
	Tenders    []tenderRecord `json:"tenders"`
}

var unsafeFilename = regexp.MustCompile(`[\\/:*?"<>|]+`)

func main() {
	query := flag.String("query", "фанера", "поисковая фраза")
	limit := flag.Int("limit", 10, "количество тендеров")
	dateFrom := flag.String("from", "2026-11-01", "начальная дата YYYY-MM-DD")
	dateTo := flag.String("to", "2026-12-31", "конечная дата YYYY-MM-DD")
	output := flag.String("out", "", "каталог экспорта")
	normalizeOnly := flag.Bool("normalize-only", false, "только выровнять номера и имена папок готового экспорта")
	flag.Parse()

	if *limit < 1 || *limit > 100 {
		fatalf("limit должен быть от 1 до 100")
	}
	if strings.TrimSpace(*output) == "" {
		fatalf("out обязателен")
	}

	root, err := filepath.Abs(*output)
	if err != nil {
		fatalf("определить путь экспорта: %v", err)
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		fatalf("создать каталог экспорта: %v", err)
	}
	if *normalizeOnly {
		manifest, ok := loadManifest(root)
		if !ok {
			fatalf("manifest.json не найден или повреждён")
		}
		if err := normalizeExportFolders(root, &manifest); err != nil {
			fatalf("нормализовать папки: %v", err)
		}
		writeManifest(root, manifest)
		writeRootIndex(root, manifest)
		for _, record := range manifest.Tenders {
			writeTenderIndex(filepath.Join(root, record.Folder), record)
		}
		fmt.Printf("Папки нормализованы: %s\n", root)
		return
	}
	if strings.TrimSpace(os.Getenv("KONTUR_API_KEY")) == "" {
		fatalf("KONTUR_API_KEY не задан")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Hour)
	defer cancel()
	konturClient := kontur.New(
		environment("KONTUR_BASE_URL", "https://api-zakupki.kontur.ru"),
		os.Getenv("KONTUR_API_KEY"),
		2*time.Minute,
		3,
	)
	parserBaseURL := environment("PARSER_BASE_URL", "http://127.0.0.1:8080")
	downloader := documents.NewDownloader(3*time.Minute, 1000, 100<<20)

	filters, err := json.Marshal(map[string]any{
		"Text":                 []string{strings.TrimSpace(*query)},
		"DateTimeFrom":         *dateFrom + "T00:00:00+03:00",
		"DateTimeTo":           *dateTo + "T23:59:59+03:00",
		"PurchaseStatuses":     []int{1},
		"Attachments":          true,
		"AllowForeignCurrency": false,
		"PageNumber":           1,
	})
	if err != nil {
		fatalf("собрать поисковый запрос: %v", err)
	}
	rawSearch, err := konturClient.Search(ctx, filters)
	if err != nil {
		fatalf("поиск тендеров: %v", err)
	}
	var found searchResponse
	if err := json.Unmarshal(rawSearch, &found); err != nil {
		fatalf("прочитать ответ поиска: %v", err)
	}
	items := uniqueItems(found.Items, *limit)
	manifest := exportManifest{
		CreatedAt:  time.Now().Format(time.RFC3339),
		Query:      strings.TrimSpace(*query),
		DateFrom:   *dateFrom,
		DateTo:     *dateTo,
		TotalFound: found.TotalCount,
		Selected:   len(items),
		Tenders:    make([]tenderRecord, 0, len(items)),
	}
	if previous, ok := loadManifest(root); ok && previous.Query == manifest.Query && previous.DateFrom == manifest.DateFrom && previous.DateTo == manifest.DateTo {
		manifest.CreatedAt = previous.CreatedAt
		manifest.Tenders = previous.Tenders
	}
	writeRootIndex(root, manifest)

	for index, item := range items {
		if manifestHasTender(manifest, item.ID) {
			fmt.Printf("[%d] %s — уже экспортирован, пропускаю\n", index+1, item.ID)
			continue
		}
		record := exportTender(ctx, index+1, item, root, konturClient, downloader, parserBaseURL)
		manifest.Tenders = append(manifest.Tenders, record)
		sort.Slice(manifest.Tenders, func(i, j int) bool { return manifest.Tenders[i].Number < manifest.Tenders[j].Number })
		writeManifest(root, manifest)
		writeRootIndex(root, manifest)
	}
	writeManifest(root, manifest)
	writeRootIndex(root, manifest)
	fmt.Printf("Готово: %s\n", root)
}

func exportTender(
	ctx context.Context,
	number int,
	item searchItem,
	root string,
	konturClient *kontur.Client,
	downloader *documents.Downloader,
	parserBaseURL string,
) tenderRecord {
	item.ID = strings.TrimSpace(item.ID)
	name := cleanText(item.OrderName)
	folderName := fmt.Sprintf("%02d_%s_%s", number, safeName(item.ID, 60), safeName(name, 100))
	folderPath := filepath.Join(root, folderName)
	record := tenderRecord{
		Number: number, ID: item.ID, Name: name, URL: strings.TrimSpace(item.Link), Folder: folderName,
		DownloadResults: []documents.DownloadResult{}, Documents: []documentRecord{},
	}
	if err := os.MkdirAll(folderPath, 0o755); err != nil {
		record.Error = fmt.Sprintf("создать папку: %v", err)
		return record
	}
	fmt.Printf("[%d] %s — получаю карточку\n", number, item.ID)
	rawCard, err := konturClient.GetPurchase(ctx, item.ID)
	if err != nil {
		record.Error = fmt.Sprintf("получить карточку: %v", err)
		writeTenderIndex(folderPath, record)
		return record
	}
	var card map[string]any
	if err := json.Unmarshal(rawCard, &card); err != nil {
		record.Error = fmt.Sprintf("прочитать карточку: %v", err)
		writeTenderIndex(folderPath, record)
		return record
	}
	if title := firstString(card, "Title", "OrderName", "Name"); title != "" {
		record.Name = title
	}
	if link := firstString(card, "Link", "link"); link != "" {
		record.URL = link
	}
	attachments := documents.FindAttachments(card)
	record.Attachments = len(attachments)
	fmt.Printf("[%d] %s — найдено документов: %d\n", number, item.ID, len(attachments))
	if len(attachments) == 0 {
		writeTenderIndex(folderPath, record)
		return record
	}

	files, downloadResults := downloader.Download(ctx, attachments)
	record.DownloadResults = downloadResults
	record.Downloaded = len(files)
	fmt.Printf("[%d] %s — скачано: %d/%d, отправляю в OCR\n", number, item.ID, len(files), len(attachments))
	if len(files) == 0 {
		record.Error = "не удалось скачать ни одного документа"
		writeTenderIndex(folderPath, record)
		return record
	}

	record.ParserState = "completed"
	record.ParserJobIDs = []string{}
	usedNames := make(map[string]int)
	for fileIndex, file := range files {
		fmt.Printf("[%d] %s — OCR %d/%d: %s\n", number, item.ID, fileIndex+1, len(files), file.Name)
		fileContext, cancel := context.WithTimeout(ctx, 7*time.Minute)
		parsed, parseError := parserclient.New(parserBaseURL, time.Second, 7*time.Minute).Parse(fileContext, []parserclient.File{file})
		cancel()
		if parseError != nil {
			record.ParserState = "partial"
			record.Documents = append(record.Documents, documentRecord{
				Filename: file.Name, State: "failed", Error: parseError.Error(),
			})
			writeTenderIndex(folderPath, record)
			continue
		}
		if record.ParserJobID == "" {
			record.ParserJobID = parsed.JobID
		}
		record.ParserJobIDs = append(record.ParserJobIDs, parsed.JobID)
		if parsed.State != "completed" {
			record.ParserState = "partial"
		}
		appendParsedOutput(folderPath, &record, parsed, usedNames)
		writeTenderIndex(folderPath, record)
	}
	writeTenderIndex(folderPath, record)
	fmt.Printf("[%d] %s — Markdown-файлов: %d, состояние: %s\n", number, item.ID, countMarkdown(record.Documents), record.ParserState)
	return record
}

func appendParsedOutput(
	folderPath string,
	record *tenderRecord,
	parsed parserclient.Output,
	usedNames map[string]int,
) {
	markdownByName := make(map[string][]parserclient.ParsedDocument)
	for _, document := range parsed.ParsedDocuments {
		markdownByName[document.Filename] = append(markdownByName[document.Filename], document)
	}
	for documentIndex, result := range parsed.Documents {
		document := documentRecord{
			Filename: result.Filename, State: result.State, Category: result.Category,
			Error: firstNonEmpty(result.Error, result.ErrorCode),
		}
		candidates := markdownByName[result.Filename]
		if len(candidates) > 0 {
			parsedDocument := candidates[0]
			markdownByName[result.Filename] = candidates[1:]
			filename := uniqueMarkdownName(documentIndex+1, parsedDocument.Filename, usedNames)
			content := documentHeader(*record, parsedDocument) + parsedDocument.Markdown
			if err := os.WriteFile(filepath.Join(folderPath, filename), []byte(content), 0o644); err != nil {
				document.Error = fmt.Sprintf("сохранить markdown: %v", err)
			} else {
				document.MarkdownFile = filename
			}
		}
		record.Documents = append(record.Documents, document)
	}
	// Archives can produce more parsed documents than top-level result records.
	remaining := make([]parserclient.ParsedDocument, 0)
	for _, candidates := range markdownByName {
		remaining = append(remaining, candidates...)
	}
	sort.Slice(remaining, func(i, j int) bool { return remaining[i].Filename < remaining[j].Filename })
	for _, parsedDocument := range remaining {
		filename := uniqueMarkdownName(len(record.Documents)+1, parsedDocument.Filename, usedNames)
		content := documentHeader(*record, parsedDocument) + parsedDocument.Markdown
		document := documentRecord{Filename: parsedDocument.Filename, State: "completed", Category: parsedDocument.Category}
		if err := os.WriteFile(filepath.Join(folderPath, filename), []byte(content), 0o644); err != nil {
			document.Error = fmt.Sprintf("сохранить markdown: %v", err)
		} else {
			document.MarkdownFile = filename
		}
		record.Documents = append(record.Documents, document)
	}
}

func uniqueItems(items []searchItem, limit int) []searchItem {
	result := make([]searchItem, 0, limit)
	seen := make(map[string]struct{})
	for _, item := range items {
		item.ID = strings.TrimSpace(item.ID)
		if item.ID == "" {
			continue
		}
		if _, exists := seen[item.ID]; exists {
			continue
		}
		seen[item.ID] = struct{}{}
		result = append(result, item)
		if len(result) == limit {
			break
		}
	}
	return result
}

func writeManifest(root string, manifest exportManifest) {
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(filepath.Join(root, "manifest.json"), append(data, '\n'), 0o644)
}

func loadManifest(root string) (exportManifest, bool) {
	data, err := os.ReadFile(filepath.Join(root, "manifest.json"))
	if err != nil {
		return exportManifest{}, false
	}
	var manifest exportManifest
	if json.Unmarshal(data, &manifest) != nil {
		return exportManifest{}, false
	}
	return manifest, true
}

func manifestHasTender(manifest exportManifest, tenderID string) bool {
	tenderID = strings.TrimSpace(tenderID)
	for _, record := range manifest.Tenders {
		if strings.TrimSpace(record.ID) == tenderID {
			return true
		}
	}
	return false
}

func normalizeExportFolders(root string, manifest *exportManifest) error {
	sort.SliceStable(manifest.Tenders, func(i, j int) bool {
		return manifest.Tenders[i].Number < manifest.Tenders[j].Number
	})
	temporaryFolders := make([]string, len(manifest.Tenders))
	for index := range manifest.Tenders {
		oldPath := filepath.Join(root, manifest.Tenders[index].Folder)
		temporaryPath := filepath.Join(root, fmt.Sprintf(".renaming-%d-%02d", os.Getpid(), index+1))
		if err := os.Rename(oldPath, temporaryPath); err != nil {
			return fmt.Errorf("переместить %s: %w", manifest.Tenders[index].Folder, err)
		}
		temporaryFolders[index] = temporaryPath
	}
	referenced := make(map[string]struct{}, len(manifest.Tenders))
	for index := range manifest.Tenders {
		folder := fmt.Sprintf("%02d_%s", index+1, safeName(manifest.Tenders[index].ID, 80))
		if err := os.Rename(temporaryFolders[index], filepath.Join(root, folder)); err != nil {
			return fmt.Errorf("создать %s: %w", folder, err)
		}
		manifest.Tenders[index].Number = index + 1
		manifest.Tenders[index].Folder = folder
		referenced[folder] = struct{}{}
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if _, ok := referenced[entry.Name()]; ok {
			continue
		}
		// Remove only empty leftovers from interrupted export attempts.
		_ = os.Remove(filepath.Join(root, entry.Name()))
	}
	return nil
}

func writeRootIndex(root string, manifest exportManifest) {
	var builder strings.Builder
	fmt.Fprintf(&builder, "# Экспорт документов тендеров\n\n")
	fmt.Fprintf(&builder, "- Поиск: **%s**\n", manifest.Query)
	fmt.Fprintf(&builder, "- Период: **%s — %s**\n", manifest.DateFrom, manifest.DateTo)
	fmt.Fprintf(&builder, "- Найдено Контур.Закупками: **%d**\n", manifest.TotalFound)
	fmt.Fprintf(&builder, "- Выбрано для экспорта: **%d**\n\n", manifest.Selected)
	fmt.Fprintf(&builder, "| № | Тендер | Вложения | Скачано | Markdown | Состояние |\n")
	fmt.Fprintf(&builder, "|---:|---|---:|---:|---:|---|\n")
	for _, tender := range manifest.Tenders {
		state := tender.ParserState
		if tender.Error != "" {
			state = tender.Error
		}
		fmt.Fprintf(&builder, "| %d | [%s](%s/_index.md) | %d | %d | %d | %s |\n",
			tender.Number, markdownCell(tender.Name), tender.Folder, tender.Attachments, tender.Downloaded, countMarkdown(tender.Documents), markdownCell(state))
	}
	_ = os.WriteFile(filepath.Join(root, "README.md"), []byte(builder.String()), 0o644)
}

func writeTenderIndex(folder string, record tenderRecord) {
	var builder strings.Builder
	fmt.Fprintf(&builder, "# %s\n\n", record.Name)
	fmt.Fprintf(&builder, "- ID: `%s`\n", record.ID)
	if record.URL != "" {
		fmt.Fprintf(&builder, "- Источник: [%s](%s)\n", record.URL, record.URL)
	}
	fmt.Fprintf(&builder, "- Вложений найдено: **%d**\n", record.Attachments)
	fmt.Fprintf(&builder, "- Успешно скачано: **%d**\n", record.Downloaded)
	jobIDs := append([]string(nil), record.ParserJobIDs...)
	if len(jobIDs) == 0 && record.ParserJobID != "" {
		jobIDs = append(jobIDs, record.ParserJobID)
	}
	fmt.Fprintf(&builder, "- Задания парсера: `%s`\n", strings.Join(jobIDs, "`, `"))
	fmt.Fprintf(&builder, "- Состояние парсера: **%s**\n", firstNonEmpty(record.ParserState, "не запускался"))
	if record.Error != "" {
		fmt.Fprintf(&builder, "- Ошибка: **%s**\n", record.Error)
	}
	fmt.Fprintf(&builder, "\n## Распознанные документы\n\n")
	fmt.Fprintf(&builder, "| Файл | Категория | Состояние | Markdown | Ошибка |\n")
	fmt.Fprintf(&builder, "|---|---|---|---|---|\n")
	for _, document := range record.Documents {
		markdownLink := "—"
		if document.MarkdownFile != "" {
			markdownLink = fmt.Sprintf("[открыть](%s)", document.MarkdownFile)
		}
		fmt.Fprintf(&builder, "| %s | %s | %s | %s | %s |\n",
			markdownCell(document.Filename), markdownCell(document.Category), markdownCell(document.State), markdownLink, markdownCell(document.Error))
	}
	fmt.Fprintf(&builder, "\n## Загрузка исходных вложений\n\n")
	fmt.Fprintf(&builder, "| Файл | Состояние | Размер | Ошибка |\n")
	fmt.Fprintf(&builder, "|---|---|---:|---|\n")
	for _, download := range record.DownloadResults {
		fmt.Fprintf(&builder, "| %s | %s | %d | %s |\n",
			markdownCell(download.FileName), markdownCell(download.State), download.Size, markdownCell(download.Error))
	}
	_ = os.WriteFile(filepath.Join(folder, "_index.md"), []byte(builder.String()), 0o644)
}

func documentHeader(record tenderRecord, document parserclient.ParsedDocument) string {
	return fmt.Sprintf(
		"<!-- Тендер: %s | ID: %s | Исходный документ: %s | Категория: %s -->\n\n# %s\n\n",
		record.Name, record.ID, document.Filename, document.Category, document.Filename,
	)
}

func uniqueMarkdownName(index int, original string, used map[string]int) string {
	base := strings.TrimSuffix(original, filepath.Ext(original))
	base = safeName(base, 120)
	if base == "" {
		base = "document"
	}
	name := fmt.Sprintf("%03d_%s.md", index, base)
	used[name]++
	if used[name] > 1 {
		name = fmt.Sprintf("%03d_%s_%d.md", index, base, used[name])
	}
	return name
}

func safeName(value string, maxRunes int) string {
	value = cleanText(value)
	value = unsafeFilename.ReplaceAllString(value, "_")
	value = strings.Trim(value, " ._-")
	value = strings.Join(strings.Fields(value), " ")
	if maxRunes > 0 && utf8.RuneCountInString(value) > maxRunes {
		value = string([]rune(value)[:maxRunes])
		value = strings.TrimSpace(value)
	}
	return value
}

func cleanText(value string) string {
	value = html.UnescapeString(strings.TrimSpace(value))
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, value)
}

func firstString(value map[string]any, keys ...string) string {
	for _, key := range keys {
		if text, ok := value[key].(string); ok && strings.TrimSpace(text) != "" {
			return cleanText(text)
		}
	}
	return ""
}

func countMarkdown(documents []documentRecord) int {
	count := 0
	for _, document := range documents {
		if document.MarkdownFile != "" {
			count++
		}
	}
	return count
}

func markdownCell(value string) string {
	value = strings.ReplaceAll(value, "|", "\\|")
	value = strings.ReplaceAll(value, "\n", " ")
	return strings.TrimSpace(value)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func environment(name, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(name)); value != "" {
		return value
	}
	return fallback
}

func fatalf(format string, arguments ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", arguments...)
	os.Exit(1)
}
