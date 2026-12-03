package documents

import (
	"path/filepath"
	"strings"
)

type SelectionNeeds struct {
	Positions bool
	Prices    bool
	Delivery  bool
	Payment   bool
}

type Selection struct {
	Selected []Attachment
	Skipped  []DownloadResult
}

var compositionKeywords = []string{
	"техническое задание",
	"техническая часть",
	"технические требования",
	"техзадание",
	"спецификац",
	"описание объекта",
	"перечень товар",
	"перечень материал",
	"ведомость материал",
	"ведомость объемов работ",
	"ведомость объёмов работ",
	"ведомость объемов",
	"ведомость объёмов",
	"вор ",
	"комплектац",
	"приложение к тз",
	"приложение № 2 к договору - тз",
	"опросный лист",
}

var priceKeywords = []string{
	"ткп",
	"нмцк",
	"нмцд",
	"расчет цены",
	"расчёт цены",
	"обоснование цены",
	"калькуляц",
	"смета",
	"коммерческ",
	"части v",
	"форма подачи кп",
	"форма коммерческого предложения",
	"формат оферты",
}

var contractKeywords = []string{
	"проект договора",
	"проект контракта",
	"договор",
	"контракт",
	"условия поставки",
	"часть iv",
}

var skipKeywords = []string{
	"общие условия",
	"инструкция участник",
	"форма заявки",
	"требования к участник",
	"приказ",
	"стандарт",
	"визуализац",
	"чертеж",
	"чертёж",
	"сертификат",
	"протокол",
	"с датами",
	"извещение",
}

func SelectAttachments(attachments []Attachment, needs SelectionNeeds) Selection {
	selection := Selection{
		Selected: make([]Attachment, 0),
		Skipped:  make([]DownloadResult, 0),
	}
	selectedURLs := make(map[string]struct{})
	unknownArchives := make([]Attachment, 0)

	for _, attachment := range attachments {
		name := normalizeFilename(attachment.FileName)
		purpose := ""
		switch {
		case needs.Positions && containsKeyword(name, compositionKeywords):
			purpose = "composition"
		case needs.Prices && containsKeyword(name, priceKeywords):
			purpose = "pricing"
		case (needs.Delivery || needs.Payment) && containsKeyword(name, contractKeywords):
			purpose = "contract"
		case containsKeyword(name, skipKeywords):
			selection.Skipped = append(selection.Skipped, skipped(attachment, "document_not_needed"))
			continue
		case isArchive(attachment.FileName):
			unknownArchives = append(unknownArchives, attachment)
			continue
		default:
			selection.Skipped = append(selection.Skipped, skipped(attachment, "document_purpose_not_selected"))
			continue
		}
		_ = purpose
		if _, exists := selectedURLs[attachment.URL]; !exists {
			selectedURLs[attachment.URL] = struct{}{}
			selection.Selected = append(selection.Selected, attachment)
		}
	}

	if needs.Positions && !hasCompositionDocument(selection.Selected) && len(unknownArchives) > 0 {
		fallback := unknownArchives[0]
		selection.Selected = append(selection.Selected, fallback)
		selectedURLs[fallback.URL] = struct{}{}
		unknownArchives = unknownArchives[1:]
	}
	for _, attachment := range unknownArchives {
		if _, selected := selectedURLs[attachment.URL]; selected {
			continue
		}
		selection.Skipped = append(selection.Skipped, skipped(attachment, "archive_not_needed"))
	}

	if len(selection.Selected) == 0 && len(attachments) > 0 && needs.Positions {
		selection.Selected = append(selection.Selected, attachments[0])
		filtered := selection.Skipped[:0]
		for _, item := range selection.Skipped {
			if item.URL != attachments[0].URL {
				filtered = append(filtered, item)
			}
		}
		selection.Skipped = filtered
	}
	return selection
}

func skipped(attachment Attachment, reason string) DownloadResult {
	return DownloadResult{
		FileName: attachment.FileName,
		URL:      attachment.URL,
		State:    "skipped",
		Reason:   reason,
	}
}

func hasCompositionDocument(attachments []Attachment) bool {
	for _, attachment := range attachments {
		if containsKeyword(normalizeFilename(attachment.FileName), compositionKeywords) {
			return true
		}
	}
	return false
}

func containsKeyword(value string, keywords []string) bool {
	for _, keyword := range keywords {
		if strings.Contains(value, keyword) {
			return true
		}
	}
	return false
}

func normalizeFilename(value string) string {
	value = strings.ToLower(strings.ReplaceAll(value, "ё", "е"))
	return strings.Join(strings.Fields(value), " ")
}

func isArchive(fileName string) bool {
	switch strings.ToLower(filepath.Ext(fileName)) {
	case ".zip", ".rar", ".7z":
		return true
	default:
		return false
	}
}
