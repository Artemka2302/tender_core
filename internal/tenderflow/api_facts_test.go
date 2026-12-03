package tenderflow

import (
	"encoding/json"
	"strings"
	"testing"

	"tender-core/internal/domain"
)

func TestExtractsStructuredAPIFacts(t *testing.T) {
	var card map[string]any
	if err := json.Unmarshal([]byte(`{
      "Lots":[{
        "JointObjects":[{"Name":"Фанера ФК 1525x1525x12 мм","Quantity":40,"Okei":"лист","ItemPrice":1160,"PositionPrice":46400}],
        "Customers":[{
          "CustomerRequirements":{"DeliveryPlaces":["г. Москва, ул. Складская, д. 1"]},
          "Objects":[{"Name":"Саморезы","Quantity":5,"Okei":"упаковка"}]
        }]
      }]
    }`), &card); err != nil {
		t.Fatal(err)
	}

	positions := extractAPIPositions(card)
	if len(positions) != 2 || positions[0].Category != "plywood" || positions[0].Unit != "sheet" || positions[0].UnitPrice == nil || positions[0].LotNumber != 1 {
		t.Fatalf("unexpected API positions: %#v", positions)
	}
	address := extractAPIDeliveryAddress(card)
	if address == nil || address.Value != "г. Москва, ул. Складская, д. 1" {
		t.Fatalf("unexpected delivery address: %#v", address)
	}
}

func TestKeepsRepeatedAPIPositions(t *testing.T) {
	var card map[string]any
	if err := json.Unmarshal([]byte(`{
      "Lots":[{"Customers":[{"Objects":[
        {"Name":"Тиски слесарные 140мм","Quantity":1,"Okei":"шт"},
        {"Name":"Тиски слесарные 140мм","Quantity":1,"Okei":"шт"},
        {"Name":"Верстак с тисками","Quantity":1,"Okei":"компл"},
        {"Name":"Верстак с тисками","Quantity":1,"Okei":"компл"}
      ]}]}]
    }`), &card); err != nil {
		t.Fatal(err)
	}

	positions := extractAPIPositions(card)
	view := buildTenderView(card, PurchaseSummary{ID: "T-duplicates", Title: "Инструменты"})

	if len(positions) != 4 || len(view.Lots[0].Materials) != 4 {
		t.Fatalf("official API positions were silently removed: positions=%#v materials=%#v", positions, view.Lots[0].Materials)
	}
}

func TestUsesOKPDNameWhenAPIObjectNameIsMissing(t *testing.T) {
	var card map[string]any
	if err := json.Unmarshal([]byte(`{
      "Lots":[{"Customers":[{"Objects":[{
        "Okpd2s":[{"Code":"29.10.41.111","Name":"Автомобили грузовые с дизельным двигателем"}],
        "Quantity":1,"Okei":"Штука"
      }]}]}]
    }`), &card); err != nil {
		t.Fatal(err)
	}
	view := buildTenderView(card, PurchaseSummary{ID: "T-car", Title: "Поставка автомобиля"})
	materials := view.Lots[0].Materials
	if len(materials) != 1 || materials[0].Name != "Автомобили грузовые с дизельным двигателем" || materials[0].Quantity == nil || materials[0].Quantity.Unit != "piece" {
		t.Fatalf("unnamed API object was lost: %#v", materials)
	}
	if materials[0].Specification == nil || len(materials[0].Specification.Characteristics) != 1 || materials[0].Specification.Characteristics[0].Name != "ОКПД2" {
		t.Fatalf("OKPD classification was lost: %#v", materials[0].Specification)
	}
}

func TestExactDocumentItemEnrichesGenericOKPDMaterial(t *testing.T) {
	view := TenderView{Lots: []LotView{{
		Number: 1,
		Name:   "Автомобиль",
		Materials: []MaterialView{{
			Name: "Автомобили грузовые с дизельным двигателем", Category: "other",
			Quantity: &QuantityView{Value: 1, Unit: "piece"}, classificationDerived: true,
			Specification: &MaterialSpecificationView{Characteristics: []CharacteristicView{{
				Name: "ОКПД2", Values: []CharacteristicValueView{{Value: "29.10.41.111"}},
			}}},
		}},
	}}}
	total := 3914666.67
	mergeDocumentPosition(&view, domain.Position{
		Name: "Автомобиль Газель Некст на базе А21R22", Category: "other", Quantity: 1, Unit: "piece", TotalPrice: &total,
		Characteristics: []domain.PositionCharacteristic{
			{Name: "Поставщик (Исполнитель, Подрядчик) №1", Value: "4188000"},
			{Name: "Начальное (максимальное) значение цены единицы товара, руб.", Value: "3914666.67"},
		},
	})
	materials := view.Lots[0].Materials
	if len(materials) != 1 || materials[0].Name != "Автомобиль Газель Некст на базе А21R22" || materials[0].PublishedPrice == nil || materials[0].PublishedPrice.TotalPrice == nil {
		t.Fatalf("generic API position and exact document item were not merged: %#v", materials)
	}
	if materials[0].PublishedPrice.Supplier != "" || len(materials[0].Specification.Characteristics) != 1 {
		t.Fatalf("price calculation columns leaked into business fields: %#v", materials[0])
	}
}

func TestMergePositionsKeepsRepeatedDocumentRows(t *testing.T) {
	first := domain.Position{Name: "Фанера ФК", Quantity: 10, Unit: "sheet", Source: "строка 5"}
	second := domain.Position{Name: "Фанера ФК", Quantity: 10, Unit: "sheet", Source: "строка 6"}
	merged := mergePositions(nil, []domain.Position{first, second})
	if len(merged) != 2 {
		t.Fatalf("repeated document rows were removed: %#v", merged)
	}
}

func TestPricedCommercialOfferEnrichesUniqueDocumentMaterial(t *testing.T) {
	view := TenderView{Lots: []LotView{{Number: 1, Name: "КНС", Materials: []MaterialView{{
		Name:     "Канализационная насосная станция DOLIUM.КНС.ПП.23-60 с двумя насосами Q=23 м3/ч Н=60 м",
		Quantity: &QuantityView{Value: 1, Unit: "set"}, documentDerived: true,
	}}}}}
	total := 5892314.26
	mergeDocumentPosition(&view, domain.Position{
		Name:     "Канализационная насосная станция DOLIUM.КНС.ПП.23-60 в составе насосов Q=23 м3/ч Н=60 м, количество насосных агрегатов 2",
		Quantity: 1, Unit: "set", TotalPrice: &total, Source: "Коммерческое предложение.pdf",
	})
	materials := view.Lots[0].Materials
	if len(materials) != 1 || materials[0].PublishedPrice == nil || materials[0].PublishedPrice.TotalPrice == nil || *materials[0].PublishedPrice.TotalPrice != total {
		t.Fatalf("commercial price was not attached to the unique document item: %#v", materials)
	}
}

func TestBuildTenderViewWithLotsMaterialsAndLogistics(t *testing.T) {
	var card map[string]any
	if err := json.Unmarshal([]byte(`{
      "Id":"T-1","Title":"Поставка материалов","Link":"https://example.com/t-1",
      "InitialSum":{"Price":500000,"Currency":"RUB"},
      "Lots":[{
        "Title":"Фанера","Price":{"Amount":120000,"CurrencyCode":"RUB","Nds":"20%"},
        "Customers":[{
          "Organization":{"Name":"Заказчик"},
          "StartContractDate":"2026-12-10","EndContractDate":"2027-01-20",
          "CustomerRequirements":{
            "DeliveryPlaces":["г. Москва"],"AdvancePayment":10,
            "ApplicationGuarantee":5000,"ContractGuarantee":{"Part":5},
            "SupportContractRequirement":"Казначейское сопровождение"
          },
          "Objects":[{
            "Name":"Фанера ФСФ 2440x1220x18 мм","Quantity":25,"Okei":"лист","ItemPrice":2300,
            "Characteristics":[
              {"Name":"Толщина","Values":[{"Value":"18","Okei":"мм"}]},
              {"Name":"Масса единицы","Values":[{"Value":"32","Okei":"кг"}]},
              {"Name":"Тип упаковки","Values":[{"Value":"паллета"}]},
              {"Name":"Количество на паллете","Values":[{"Value":"40","Okei":"лист"}]}
            ]
          }]
        }]
      },{
        "Title":"Крепёж","JointObjects":[{"Name":"Саморезы 5x50 мм","Quantity":100,"Okei":"штука"}]
      }]
    }`), &card); err != nil {
		t.Fatal(err)
	}
	purchase := summarizePurchase("T-1", card, 0)
	view := buildTenderView(card, purchase)
	if len(view.Lots) != 2 || view.Lots[0].Name != "Фанера" || len(view.Lots[0].Materials) != 1 {
		t.Fatalf("unexpected lots: %#v", view.Lots)
	}
	material := view.Lots[0].Materials[0]
	if material.Specification == nil || len(material.Specification.Dimensions) == 0 || len(material.Specification.Characteristics) != 4 || material.PublishedPrice == nil || material.PublishedPrice.UnitPrice == nil {
		t.Fatalf("material details are missing: %#v", material)
	}
	if material.Physical == nil || material.Physical.WeightPerUnit == nil || material.Packaging == nil || material.Packaging.UnitsPerPallet == "" {
		t.Fatalf("physical or packaging data are missing: %#v", material)
	}
	logistics := view.Lots[0].Logistics
	if logistics == nil || len(logistics.DeliveryPoints) != 1 || logistics.DeliveryPoints[0].Address != "г. Москва" || view.Lots[0].Economics == nil || view.Lots[0].Economics.Payment == nil || view.Lots[0].Economics.Payment.AdvancePaymentPercent == nil {
		t.Fatalf("logistics are missing: %#v", logistics)
	}
	if view.Lots[0].Economics.Securities == nil || view.Lots[0].Economics.Securities.Application == nil || view.Lots[0].Economics.Securities.Contract == nil || view.Lots[0].Economics.ContractSupport == "" {
		t.Fatalf("economics are missing: %#v", view.Lots[0].Economics)
	}
}

func TestPublishedPriceKeepsSupplierFactsFromDocument(t *testing.T) {
	price := &PublishedPriceView{}
	populatePriceMetadata(price, []CharacteristicView{
		{Name: "НДС", Values: []CharacteristicValueView{{Value: "20%"}}},
		{Name: "Дата цены", Values: []CharacteristicValueView{{Value: "01.12.2026"}}},
		{Name: "Источник цены", Values: []CharacteristicValueView{{Value: "Коммерческое предложение №15"}}},
		{Name: "Поставщик", Values: []CharacteristicValueView{{Value: "ООО Склад"}}},
		{Name: "Адрес склада", Values: []CharacteristicValueView{{Value: "г. Москва, ул. Складская, 1"}}},
		{Name: "Минимальная партия", Values: []CharacteristicValueView{{Value: "20 листов"}}},
		{Name: "Наличие", Values: []CharacteristicValueView{{Value: "350 листов"}}},
	})

	if price.VAT != "20%" || price.Date != "01.12.2026" || price.Source != "Коммерческое предложение №15" || price.Supplier != "ООО Склад" || price.WarehouseAddress == "" || price.MinimumOrder != "20 листов" || price.Availability != "350 листов" {
		t.Fatalf("published price metadata is incomplete: %#v", price)
	}
}

func TestDocumentSupplierFactsAreReturnedWithoutNumericPrice(t *testing.T) {
	view := TenderView{Lots: []LotView{{Number: 1, Name: "Лот 1", Materials: []MaterialView{}}}}
	mergeDocumentPosition(&view, domain.Position{
		Name:      "Фанера ФК 12 мм",
		Quantity:  20,
		Unit:      "sheet",
		LotNumber: 1,
		Source:    "Спецификация.xlsx:table",
		Characteristics: []domain.PositionCharacteristic{
			{Name: "Поставщик", Value: "ООО Склад"},
			{Name: "Минимальная партия", Value: "20 листов"},
			{Name: "Наличие", Value: "есть на складе"},
		},
	})

	price := view.Lots[0].Materials[0].PublishedPrice
	if price == nil || price.Supplier != "ООО Склад" || price.MinimumOrder != "20 листов" || price.Availability != "есть на складе" || price.UnitPrice != nil {
		t.Fatalf("supplier facts without numeric price were lost: %#v", price)
	}
}

func TestVerticalDocumentSpecificationsMergeIntoAPIMaterials(t *testing.T) {
	view := TenderView{Lots: []LotView{{
		Number: 1,
		Name:   "Материалы",
		Materials: []MaterialView{
			{Name: "Порог", Quantity: &QuantityView{Value: 30, Unit: "piece"}},
			{Name: "Порог", Quantity: &QuantityView{Value: 20, Unit: "piece"}},
			{Name: "Фанера", Quantity: &QuantityView{Value: 10, Unit: "piece"}},
			{Name: "Ручка дверная", Quantity: &QuantityView{Value: 50, Unit: "set"}},
			{Name: "Дверной доводчик", Quantity: &QuantityView{Value: 10, Unit: "piece"}},
		},
	}}}
	positions := []domain.Position{
		{Name: "Порог", Quantity: 30, Unit: "piece", Characteristics: []domain.PositionCharacteristic{{Name: "Длина", Value: "900 мм"}}},
		{Name: "Порог", Quantity: 20, Unit: "piece", Characteristics: []domain.PositionCharacteristic{{Name: "Длина", Value: "1800 мм"}}},
		{Name: "Фанера", Quantity: 10, Unit: "piece", Characteristics: []domain.PositionCharacteristic{
			{Name: "Размеры (длина х ширина)", Value: "1525 х 1525 мм"},
			{Name: "Сорт древесины", Value: "Береза"},
			{Name: "Толщина", Value: "4 мм"},
			{Name: "Сорт", Value: "2/4"},
		}},
		{Name: "Ручки дверные", Quantity: 50, Unit: "set", Characteristics: []domain.PositionCharacteristic{{Name: "Цвет", Value: "Хром и золото"}}},
		{Name: "Доводчик дверной", Quantity: 10, Unit: "piece", Characteristics: []domain.PositionCharacteristic{{Name: "Тип", Value: "Морозостойкий"}}},
	}
	for _, position := range positions {
		mergeDocumentPosition(&view, position)
	}

	if len(view.Lots[0].Materials) != 5 {
		t.Fatalf("document positions were duplicated instead of merged: %#v", view.Lots[0].Materials)
	}
	if first := view.Lots[0].Materials[0].Specification; first == nil || len(first.Characteristics) != 1 || first.Characteristics[0].Values[0].Value != "900" || first.Characteristics[0].Values[0].Unit != "мм" {
		t.Fatalf("first threshold specification is wrong: %#v", first)
	}
	if second := view.Lots[0].Materials[1].Specification; second == nil || second.Characteristics[0].Values[0].Value != "1800" || second.Characteristics[0].Values[0].Unit != "мм" {
		t.Fatalf("second threshold specification is wrong: %#v", second)
	}
	plywood := view.Lots[0].Materials[2].Specification
	if plywood == nil || plywood.Format != "1525 х 1525 мм" || plywood.Thickness != "4 мм" || plywood.Grade != "2/4" || plywood.WoodSpecies != "Береза" {
		t.Fatalf("plywood specification is wrong: %#v", plywood)
	}
	if view.Lots[0].Materials[3].Specification == nil || view.Lots[0].Materials[4].Specification == nil {
		t.Fatalf("inflected or reordered product names were not matched: %#v", view.Lots[0].Materials)
	}
}

func TestSpecificationReadsPlywoodThicknessAndMetricFormatFromName(t *testing.T) {
	specification := specificationFromMaterial(
		"Фанера 3мм 1,525м х 1,525м сорт 2/2",
		nil,
	)

	if specification == nil || specification.Thickness != "3мм" || specification.Format != "1,525м х 1,525м" || specification.Grade != "2/2" {
		t.Fatalf("plywood specification is incomplete: %#v", specification)
	}
}

func TestStandardPatternDoesNotTreatWordContainingTUAsStandard(t *testing.T) {
	if specification := specificationFromMaterial("Стол-верстак бестумбовый", nil); specification != nil {
		t.Fatalf("ordinary word became a technical standard: %#v", specification)
	}
	specification := specificationFromMaterial("Диск алмазный по керамограниту Rage 605125 турбо 125x22.2x1.4 мм", nil)
	if specification == nil || specification.Standard != "" {
		t.Fatalf("word ending became a technical standard: %#v", specification)
	}
}

func TestCalculationStatisticsDoNotBecomeMaterialCharacteristics(t *testing.T) {
	characteristics := characteristicsFromPosition([]domain.PositionCharacteristic{
		{Name: "<!-- image --> Среднее квадратичное отклонение", Value: "88,88"},
		{Name: "Коэффициент вариации (%)", Value: "12,70"},
		{Name: "НМЦК (рын)", Value: "12000"},
		{Name: "Наименьшая цена (руб.)", Value: "600"},
		{Name: "Источники", Value: "Поставщик 1"},
		{Name: "ОКПД2/КТРУ", Value: "16.21.12.190"},
	})
	if len(characteristics) != 1 || characteristics[0].Name != "ОКПД2/КТРУ" {
		t.Fatalf("price calculation fields leaked into specification: %#v", characteristics)
	}
}

func TestEstimateCodeDoesNotBecomeMaterialGrade(t *testing.T) {
	characteristics := characteristicsFromPosition([]domain.PositionCharacteristic{
		{Name: "Шифр расценки и коды ресурсов", Value: "1.50-3203-37-1/1"},
		{Name: "Коэфф. пересчета", Value: "1"},
		{Name: "ВСЕГО затрат, руб.", Value: "1198.41"},
	})
	specification := specificationFromMaterial("Демонтаж мелких конструкций из стали", characteristics)
	if specification == nil || specification.Grade != "" {
		t.Fatalf("estimate code became a product grade: %#v", specification)
	}
	if len(specification.Characteristics) != 1 || specification.Characteristics[0].Name != "Шифр расценки и коды ресурсов" {
		t.Fatalf("estimate calculation fields leaked into characteristics: %#v", specification.Characteristics)
	}
}

func TestNormalizesAbbreviatedAPIUnits(t *testing.T) {
	if got := normalizeAPIUnit("упак"); got != "package" {
		t.Fatalf("package abbreviation was not normalized: %q", got)
	}
	if got := normalizeAPIUnit("усл. ед"); got != "unit" {
		t.Fatalf("conditional unit abbreviation was not normalized: %q", got)
	}
	if got := normalizeAPIUnit("набор"); got != "set" {
		t.Fatalf("set unit was not normalized: %q", got)
	}
	if got := normalizeAPIUnit("Литр; Кубический дециметр"); got != "liter" {
		t.Fatalf("liter unit was not normalized: %q", got)
	}
	if got := normalizeAPIUnit("ед"); got != "unit" {
		t.Fatalf("generic unit abbreviation was not normalized: %q", got)
	}
}

func TestHidesCombinedTechnicalSpecificationPlaceholder(t *testing.T) {
	if !isDocumentPlaceholder("В соответствии с условиями Технического задания и проекта договора") {
		t.Fatal("combined technical specification reference was not recognized as a placeholder")
	}
}

func TestDocumentPlaceholderDoesNotReplaceEmptyAPIAddress(t *testing.T) {
	view := TenderView{Lots: []LotView{{
		Number: 1,
		Name:   "Закупка",
		Logistics: &LogisticsView{DeliveryPoints: []DeliveryPointView{{
			Customer: "Заказчик",
		}}},
	}}}
	applyExtractionToTender(&view, domain.ExtractResult{
		DeliveryAddress: &domain.TextFact{Value: "В соответствии с проектом договора (раздел 5.) и техническим заданием (раздел 6.)"},
	}, nil)
	points := view.Lots[0].Logistics.DeliveryPoints
	if len(points) != 1 || points[0].Customer != "Заказчик" || points[0].Address != "" {
		t.Fatalf("document placeholder became a real address: %#v", points)
	}
}

func TestBuildTenderViewHidesDocumentPlaceholderAddress(t *testing.T) {
	var card map[string]any
	if err := json.Unmarshal([]byte(`{
      "Lots":[{"Customers":[{
        "Organization":{"Name":"Заказчик"},
        "CustomerRequirements":{"DeliveryPlaces":["В соответствии с проектом договора (раздел 5.) и техническим заданием (раздел 6.)"]}
      }]}]
    }`), &card); err != nil {
		t.Fatal(err)
	}
	view := buildTenderView(card, PurchaseSummary{ID: "T-placeholder", Title: "Закупка"})
	points := view.Lots[0].Logistics.DeliveryPoints
	if len(points) != 1 || points[0].Customer != "Заказчик" || points[0].Address != "" {
		t.Fatalf("placeholder was returned as a real address: %#v", points)
	}
}

func TestDetailedDocumentPositionMergesIntoGenericAPIPlywood(t *testing.T) {
	view := TenderView{Lots: []LotView{{
		Number: 1,
		Name:   "Поставка фанеры",
		Materials: []MaterialView{{
			Name: "Поставка фанеры", Category: "plywood", Quantity: &QuantityView{Value: 3630, Unit: "sheet"},
		}},
	}}}
	unitPrice := 1869.0
	totalPrice := 6784470.0
	mergeDocumentPosition(&view, domain.Position{
		Name: "фанера береза", Category: "plywood", Quantity: 3630, Unit: "sheet", LotNumber: 1,
		UnitPrice: &unitPrice, TotalPrice: &totalPrice,
		Characteristics: []domain.PositionCharacteristic{
			{Name: "Характеристика", Value: "0531044012 ФСФ 12х1525х1525 сорт 2/3, Е0,5, Ш2"},
			{Name: "Гост", Value: "ГОСТ3916.1-2018"},
		},
	})

	material := view.Lots[0].Materials[0]
	if len(view.Lots[0].Materials) != 1 || material.PublishedPrice == nil || material.PublishedPrice.UnitPrice == nil || *material.PublishedPrice.UnitPrice != 1869 {
		t.Fatalf("document price was not merged: %#v", view.Lots[0].Materials)
	}
	specification := material.Specification
	if specification == nil || specification.Mark != "ФСФ" || specification.Grade != "2/3" || specification.Thickness != "12 мм" || specification.Format != "1525 х 1525 мм" || specification.WoodSpecies != "Береза" || !strings.Contains(specification.Standard, "ГОСТ3916.1-2018") {
		t.Fatalf("document specification was not merged: %#v", specification)
	}
}

func TestDocumentAddressReplacesAPIPlaceholder(t *testing.T) {
	view := TenderView{Lots: []LotView{{
		Number: 1,
		Name:   "Поставка фанеры",
		Logistics: &LogisticsView{DeliveryPoints: []DeliveryPointView{{
			Customer: "Заказчик", Address: "В соответствии с Документацией",
		}}},
	}}}
	applyExtractionToTender(&view, domain.ExtractResult{
		DeliveryAddress: &domain.TextFact{Value: "Свердловская область, г. Каменск-Уральский, ул. Рябова, 8", Source: "Документ"},
	}, nil)

	points := view.Lots[0].Logistics.DeliveryPoints
	if len(points) != 1 || points[0].Customer != "Заказчик" || points[0].Address != "Свердловская область, г. Каменск-Уральский, ул. Рябова, 8" {
		t.Fatalf("document address did not replace placeholder: %#v", points)
	}
}

func TestStandalonePositionDocumentMergesByMeaningNotOnlyNumber(t *testing.T) {
	view := TenderView{Lots: []LotView{{
		Number: 1,
		Name:   "Инструменты",
		Materials: []MaterialView{
			{Name: "Тиски слесарные 140 мм", Category: "other", DocumentPositionNumber: 7},
			{Name: "Стол-верстак бестумбовый", Category: "other", DocumentPositionNumber: 8, Quantity: &QuantityView{Value: 1, Unit: "piece"}},
		},
	}}}
	mergeDocumentPosition(&view, domain.Position{
		DocumentPositionNumber: 7,
		Name:                   "Стол верстак бестумбовый",
		Characteristics: []domain.PositionCharacteristic{
			{Name: "Материал столешницы", Value: "Фанера влагостойкая"},
			{Name: "Толщина дерева столешницы", Value: "24 мм"},
		},
	})

	if view.Lots[0].Materials[0].Specification != nil && len(view.Lots[0].Materials[0].Specification.Characteristics) > 0 {
		t.Fatalf("characteristics were attached by ordinal only: %#v", view.Lots[0].Materials[0])
	}
	specification := view.Lots[0].Materials[1].Specification
	if specification == nil || len(specification.Characteristics) != 2 {
		t.Fatalf("position document was not merged by meaning: %#v", specification)
	}
}

func TestSemanticMergeRejectsConflictingProductNumbers(t *testing.T) {
	if !conflictingNameNumbers("Тележка двухколесная 150 кг", "Тележка двухколесная 250 кг") {
		t.Fatal("different load ratings must be treated as a specification conflict")
	}
	if conflictingNameNumbers("Фанера ФК 12 мм", "Фанера березовая 12 мм") {
		t.Fatal("the same product number must remain compatible")
	}
}

func TestStructuresCombinedDeliveryAddressByDocumentPositions(t *testing.T) {
	lot := LotView{
		Materials: []MaterialView{
			{Name: "Штукатурка", DocumentPositionNumber: 4},
			{Name: "Сухая смесь", DocumentPositionNumber: 5},
			{Name: "Порог 900 мм", DocumentPositionNumber: 6},
			{Name: "Порог 1800 мм", DocumentPositionNumber: 7},
			{Name: "Гипсокартон", DocumentPositionNumber: 12},
			{Name: "Фанера", DocumentPositionNumber: 13},
		},
		Logistics: &LogisticsView{DeliveryPoints: []DeliveryPointView{{
			Customer: "Заказчик",
			Address:  "г. Вологда, ул. Ветошкина, д. 76 (позиции № 4, № 5, № 12, № 13), ул. Козленская, д. 8 (позиции №№ 1-3, №№ 6-11). Точное место поставки согласовать с Заказчиком",
		}}},
	}
	structureDeliveryPoints(&lot)

	if len(lot.Logistics.DeliveryPoints) != 2 {
		t.Fatalf("combined address was not split: %#v", lot.Logistics.DeliveryPoints)
	}
	first := lot.Logistics.DeliveryPoints[0]
	if first.Address != "г. Вологда, ул. Ветошкина, д. 76" || len(first.PositionNumbers) != 4 || len(first.Materials) != 4 || first.Materials[3].Name != "Фанера" {
		t.Fatalf("first delivery point is wrong: %#v", first)
	}
	second := lot.Logistics.DeliveryPoints[1]
	if second.Address != "г. Вологда, ул. Козленская, д. 8" || len(second.PositionNumbers) != 9 || len(second.Materials) != 2 || second.Instructions == "" {
		t.Fatalf("second delivery point is wrong: %#v", second)
	}
}

func TestCompoundCharacteristicDoesNotLoseLastUnit(t *testing.T) {
	value, unit := splitCharacteristicValue("Накладка 2 шт; крепежный винт 2 шт")
	if value != "Накладка 2 шт; крепежный винт 2 шт" || unit != "" {
		t.Fatalf("compound value was damaged: value=%q unit=%q", value, unit)
	}
	value, unit = splitCharacteristicValue("30 кг")
	if value != "30" || unit != "кг" {
		t.Fatalf("simple measured value was not split: value=%q unit=%q", value, unit)
	}
}
