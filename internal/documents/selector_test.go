package documents

import "testing"

func TestSelectsOnlyNeededDocuments(t *testing.T) {
	attachments := []Attachment{
		{FileName: "Часть III. Техническая часть документации.ZIP", URL: "https://example.com/tech"},
		{FileName: "Приложение к части V.XLSX", URL: "https://example.com/price"},
		{FileName: "Часть I. Общие условия.DOCX", URL: "https://example.com/general"},
		{FileName: "Часть IV. Проект договора.ZIP", URL: "https://example.com/contract"},
		{FileName: "ЗП-26-37832 с датами.DOCX", URL: "https://example.com/dates"},
	}
	selection := SelectAttachments(attachments, SelectionNeeds{Positions: true, Prices: true, Delivery: true, Payment: true})
	if len(selection.Selected) != 3 {
		t.Fatalf("expected 3 selected documents, got %#v", selection.Selected)
	}
	if len(selection.Skipped) != 2 {
		t.Fatalf("expected 2 skipped documents, got %#v", selection.Skipped)
	}
}

func TestSelectsCommercialProposalFormAsPricing(t *testing.T) {
	selection := SelectAttachments(
		[]Attachment{{FileName: "Форма ТКП.XLS", URL: "https://example.com/tkp"}},
		SelectionNeeds{Prices: true},
	)
	if len(selection.Selected) != 1 || len(selection.Skipped) != 0 {
		t.Fatalf("TKP pricing document was not selected: %#v", selection)
	}
}

func TestSelectsWorkQuantityStatementAsComposition(t *testing.T) {
	selection := SelectAttachments(
		[]Attachment{
			{FileName: "ВОР Склад Ростов (земляные работы).XLSX", URL: "https://example.com/vor"},
			{FileName: "Договор подряда.ZIP", URL: "https://example.com/contract"},
		},
		SelectionNeeds{Positions: true, Delivery: true, Payment: true},
	)
	if len(selection.Selected) != 2 || selection.Selected[0].URL != "https://example.com/vor" {
		t.Fatalf("work quantity statement was not selected: %#v", selection)
	}
}

func TestSelectsQuestionnaireAndCommercialProposalForm(t *testing.T) {
	selection := SelectAttachments(
		[]Attachment{
			{FileName: "Опросный лист КНС.pdf", URL: "https://example.com/questionnaire"},
			{FileName: "Форма подачи КП, СМ-3414.xlsx", URL: "https://example.com/offer"},
			{FileName: "Документация закупочная Формы отгрузочных документов.rar", URL: "https://example.com/archive"},
		},
		SelectionNeeds{Positions: true, Prices: true},
	)
	if len(selection.Selected) != 2 || selection.Selected[0].URL != "https://example.com/questionnaire" || selection.Selected[1].URL != "https://example.com/offer" {
		t.Fatalf("questionnaire or commercial proposal form was not selected: %#v", selection)
	}
}
