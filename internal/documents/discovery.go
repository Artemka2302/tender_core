package documents

import "strings"

func FindAttachments(value any) []Attachment {
	result := make([]Attachment, 0)
	seen := make(map[string]struct{})
	walk(value, &result, seen)
	return result
}

func walk(value any, result *[]Attachment, seen map[string]struct{}) {
	switch current := value.(type) {
	case map[string]any:
		fileName, hasName := stringField(current, "FileName", "fileName", "Name")
		fileURL, hasURL := stringField(current, "Url", "URL", "url", "DownloadUrl")
		if hasURL && strings.HasPrefix(strings.ToLower(fileURL), "http") {
			key := strings.TrimSpace(fileURL)
			if _, exists := seen[key]; !exists {
				seen[key] = struct{}{}
				if !hasName {
					fileName = "document"
				}
				*result = append(*result, Attachment{FileName: fileName, URL: fileURL})
			}
		}
		for _, child := range current {
			walk(child, result, seen)
		}
	case []any:
		for _, child := range current {
			walk(child, result, seen)
		}
	}
}

func stringField(value map[string]any, keys ...string) (string, bool) {
	for _, key := range keys {
		if raw, exists := value[key]; exists {
			if text, ok := raw.(string); ok && strings.TrimSpace(text) != "" {
				return strings.TrimSpace(text), true
			}
		}
	}
	return "", false
}
