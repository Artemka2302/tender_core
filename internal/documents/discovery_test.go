package documents

import "testing"

func TestFindAttachments(t *testing.T) {
	card := map[string]any{
		"Docs": []any{
			map[string]any{"FileName": "spec.pdf", "Url": "https://example.com/spec.pdf"},
			map[string]any{"FileName": "copy.pdf", "Url": "https://example.com/spec.pdf"},
		},
		"Lots": []any{
			map[string]any{"Documents": []any{
				map[string]any{"Name": "contract.docx", "URL": "https://example.com/contract.docx"},
			}},
		},
	}

	attachments := FindAttachments(card)
	if len(attachments) != 2 {
		t.Fatalf("expected 2 unique attachments, got %#v", attachments)
	}
}
