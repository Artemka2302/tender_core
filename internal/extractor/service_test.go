package extractor

import (
	"context"
	"strings"
	"testing"

	"tender-core/internal/domain"
)

func TestExtractsPlainText(t *testing.T) {
	text := `
Начальная максимальная цена контракта: 142 875 рублей
Фанера ФСФ березовая 2440х1220х15 мм — 25 листов, цена за единицу 2 635 рублей.
Саморезы 51х3,5 мм — 10 упаковок.
Место поставки: г. Саратов, ул. Рабочая, д. 116
Срок поставки: в течение 10 рабочих дней
Условия оплаты: в течение 7 рабочих дней после приёмки
`

	result := New().Extract(context.Background(), "396-018", text)

	if len(result.Positions) != 2 {
		t.Fatalf("expected 2 positions, got %d: %#v", len(result.Positions), result.Positions)
	}
	if result.Positions[0].Category != "plywood" || result.Positions[0].Quantity != 25 || result.Positions[0].Unit != "sheet" {
		t.Fatalf("unexpected plywood position: %#v", result.Positions[0])
	}
	if result.Positions[0].UnitPrice == nil || *result.Positions[0].UnitPrice != 2635 {
		t.Fatalf("unexpected unit price: %#v", result.Positions[0].UnitPrice)
	}
	if result.CustomerBudget == nil || result.CustomerBudget.Amount != 142875 {
		t.Fatalf("unexpected budget: %#v", result.CustomerBudget)
	}
	if result.DeliveryAddress == nil || result.DeliveryAddress.Value != "г. Саратов, ул. Рабочая, д. 116" {
		t.Fatalf("unexpected address: %#v", result.DeliveryAddress)
	}
}

func TestEmptyPaymentLabelDoesNotConsumeDeliveryTerm(t *testing.T) {
	text := `
Условия оплаты:
Срок поставки: Насосное оборудование — до 28 рабочих недель.
`

	result := New().Extract(context.Background(), "", text)
	if result.PaymentTerms != nil {
		t.Fatalf("empty payment label consumed the next field: %#v", result.PaymentTerms)
	}
	if result.DeliveryTerm == nil || result.DeliveryTerm.Value != "Насосное оборудование — до 28 рабочих недель." {
		t.Fatalf("delivery term was not extracted: %#v", result.DeliveryTerm)
	}
}

func TestServiceNumberColumnIsNotACharacteristic(t *testing.T) {
	text := `
| № п/п | Наименование материала | Ед. изм. | Количество |
|---|---|---|---:|
| 1 | Фанера ФК | лист | 10 |
`

	result := New().Extract(context.Background(), "", text)
	if len(result.Positions) != 1 {
		t.Fatalf("position was not extracted: %#v", result.Positions)
	}
	if len(result.Positions[0].Characteristics) != 0 {
		t.Fatalf("service number leaked into characteristics: %#v", result.Positions[0].Characteristics)
	}
}

func TestExtractsSpecificationWithBrokenUnitHeader(t *testing.T) {
	text := `
| Позиция | Наименование и техническая характеристика | Тип, марка | Ед. изме- ре- ния | Кол-во |
|---|---|---|---|---:|
| 4.1 | Канализационная насосная установка | WILO Native RLS 3 | шт. | 2 |
| 4.3 | Канализационная насосная станция DOLIUM.КНС.ПП.23-60 | Q=23 м3/ч, Н=60 м | компл. | 1 |
`

	result := New().ExtractDocuments(context.Background(), "", []domain.SourceDocument{{
		Filename: "Опросный лист КНС.pdf", Category: "unknown", Text: text,
	}})
	if len(result.Positions) != 2 {
		t.Fatalf("questionnaire positions were not extracted: %#v", result.Positions)
	}
	if result.Positions[0].Name != "Канализационная насосная установка" || result.Positions[0].Quantity != 2 || result.Positions[0].Unit != "piece" {
		t.Fatalf("first questionnaire row is incomplete: %#v", result.Positions[0])
	}
	if len(result.Positions[0].Characteristics) != 1 || result.Positions[0].Characteristics[0].Name != "Тип, марка" {
		t.Fatalf("questionnaire characteristics were not preserved: %#v", result.Positions[0].Characteristics)
	}
}

func TestExtractsTotalPriceWhenSetUnitIsAbbreviated(t *testing.T) {
	text := `
| № п/п | Наименование | Кол-во | Сумма, руб. с НДС |
|---|---|---|---:|
| 1 | Канализационная насосная станция | 1 комп. | 5 892 314,26 |
`

	result := New().ExtractDocuments(context.Background(), "", []domain.SourceDocument{{
		Filename: "Опросный лист КП.pdf", Category: "application_form", Text: text,
	}})
	if len(result.Positions) != 1 || result.Positions[0].Quantity != 1 || result.Positions[0].Unit != "set" || result.Positions[0].TotalPrice == nil || *result.Positions[0].TotalPrice != 5892314.26 {
		t.Fatalf("commercial offer row is incomplete: %#v", result.Positions)
	}
}

func TestLongProductDescriptionMayContainQuantityCharacteristic(t *testing.T) {
	text := `
| Наименование | Кол-во | Сумма |
|---|---|---:|
| Канализационная насосная станция, количество насосных агрегатов в системе 2 шт. | 1 комп. | 5 892 314,26 |
`

	result := New().ExtractDocuments(context.Background(), "", []domain.SourceDocument{{
		Filename: "Опросный лист КП.pdf", Category: "application_form", Text: text,
	}})
	if len(result.Positions) != 1 || result.Positions[0].TotalPrice == nil {
		t.Fatalf("valid long product description was rejected: %#v", result.Positions)
	}
}

func TestExtractsFactFromColumnBelowMultiLevelHeader(t *testing.T) {
	text := `
| № п/п | Наименование МТР | Ед. изм. | Кол-во | Базис поставки | Место поставки | Условия оплаты | Длительность поставки, календарных дней | Цена за единицу |
|---|---|---|---|---|---|---|---|---|
| 1 | Насосная станция | шт | 1 | DDP | АО «АТФ» | Факт 100% в течение 60 календарных дней (с даты ППС) | 140 | |
`

	result := New().ExtractDocuments(context.Background(), "", []domain.SourceDocument{{
		Filename: "Формат оферты.xlsx", Category: "application_form", Text: text,
	}})
	if result.PaymentTerms == nil || result.PaymentTerms.Value != "Факт 100% в течение 60 календарных дней (с даты ППС)" {
		t.Fatalf("payment terms were not read from the data row: %#v", result.PaymentTerms)
	}
}

func TestExtractsMarkdownTable(t *testing.T) {
	text := `
| № | Наименование материала | Ед. изм. | Количество | Цена за ед. | Сумма |
|---|---|---|---:|---:|---:|
| 1 | Фанера ФК 1525х1525х10 мм | лист | 50 | 1160 | 58000 |
| 2 | Брус сухой строганый | шт. | 200 | 372 | 74400 |
`

	result := New().Extract(context.Background(), "", text)

	if len(result.Positions) != 2 {
		t.Fatalf("expected 2 positions, got %d: %#v", len(result.Positions), result.Positions)
	}
	if result.Positions[0].Name != "Фанера ФК 1525х1525х10 мм" || result.Positions[0].TotalPrice == nil || *result.Positions[0].TotalPrice != 58000 {
		t.Fatalf("unexpected first position: %#v", result.Positions[0])
	}
	if result.Positions[1].Category != "timber" || result.Positions[1].Quantity != 200 {
		t.Fatalf("unexpected second position: %#v", result.Positions[1])
	}
}

func TestDeduplicatesRepeatedPosition(t *testing.T) {
	text := "Фанера ФК — 10 листов\nФанера ФК — 10 листов"
	result := New().Extract(context.Background(), "", text)
	if len(result.Positions) != 1 {
		t.Fatalf("expected one position, got %#v", result.Positions)
	}
}

func TestExtractDocumentsUsesOnlyProductTables(t *testing.T) {
	documents := []domain.SourceDocument{
		{
			Filename: "Техническое задание.docx",
			Category: "technical_specification",
			Text: `
| Наименование показателя | Значение показателя | Единица измерения |
|---|---|---|
| Толщина | 18 | мм |

| № | Наименование материала | Единица измерения | Количество |
|---|---|---|---|
| 1 | Фанера ФСФ 2440x1220x18 мм | лист | 25 |
`,
		},
		{
			Filename: "Проект договора.docx",
			Category: "contract",
			Text: `
| Наименование товара | Единица измерения | Количество |
|---|---|---|
| Телефон заказчика | шт. | 1 |
`,
		},
	}

	result := New().ExtractDocuments(context.Background(), "T-1", documents)
	if len(result.Positions) != 1 || result.Positions[0].Name != "Фанера ФСФ 2440x1220x18 мм" {
		t.Fatalf("unexpected strict positions: %#v", result.Positions)
	}
	if len(result.DocumentsUsed) != 1 || result.DocumentsUsed[0] != "Техническое задание.docx" {
		t.Fatalf("unexpected used documents: %#v", result.DocumentsUsed)
	}
}

func TestExtractsFilledSpecificationTableFromContractDocument(t *testing.T) {
	result := New().ExtractDocuments(context.Background(), "", []domain.SourceDocument{{
		Filename: "Документация 625.DOC",
		Category: "contract",
		Text: `
| № п/п | Наименование | Характеристика | Гост | Ед. изм. | Кол-во | Начальная цена с НДС, руб. | Начальная сумма с НДС, руб. |
|---|---|---|---|---|---:|---:|---:|
| 1 | фанера береза | 0531044012 ФСФ 12х1525х1525 сорт 2/3, Е0,5, Ш2 | ГОСТ3916.1-2018 | лист | 3630 | 1869,00 | 6784470,00 |
`,
	}})

	if len(result.Positions) != 1 {
		t.Fatalf("filled contract specification was not extracted: %#v", result.Positions)
	}
	position := result.Positions[0]
	if position.Name != "фанера береза" || position.Quantity != 3630 || position.Unit != "sheet" || position.UnitPrice == nil || *position.UnitPrice != 1869 || position.TotalPrice == nil || *position.TotalPrice != 6784470 || len(position.Characteristics) != 2 {
		t.Fatalf("contract specification is incomplete: %#v", position)
	}
}

func TestExtractsRowsFromWorkQuantityStatementWithSpreadsheetColumns(t *testing.T) {
	text := `
| Строка | A | B | C | D | E | F | G | H | I | J | K | L | M | N | O |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 5 | № п/п | КВР | Работа /Материал | Наименование работ | Производитель | Ед. изм. | Норма расхода/отхода материала | Кол-во всего | Цена за ед., работа, руб. без НДС | Цена ед. материал, руб. без НДС | Цена ед. изм., руб. без НДС | Стоимость работа, руб. без НДС | Стоимость материал, руб. без НДС | Стоимость всего, руб. без НДС | Примечание |
| 8 | 1 | 301.1 | Р | Разработка грунта с погрузкой и вывозом | | м3 | | 72000 | 0 | | 0 | 0 | | 0 | |
| 9 | 2 | 301.1 | Р | Планировка грунта | | м3 | | 200000 | 0 | | 0 | 0 | | 0 | |
`
	result := New().ExtractDocuments(context.Background(), "", []domain.SourceDocument{{
		Filename: "0001-ВОР Склад Ростов.xlsx",
		Category: "unknown",
		Text:     text,
	}})
	if len(result.Positions) != 2 {
		t.Fatalf("expected two work rows, got %#v", result.Positions)
	}
	if result.Positions[0].Quantity != 72000 || result.Positions[0].Unit != "cubic_meter" {
		t.Fatalf("unexpected first work row: %#v", result.Positions[0])
	}
}

func TestPriceCalculationPrefersAverageAndFinalCostColumns(t *testing.T) {
	text := `
| Строка | Наименование | Описание | Ед. изм. | цена БОЛЬШЕ чем НМЦК | цена 1 | цена 2 | цена 3 | кол-во | средняя | стоимость |
|---|---|---|---|---|---|---|---|---|---|---|
| 2 | Перчатки мужские | Цвет белый | пара | нет | 505 | 525 | 550 | 4 | 526.67 | 2106.68 |
| 3 | Набор для творчества | Количество цветов 4 | набор | нет | 150 | 160 | 170 | 2 | 160 | 320 |
`
	result := New().ExtractDocuments(context.Background(), "", []domain.SourceDocument{{
		Filename: "0001-НМЦД.XLSX", Category: "price_calculation", Text: text,
	}})
	if len(result.Positions) != 2 || result.Positions[0].UnitPrice == nil || result.Positions[0].TotalPrice == nil {
		t.Fatalf("calculated prices were not extracted: %#v", result.Positions)
	}
	if *result.Positions[0].UnitPrice != 526.67 || *result.Positions[0].TotalPrice != 2106.68 {
		t.Fatalf("wrong price columns selected: %#v", result.Positions[0])
	}
	if result.Positions[1].Name != "Набор для творчества" || result.Positions[1].Unit != "set" {
		t.Fatalf("description text reset table parsing: %#v", result.Positions[1])
	}
}

func TestEstimateTableUsesTotalCostColumn(t *testing.T) {
	text := `
| №№ п/п | Шифр расценки и коды ресурсов | Наименование работ и затрат | Единица измерения | Кол-во единиц | Цена на ед. изм. руб. | Поправочные коэфф. | Коэфф. зимних удорожаний | Коэфф. пересчета | ВСЕГО затрат, руб. |
|---|---|---|---|---:|---:|---:|---:|---:|---:|
| 1 | 21.1-25-261 | Плиты для подвесных потолков | м2 | 2 | 1198.41 | 1 | 1 | 1 | 2396.82 |
| 2 | | Накладные расходы | | 1 | | | | | 500.00 |
`
	result := New().ExtractDocuments(context.Background(), "", []domain.SourceDocument{{
		Filename: "Смета.xlsx", Category: "price_calculation", Text: text,
	}})
	if len(result.Positions) != 1 || result.Positions[0].UnitPrice == nil || result.Positions[0].TotalPrice == nil {
		t.Fatalf("estimate prices were not extracted: %#v", result.Positions)
	}
	if *result.Positions[0].UnitPrice != 1198.41 || *result.Positions[0].TotalPrice != 2396.82 {
		t.Fatalf("wrong estimate price columns: %#v", result.Positions[0])
	}
}

func TestKeepsAsteriskInsideDimensions(t *testing.T) {
	result := New().ExtractDocuments(context.Background(), "", []domain.SourceDocument{{
		Filename: "Технические требования.docx",
		Category: "technical_specification",
		Text: `
| Наименование товара | Количество | Единица измерения | Размер |
|---|---|---|---|
| Верстак | 1 | штука | 1396*1965*496 мм |
`,
	}})
	if len(result.Positions) != 1 || len(result.Positions[0].Characteristics) != 1 || result.Positions[0].Characteristics[0].Value != "1396*1965*496 мм" {
		t.Fatalf("dimension separators were damaged: %#v", result.Positions)
	}
}

func TestExtractsCharacteristicsFromNumberedPositionDocument(t *testing.T) {
	result := New().ExtractDocuments(context.Background(), "", []domain.SourceDocument{{
		Filename: "поз 7.pdf",
		Category: "technical_specification",
		Text: `
| 7. | Материал столешницы | Фанера влагостойкая |
| 8. | Толщина дерева столешницы | 24 мм |
| 9. | Габаритные размеры | 2000х870х700 мм |
`,
	}})

	if len(result.Positions) != 1 || result.Positions[0].DocumentPositionNumber != 7 || len(result.Positions[0].Characteristics) != 3 {
		t.Fatalf("standalone position specification was not extracted: %#v", result.Positions)
	}
}

func TestExtractDocumentsIgnoresStandards(t *testing.T) {
	result := New().ExtractDocuments(context.Background(), "", []domain.SourceDocument{{
		Filename: "Приказ Стандарт СКС.docx",
		Category: "technical_specification",
		Text:     "| Наименование материала | Количество |\n|---|---|\n| Кабель | 500 |",
	}})
	if len(result.Positions) != 0 || len(result.DocumentsUsed) != 0 {
		t.Fatalf("standard must be ignored: %#v", result)
	}
}

func TestExtractDocumentsRejectsContractParagraphAsPosition(t *testing.T) {
	result := New().ExtractDocuments(context.Background(), "", []domain.SourceDocument{{
		Filename: "Приложение № 1 Форма Спецификации.docx",
		Category: "unknown",
		Text: `
| № | Наименование товара | Количество |
|---|---|---|
| 22 | Поставщик предоставляет Покупателю данные об оперативной отгрузке Товара в соответствии с п. 4.4 Договора по следующей форме | 4.4 |
`,
	}})
	if len(result.Positions) != 0 {
		t.Fatalf("contract paragraph must not become a position: %#v", result.Positions)
	}
}

func TestExtractDocumentsRejectsUnrelatedDeliveryAndPaymentPhrases(t *testing.T) {
	result := New().ExtractDocuments(context.Background(), "", []domain.SourceDocument{{
		Filename: "Договор.docx",
		Category: "contract",
		Text: `
Для использования Альтернативной цены должны быть определены: Основной период поставки, Цена Товара.
Оплата производится Поставщиком путем перечисления денежных средств на расчетный счет Покупателя.
`,
	}})
	if result.DeliveryTerm != nil || result.PaymentTerms != nil || len(result.DocumentsUsed) != 0 {
		t.Fatalf("unrelated contract phrases must not become facts: %#v", result)
	}
}

func TestExtractDocumentsCollectsDirectLogisticsAndEconomicsFacts(t *testing.T) {
	result := New().ExtractDocuments(context.Background(), "", []domain.SourceDocument{{
		Filename: "Проект договора.docx",
		Category: "contract",
		Text: `
Место отгрузки: Московская область, г. Химки, Складская улица, 1
График поставки: двумя отдельными партиями по заявкам заказчика
Общий вес: 12 тонн
Тип транспорта: тентованный грузовой автомобиль
Количество рейсов: два отдельных рейса
Условия погрузки: силами и за счет поставщика
Условия разгрузки: силами и за счет поставщика
Манипулятор: требуется обязательно при разгрузке
Пропускной режим: требуется предварительное оформление пропуска
Время доставки: только в рабочие дни с 09:00 до 16:00
Отсрочка платежа: 30 календарных дней после приемки
Стоимость доставки: 50 000 рублей, включая НДС
Комиссия площадки: оплачивается победителем по тарифу площадки
Гарантийный срок: 12 месяцев со дня приемки товара
`,
	}})
	if result.ShippingAddress == nil || result.DeliverySchedule == nil || result.TotalWeight == nil || result.VehicleType == nil || result.TripCount == nil {
		t.Fatalf("logistics facts are missing: %#v", result)
	}
	if result.LoadingTerms == nil || result.UnloadingTerms == nil || result.Manipulator == nil || result.AccessRequirements == nil || result.TimeRestrictions == nil {
		t.Fatalf("delivery requirements are missing: %#v", result)
	}
	if result.PaymentDeferral == nil || result.LogisticsCost == nil || result.PlatformCommission == nil || result.WarrantyTerms == nil {
		t.Fatalf("economics facts are missing: %#v", result)
	}
}

func TestExtractDocumentsProcessesMixedNoticeSections(t *testing.T) {
	result := New().ExtractDocuments(context.Background(), "32616653362", []domain.SourceDocument{{
		Filename: "Извещение мебель.docx",
		Category: "notice",
		Text: `
### ИЗВЕЩЕНИЕ
Общие сведения о проведении закупки.

#### Приложение № 4 к Информационной карте
**ТЕХНИЧЕСКОЕ ЗАДАНИЕ**
| № п/п | Наименование товара/ образец | Функциональные, технические и качественные характеристики товара | Ед. изм. | Кол-во |
|---|---|---|---|---:|
| 1 | Стол ученический «Архимед» или эквивалент <!-- image --> | Тип стола: Прямой; Материал столешницы: ЛДСП не менее 16 мм; Размеры: 1200*500*700 мм | шт. | 24 |
| 2 | Шкаф А-310 или эквивалент | ЛДСП не менее 16 мм; размеры 800*450*2000 мм | шт. | 3 |
| 3 | Стул ученический «Архимед» или эквивалент | Фанера не менее 8 мм; ГОСТ 11016-2024 | шт. | 72 |

#### Приложение № 5 к Информационной карте
**ПРОЕКТ Договора**
2. **Цена Договора, порядок и срок оплаты**
- 2.3. В цену Договора включаются расходы на перевозку товара, разгрузку, сборку и страхование.
- 2.5. Расчёт за фактически поставленный товар производится Заказчиком в течение 7 рабочих дней после подписания УПД. Авансовый платёж не предусмотрен.
3. **Место, порядок и срок поставки товара**
- 3.1. Срок поставки товара: в течение 30 дней с даты заключения Договора.
- 3.4. Поставка включает в себя разгрузку и подъём средствами и силами Поставщика.
- 3.9. При поставке предоставляются документы, подтверждающие его качество и безопасность.
`,
	}})

	if len(result.Positions) != 3 {
		t.Fatalf("mixed notice specification was not extracted: %#v", result.Positions)
	}
	if result.Positions[0].Name != "Стол ученический «Архимед» или эквивалент" || result.Positions[0].Quantity != 24 || result.Positions[0].Unit != "piece" || len(result.Positions[0].Characteristics) != 3 {
		t.Fatalf("mixed notice first position is incomplete: %#v", result.Positions[0])
	}
	if result.DeliveryTerm == nil || result.DeliveryTerm.Value != "в течение 30 дней с даты заключения Договора." {
		t.Fatalf("mixed notice delivery term is missing: %#v", result.DeliveryTerm)
	}
	if result.PaymentTerms == nil || !strings.Contains(result.PaymentTerms.Value, "в течение 7 рабочих дней") || !strings.Contains(result.PaymentTerms.Value, "Авансовый платёж не предусмотрен") {
		t.Fatalf("mixed notice payment terms are missing: %#v", result.PaymentTerms)
	}
	if result.UnloadingTerms == nil || result.TransportTerms == nil || result.QualityDocuments == nil {
		t.Fatalf("mixed notice logistics facts are missing: %#v", result)
	}
	if result.LogisticsCost == nil || result.UnloadingCost == nil || result.InsuranceCost == nil {
		t.Fatalf("included contract costs are missing: %#v", result)
	}
	if len(result.DocumentsUsed) != 1 || result.DocumentsUsed[0] != "Извещение мебель.docx" {
		t.Fatalf("used mixed document is not reported: %#v", result.DocumentsUsed)
	}
}

func TestExtractDocumentsKeepsSpecificationColumns(t *testing.T) {
	result := New().ExtractDocuments(context.Background(), "", []domain.SourceDocument{{
		Filename: "Техническое задание.docx",
		Category: "technical_specification",
		Text: `
| № | Наименование материала | Единица измерения | Количество | Сорт | Толщина | ГОСТ | Масса единицы | Тип упаковки |
|---|---|---|---:|---|---|---|---|---|
| 1 | Фанера ФСФ | лист | 25 | 2/2 | 18 мм | ГОСТ 3916.1-2018 | 32 кг | паллета |
`,
	}})
	if len(result.Positions) != 1 {
		t.Fatalf("position is missing: %#v", result.Positions)
	}
	if len(result.Positions[0].Characteristics) != 5 {
		t.Fatalf("specification columns were lost: %#v", result.Positions[0].Characteristics)
	}
}

func TestExtractDocumentsAggregatesVerticalSpecificationRows(t *testing.T) {
	result := New().ExtractDocuments(context.Background(), "", []domain.SourceDocument{{
		Filename: "Описание объекта закупки.DOC",
		Category: "technical_specification",
		Text: `
| № п/п | Наименование товара ОКПД2 | Товарный знак | Показатель товара | Ед. изм. показателя | Значения показателя | Цена за ед., руб. | Сумма, руб. |
|---|---|---|---|---|---|---|---|
| 6 | Порог 25.11.23.120 | | Длина | мм | 900 | 260,00 | 7800,00 |
| 6 | Порог 25.11.23.120 | | Ширина | мм | 37 | 260,00 | 7800,00 |
| 6 | Порог 25.11.23.120 | | Количество | шт | 30 | 260,00 | 7800,00 |
| 7 | Порог 25.11.23.120 | | Длина | мм | 1800 | 519,00 | 10380,00 |
| 7 | Порог 25.11.23.120 | | Количество | шт | 20 | 519,00 | 10380,00 |
| 13 | Фанера <!-- image --> 16.21.12.110 | | Размеры (длина х ширина) | мм | 1525 х 1525 | 766,00 | 7660,00 |
| 13 | Фанера 16.21.12.110 | | Сорт древесины | | Береза | 766,00 | 7660,00 |
| 13 | Фанера 16.21.12.110 | | Толщина | мм | 4 | 766,00 | 7660,00 |
| 13 | Фанера 16.21.12.110 | | Сорт | | 2/4 | 766,00 | 7660,00 |
| 13 | Фанера 16.21.12.110 | | Количество | шт | 10 | 766,00 | 7660,00 |
`,
	}})

	if len(result.Positions) != 3 {
		t.Fatalf("vertical rows were not grouped into three products: %#v", result.Positions)
	}
	firstThreshold := result.Positions[0]
	secondThreshold := result.Positions[1]
	plywood := result.Positions[2]
	if firstThreshold.Name != "Порог" || firstThreshold.DocumentPositionNumber != 6 || firstThreshold.Quantity != 30 || firstThreshold.UnitPrice == nil || *firstThreshold.UnitPrice != 260 || len(firstThreshold.Characteristics) != 2 {
		t.Fatalf("first threshold is incomplete: %#v", firstThreshold)
	}
	if secondThreshold.Name != "Порог" || secondThreshold.DocumentPositionNumber != 7 || secondThreshold.Quantity != 20 || secondThreshold.UnitPrice == nil || *secondThreshold.UnitPrice != 519 {
		t.Fatalf("second threshold is incomplete: %#v", secondThreshold)
	}
	if plywood.Name != "Фанера" || plywood.DocumentPositionNumber != 13 || plywood.Quantity != 10 || plywood.Unit != "piece" || len(plywood.Characteristics) != 4 {
		t.Fatalf("plywood specification is incomplete: %#v", plywood)
	}
}

func TestExtractDocumentsCleansContractFactsAndCollectsDirectRequirements(t *testing.T) {
	result := New().ExtractDocuments(context.Background(), "", []domain.SourceDocument{
		{
			Filename: "Проект контракта.DOC",
			Category: "contract",
			Text: `
**1.3. Срок поставки Товара: в течение 5 рабочих дней.**
Гарантийные обязательства:
- 7.1. Качество Товара должно соответствовать техническим данным изготовителя.
`,
		},
		{
			Filename: "Описание объекта закупки.DOC",
			Category: "technical_specification",
			Text: `
- Товары в позициях 4 и 5 должны быть произведены не ранее сентября 2026 года;
- Поставка осуществляется транспортом Поставщика;
- На все материалы должны быть предоставлены документы, подтверждающие качество материалов (сертификаты соответствия, качества, паспорта и т.д.);
- Все виды погрузочно-разгрузочных работ осуществляются Поставщиком;
- Товар должен быть поставлен в полном объеме единоразово;
- Поставка товара осуществляется в рабочие дни в период с 9:00 часов до 16:00 часов.
`,
		},
	})

	if result.DeliveryTerm == nil || result.DeliveryTerm.Value != "в течение 5 рабочих дней." {
		t.Fatalf("delivery term was not cleaned: %#v", result.DeliveryTerm)
	}
	if result.WarrantyTerms == nil || result.WarrantyTerms.Value != "Качество Товара должно соответствовать техническим данным изготовителя." {
		t.Fatalf("warranty was not cleaned: %#v", result.WarrantyTerms)
	}
	if result.TransportTerms == nil || result.LoadingTerms == nil || result.UnloadingTerms == nil || result.DeliverySchedule == nil || result.TimeRestrictions == nil {
		t.Fatalf("logistics requirements are missing: %#v", result)
	}
	if result.LoadingTerms.Value != "Все виды погрузочно-разгрузочных работ осуществляются Поставщиком" || result.UnloadingTerms.Value != result.LoadingTerms.Value {
		t.Fatalf("direct handling obligation was not preferred: %#v %#v", result.LoadingTerms, result.UnloadingTerms)
	}
	if result.QualityDocuments == nil || result.ProductionRequirements == nil {
		t.Fatalf("lot requirements are missing: %#v", result)
	}
}

func TestRejectsHeadersFragmentsAndSafetyRulesAsBusinessFacts(t *testing.T) {
	result := New().ExtractDocuments(context.Background(), "", []domain.SourceDocument{{
		Filename: "Договор подряда.docx",
		Category: "contract",
		Text: `
Условия оплаты:
и сверки расчетов.
Срок поставки:
1. Предмет закупки: Комплект мебели в помещение 212 титул 160
| Размер штрафа, руб. | |
Правилами по охране труда при погрузочно-разгрузочных работах и размещении грузов, утвержденными приказом Министерства труда.
Упаковка должна обеспечивать сохранность товара при обычных погрузочно-разгрузочных работах.
`,
	}})

	if result.PaymentTerms != nil || result.DeliveryTerm != nil || result.Penalties != nil || result.LoadingTerms != nil || result.UnloadingTerms != nil {
		t.Fatalf("invalid fragments became business facts: %#v", result)
	}
}

func TestJoinsWrappedPaymentCondition(t *testing.T) {
	result := New().ExtractDocuments(context.Background(), "", []domain.SourceDocument{{
		Filename: "Договор.docx",
		Category: "contract",
		Text: `
## Условия оплаты:

Оплата по факту в течение 70 календарных дней, но не ранее, чем через 45 календарных дней после исполнения обязательств по оказанию услуг и получения

«Заказчиком» первичных документов.
`,
	}})

	if result.PaymentTerms == nil || result.PaymentTerms.Value != "Оплата по факту в течение 70 календарных дней, но не ранее, чем через 45 календарных дней после исполнения обязательств по оказанию услуг и получения «Заказчиком» первичных документов." {
		t.Fatalf("wrapped payment condition was not restored: %#v", result.PaymentTerms)
	}
}

func TestNormalizesShortPackageAndConditionalUnits(t *testing.T) {
	if got := normalizeUnit("упак"); got != "package" {
		t.Fatalf("package abbreviation was not normalized: %q", got)
	}
	if got := normalizeUnit("усл. ед"); got != "unit" {
		t.Fatalf("conditional unit abbreviation was not normalized: %q", got)
	}
}

func TestExtractsDeliveryAddressFromPriceInclusionClause(t *testing.T) {
	result := New().ExtractDocuments(context.Background(), "", []domain.SourceDocument{{
		Filename: "Документация 625.DOC",
		Category: "contract",
		Text:     "Цена договора включает стоимость доставки до склада Покупателя за счет Поставщика по адресу: Свердловская обл., г. Каменск-Уральский, ул. Рябова, 8",
	}})

	if result.DeliveryAddress == nil || result.DeliveryAddress.Value != "Свердловская обл., г. Каменск-Уральский, ул. Рябова, 8" {
		t.Fatalf("delivery address was not extracted: %#v", result.DeliveryAddress)
	}
}

func TestPrefersConcreteWarehouseAddressOverContractReference(t *testing.T) {
	text := `
Поставка Товара осуществляется силами и за счет Поставщика по адресу местонахождения склада Покупателя: Липецкая обл., г. Лебедянь, ул. Машиностроителей, д. 1.
Все виды разгрузочных работ на складе Покупателя, включая работы с применением грузоподъемных средств, осуществляются Покупателем за свой счет собственными техническими средствами.
Претензия направляется по адресу: указанному в Договоре. Срок рассмотрения претензии составляет 5 дней.
Гарантийные обязательства на товар в соответствии со Спецификацией.
`
	lines := logicalLines(text)
	if direct := extractDeliveryAddress(lines); direct == nil {
		t.Fatalf("address helper returned nil for lines: %#v", lines)
	}
	result := New().ExtractDocuments(context.Background(), "", []domain.SourceDocument{{
		Filename: "Проект договора.docx",
		Category: "contract",
		Text:     text,
	}})

	if result.DeliveryAddress == nil || result.DeliveryAddress.Value != "Липецкая обл., г. Лебедянь, ул. Машиностроителей, д. 1." {
		t.Fatalf("concrete warehouse address was not selected: %#v", result.DeliveryAddress)
	}
	if result.WarrantyTerms != nil {
		t.Fatalf("generic specification reference became a warranty term: %#v", result.WarrantyTerms)
	}
	if result.UnloadingTerms == nil || !strings.Contains(result.UnloadingTerms.Value, "осуществляются Покупателем") {
		t.Fatalf("direct unloading obligation was not extracted: %#v", result.UnloadingTerms)
	}
}

func TestExtractsConcreteWarrantyPaymentAndDeliveryTerms(t *testing.T) {
	result := New().ExtractDocuments(context.Background(), "", []domain.SourceDocument{{
		Filename: "Проект договора.docx",
		Category: "contract",
		Text: `
Гарантийные обязательства Поставщика: не менее 3 лет с момента поставки или 200 000 км пробега, что наступит раньше.
Требования к безопасности Товара: Поставщик гарантирует безопасность Товара для жизни и здоровья.
Поставка Товара осуществляется в следующие сроки: не более 90 дней с даты подписания договора поставки.
Оплата за поставленный и принятый Товар осуществляется Покупателем путем перечисления денежных средств в течение 90 дней со дня подписания товарно-сопроводительных документов.
`,
	}})

	if result.WarrantyTerms == nil || result.WarrantyTerms.Value != "не менее 3 лет с момента поставки или 200 000 км пробега, что наступит раньше." {
		t.Fatalf("concrete warranty was not extracted: %#v", result.WarrantyTerms)
	}
	if result.DeliveryTerm == nil || result.DeliveryTerm.Value != "не более 90 дней с даты подписания договора поставки." {
		t.Fatalf("delivery term was not extracted: %#v", result.DeliveryTerm)
	}
	if result.PaymentTerms == nil || !strings.Contains(result.PaymentTerms.Value, "в течение 90 дней") {
		t.Fatalf("payment term was not extracted: %#v", result.PaymentTerms)
	}
}

func TestRejectsFormulaOnlyPenaltyClause(t *testing.T) {
	result := New().ExtractDocuments(context.Background(), "", []domain.SourceDocument{{
		Filename: "Проект контракта.docx",
		Category: "contract",
		Text:     "Размер штрафа устанавливается контрактом, в том числе рассчитывается как процент от цены контракта в соответствии с Постановлением Правительства РФ № 1042.",
	}})
	if result.Penalties != nil {
		t.Fatalf("formula-only legal clause became a concrete penalty: %#v", result.Penalties)
	}
}
