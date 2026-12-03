package tenderflow

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"tender-core/internal/domain"
)

type TenderView struct {
	ID     string     `json:"id"`
	Name   string     `json:"name"`
	URL    string     `json:"url,omitempty"`
	Budget *MoneyView `json:"budget,omitempty"`
	Lots   []LotView  `json:"lots"`
}

type MoneyView struct {
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
	VAT      string  `json:"vat,omitempty"`
}

type LotView struct {
	Number    int            `json:"number"`
	Name      string         `json:"name"`
	Budget    *MoneyView     `json:"budget,omitempty"`
	Materials []MaterialView `json:"materials"`
	Logistics *LogisticsView `json:"logistics,omitempty"`
	Economics *EconomicsView `json:"economics,omitempty"`
}

type MaterialView struct {
	Name                   string                     `json:"name"`
	Category               string                     `json:"category,omitempty"`
	DocumentPositionNumber int                        `json:"document_position_number,omitempty"`
	Specification          *MaterialSpecificationView `json:"specification,omitempty"`
	Quantity               *QuantityView              `json:"quantity,omitempty"`
	Physical               *PhysicalPropertiesView    `json:"physical,omitempty"`
	Packaging              *PackagingView             `json:"packaging,omitempty"`
	PublishedPrice         *PublishedPriceView        `json:"published_price,omitempty"`
	documentDerived        bool
	classificationDerived  bool
}

type MaterialSpecificationView struct {
	Mark            string               `json:"mark,omitempty"`
	Brand           string               `json:"brand,omitempty"`
	Grade           string               `json:"grade,omitempty"`
	WoodSpecies     string               `json:"wood_species,omitempty"`
	Standard        string               `json:"standard,omitempty"`
	Thickness       string               `json:"thickness,omitempty"`
	Format          string               `json:"format,omitempty"`
	Dimensions      []string             `json:"dimensions,omitempty"`
	Characteristics []CharacteristicView `json:"characteristics,omitempty"`
}

type QuantityView struct {
	Value   float64 `json:"value"`
	Unit    string  `json:"unit,omitempty"`
	RawUnit string  `json:"raw_unit,omitempty"`
}

type PhysicalPropertiesView struct {
	WeightPerUnit *MeasuredValueView `json:"weight_per_unit,omitempty"`
	VolumePerUnit *MeasuredValueView `json:"volume_per_unit,omitempty"`
	TotalWeight   *MeasuredValueView `json:"total_weight,omitempty"`
	TotalVolume   *MeasuredValueView `json:"total_volume,omitempty"`
}

type MeasuredValueView struct {
	Value string `json:"value"`
	Unit  string `json:"unit,omitempty"`
}

type PackagingView struct {
	Type            string `json:"type,omitempty"`
	UnitsPerPackage string `json:"units_per_package,omitempty"`
	UnitsPerPallet  string `json:"units_per_pallet,omitempty"`
}

type PublishedPriceView struct {
	UnitPrice        *float64 `json:"unit_price,omitempty"`
	TotalPrice       *float64 `json:"total_price,omitempty"`
	Currency         string   `json:"currency,omitempty"`
	VAT              string   `json:"vat,omitempty"`
	Date             string   `json:"date,omitempty"`
	Source           string   `json:"source,omitempty"`
	Supplier         string   `json:"supplier,omitempty"`
	WarehouseAddress string   `json:"warehouse_address,omitempty"`
	MinimumOrder     string   `json:"minimum_order,omitempty"`
	Availability     string   `json:"availability,omitempty"`
}

type CharacteristicView struct {
	Name        string                    `json:"name"`
	Values      []CharacteristicValueView `json:"values,omitempty"`
	Instruction string                    `json:"instruction,omitempty"`
}

type CharacteristicValueView struct {
	Value string `json:"value"`
	Unit  string `json:"unit,omitempty"`
}

type LogisticsView struct {
	ShippingAddress        string              `json:"shipping_address,omitempty"`
	DeliveryPoints         []DeliveryPointView `json:"delivery_points,omitempty"`
	DeliveryTerm           string              `json:"delivery_term,omitempty"`
	DeliverySchedule       string              `json:"delivery_schedule,omitempty"`
	TotalWeight            string              `json:"total_weight,omitempty"`
	TotalVolume            string              `json:"total_volume,omitempty"`
	VehicleType            string              `json:"vehicle_type,omitempty"`
	VehicleCount           string              `json:"vehicle_count,omitempty"`
	TripCount              string              `json:"trip_count,omitempty"`
	LoadingTerms           string              `json:"loading_terms,omitempty"`
	UnloadingTerms         string              `json:"unloading_terms,omitempty"`
	ManipulatorRequired    *bool               `json:"manipulator_required,omitempty"`
	PermitRequired         *bool               `json:"permit_required,omitempty"`
	SpecialTransport       string              `json:"special_transport,omitempty"`
	TimeRestrictions       string              `json:"time_restrictions,omitempty"`
	TransportTerms         string              `json:"transport_terms,omitempty"`
	QualityDocuments       string              `json:"quality_documents,omitempty"`
	ProductionRequirements string              `json:"production_requirements,omitempty"`
}

type DeliveryPointView struct {
	Customer          string                 `json:"customer,omitempty"`
	Address           string                 `json:"address,omitempty"`
	PositionNumbers   []int                  `json:"position_numbers,omitempty"`
	Materials         []DeliveryMaterialView `json:"materials,omitempty"`
	Instructions      string                 `json:"instructions,omitempty"`
	ContractStartDate string                 `json:"contract_start_date,omitempty"`
	ContractEndDate   string                 `json:"contract_end_date,omitempty"`
}

type DeliveryMaterialView struct {
	DocumentPositionNumber int    `json:"document_position_number"`
	Name                   string `json:"name"`
}

type EconomicsView struct {
	Payment         *PaymentView        `json:"payment,omitempty"`
	Securities      *SecuritiesView     `json:"securities,omitempty"`
	PublishedCosts  *PublishedCostsView `json:"published_costs,omitempty"`
	ContractSupport string              `json:"contract_support,omitempty"`
	Penalties       string              `json:"penalties,omitempty"`
	WarrantyTerms   string              `json:"warranty_terms,omitempty"`
}

type PaymentView struct {
	Terms                 string   `json:"terms,omitempty"`
	AdvancePaymentPercent *float64 `json:"advance_payment_percent,omitempty"`
	Deferral              string   `json:"deferral,omitempty"`
}

type SecuritiesView struct {
	Application *SecurityValueView `json:"application,omitempty"`
	Contract    *SecurityValueView `json:"contract,omitempty"`
	Delivery    *SecurityValueView `json:"delivery,omitempty"`
	Service     *SecurityValueView `json:"service,omitempty"`
	Warranty    *SecurityValueView `json:"warranty,omitempty"`
}

type SecurityValueView struct {
	Amount  *float64 `json:"amount,omitempty"`
	Percent *float64 `json:"percent,omitempty"`
}

type PublishedCostsView struct {
	Logistics          string `json:"logistics,omitempty"`
	Loading            string `json:"loading,omitempty"`
	Unloading          string `json:"unloading,omitempty"`
	Insurance          string `json:"insurance,omitempty"`
	PlatformCommission string `json:"platform_commission,omitempty"`
}

var (
	threeDimensionsPattern       = regexp.MustCompile(`(?i)\b\d+(?:[.,]\d+)?\s*(?:мм|см|м)?\s*[xх×*]\s*\d+(?:[.,]\d+)?\s*(?:мм|см|м)?\s*[xх×*]\s*\d+(?:[.,]\d+)?\s*(?:мм|см|м)`)
	twoDimensionsPattern         = regexp.MustCompile(`(?i)\b\d+(?:[.,]\d+)?\s*(?:мм|см|м)?\s*[xх×*]\s*\d+(?:[.,]\d+)?\s*(?:мм|см|м)?`)
	diameterPattern              = regexp.MustCompile(`(?i)(?:ø|⌀|диаметр\s*)\s*\d+(?:[.,]\d+)?\s*(?:мм|см|м)`)
	thicknessPattern             = regexp.MustCompile(`(?i)(?:толщин[аы]?\s*)\d+(?:[.,]\d+)?\s*(?:мм|см|м)`)
	millimeterValuePattern       = regexp.MustCompile(`(?i)\b(\d+(?:[.,]\d+)?)\s*мм`)
	plywoodCompactSizePattern    = regexp.MustCompile(`(?i)\b(\d{1,3})\s*[xх×*]\s*(\d{3,4})\s*[xх×*]\s*(\d{3,4})\b`)
	markPattern                  = regexp.MustCompile(`(?i)(?:ФК|ФСФ|ФОФ|ЛФСВ)`)
	gradePattern                 = regexp.MustCompile(`(?i)(?:сорт\s*)?\b([1-4][/\\][1-4])\b`)
	explicitGradePattern         = regexp.MustCompile(`(?i)сорт\s*([1-4][/\\][1-4])\b`)
	standardPattern              = regexp.MustCompile(`(?i)(?:^|[^\p{L}\p{N}])((?:ГОСТ\s*[A-ZА-Я0-9][A-ZА-Я0-9.\-–—/ ]{2,40}|ТУ(?:\s+|[-–—]\s*)[A-ZА-Я0-9][A-ZА-Я0-9.\-–—/ ]{2,40}))`)
	businessHTMLCommentPattern   = regexp.MustCompile(`(?s)<!--.*?-->`)
	characteristicUnitPattern    = regexp.MustCompile(`(?i)^\s*((?:от\s+)?\d+(?:[.,]\d+)?(?:\s*(?:[xх×]|до|-)\s*\d+(?:[.,]\d+)?)*)\s+(мм|см|дм|км|кг|мг|г|т|шт\.?|компл\.?|лист(?:ов|а|ы)?|пар(?:а|ы)?|упаков(?:ка|ки|ок)?|м[²³23]?|л)\s*$`)
	deliveryPositionGroupPattern = regexp.MustCompile(`(?i)([^()]+?)\(\s*позици[яи]\s*№+\s*([^)]*?)\s*\)`)
	deliveryPositionRangePattern = regexp.MustCompile(`\d+(?:\s*[-–—]\s*\d+)?`)
	deliveryCityPattern          = regexp.MustCompile(`(?i)г\.\s*[\p{L}-]+`)
	materialNameNumberPattern    = regexp.MustCompile(`\d+(?:[.,]\d+)?`)
)

func buildTenderView(card map[string]any, purchase PurchaseSummary) TenderView {
	view := TenderView{
		ID:   purchase.ID,
		Name: purchase.Title,
		URL:  purchase.Link,
		Lots: make([]LotView, 0),
	}
	if purchase.Budget != nil {
		currency := purchase.Currency
		if currency == "" {
			currency = "RUB"
		}
		view.Budget = &MoneyView{Amount: *purchase.Budget, Currency: currency}
	}

	for index, lot := range objectSlice(card["Lots"]) {
		lotView := LotView{
			Number:    index + 1,
			Name:      strings.TrimSpace(stringValue(lot["Title"])),
			Budget:    moneyFromAPIPrice(lot["Price"]),
			Materials: make([]MaterialView, 0),
		}
		if lotView.Name == "" {
			lotView.Name = view.Name
		}
		priceCurrency, priceVAT := lotPriceMetadata(lot["Price"])
		lotView.Materials = appendAPIMaterials(lotView.Materials, lot["JointObjects"], priceCurrency, priceVAT)
		for _, customer := range objectSlice(lot["Customers"]) {
			lotView.Materials = appendAPIMaterials(lotView.Materials, customer["Objects"], priceCurrency, priceVAT)
			appendCustomerData(&lotView, customer)
		}
		view.Lots = append(view.Lots, lotView)
	}
	if len(view.Lots) == 0 {
		view.Lots = append(view.Lots, LotView{
			Number:    1,
			Name:      view.Name,
			Materials: []MaterialView{},
		})
	}
	return view
}

func moneyFromAPIPrice(value any) *MoneyView {
	price, _ := value.(map[string]any)
	if price == nil {
		return nil
	}
	amount := numericValue(price["Amount"])
	if amount <= 0 {
		amount = numericValue(price["RubPrice"])
	}
	if amount <= 0 {
		return nil
	}
	currency := strings.TrimSpace(stringValue(price["CurrencyCode"]))
	if currency == "" {
		currency = "RUB"
	}
	return &MoneyView{
		Amount:   amount,
		Currency: currency,
		VAT:      strings.TrimSpace(stringValue(price["Nds"])),
	}
}

func appendAPIMaterials(materials []MaterialView, value any, currency, vat string) []MaterialView {
	for _, object := range objectSlice(value) {
		name := strings.TrimSpace(stringValue(object["Name"]))
		classificationCharacteristics, classificationName := apiClassificationCharacteristics(object)
		classificationDerived := false
		if name == "" {
			name = classificationName
			classificationDerived = name != ""
		}
		if name == "" {
			continue
		}
		rawUnit := strings.TrimSpace(stringValue(object["Okei"]))
		characteristics := characteristicsFromAPI(object["Characteristics"])
		characteristics = append(characteristics, classificationCharacteristics...)
		material := MaterialView{
			Name: name, Category: classifyAPIPosition(name), DocumentPositionNumber: len(materials) + 1,
			classificationDerived: classificationDerived,
		}
		material.Specification = specificationFromMaterial(name, characteristics)
		material.Physical = physicalFromCharacteristics(characteristics)
		material.Packaging = packagingFromCharacteristics(characteristics)
		if quantity := numericValue(object["Quantity"]); quantity > 0 {
			material.Quantity = &QuantityView{
				Value: quantity, Unit: normalizeAPIUnit(rawUnit), RawUnit: rawUnit,
			}
		}
		unitPrice, _ := numberPointer(object["ItemPrice"])
		totalPrice, _ := numberPointer(object["PositionPrice"])
		publishedPrice := &PublishedPriceView{UnitPrice: unitPrice, TotalPrice: totalPrice, VAT: vat}
		populatePriceMetadata(publishedPrice, characteristics)
		if publishedPriceHasFacts(publishedPrice) {
			if currency == "" {
				currency = "RUB"
			}
			publishedPrice.Currency = currency
			if publishedPrice.Source == "" {
				publishedPrice.Source = "Контур.Закупки API"
			}
			material.PublishedPrice = publishedPrice
		}
		materials = append(materials, material)
	}
	return materials
}

func apiClassificationCharacteristics(object map[string]any) ([]CharacteristicView, string) {
	result := make([]CharacteristicView, 0)
	fallbackName := ""
	for _, classification := range objectSlice(object["Okpd2s"]) {
		if fallbackName == "" {
			fallbackName = strings.TrimSpace(stringValue(classification["Name"]))
		}
		code := strings.TrimSpace(stringValue(classification["Code"]))
		if code == "" {
			continue
		}
		result = append(result, CharacteristicView{
			Name:   "ОКПД2",
			Values: []CharacteristicValueView{{Value: code}},
		})
	}
	return result, fallbackName
}

func lotPriceMetadata(value any) (string, string) {
	price, _ := value.(map[string]any)
	if price == nil {
		return "RUB", ""
	}
	currency := strings.TrimSpace(stringValue(price["CurrencyCode"]))
	if currency == "" {
		currency = "RUB"
	}
	return currency, strings.TrimSpace(stringValue(price["Nds"]))
}

func specificationFromMaterial(name string, characteristics []CharacteristicView) *MaterialSpecificationView {
	searchableText := name
	for _, characteristic := range characteristics {
		for _, value := range characteristic.Values {
			searchableText += " " + value.Value + " " + value.Unit
		}
	}
	specification := &MaterialSpecificationView{
		Dimensions:      dimensionsFromText(searchableText),
		Characteristics: characteristics,
	}
	if match := markPattern.FindString(searchableText); match != "" {
		specification.Mark = strings.ToUpper(match)
	}
	gradeMatch := explicitGradePattern.FindStringSubmatch(searchableText)
	if strings.Contains(normalizeSearchText(name), "фанер") || markPattern.MatchString(searchableText) {
		gradeMatch = gradePattern.FindStringSubmatch(searchableText)
	}
	if len(gradeMatch) > 1 {
		specification.Grade = gradeMatch[1]
	}
	if match := technicalStandardFromText(searchableText); match != "" {
		specification.Standard = match
	}
	if strings.Contains(normalizeSearchText(searchableText), "берез") {
		specification.WoodSpecies = "Береза"
	}
	for _, characteristic := range characteristics {
		value := firstCharacteristicValue(characteristic)
		label := normalizeSearchText(characteristic.Name)
		switch {
		case containsAnyText(label, "марка", "обозначение марки") && specification.Mark == "":
			specification.Mark = value
		case containsAnyText(label, "бренд", "товарный знак", "производитель") && specification.Brand == "":
			specification.Brand = value
		case containsAnyText(label, "сорт древесины", "порода древесины", "вид древесины") && specification.WoodSpecies == "":
			specification.WoodSpecies = value
		case (label == "сорт" || label == "сорт фанеры" || strings.Contains(label, "класс качества")) && specification.Grade == "":
			specification.Grade = value
		case containsAnyText(label, "гост", "стандарт", "технические условия") && specification.Standard == "":
			specification.Standard = value
		case strings.Contains(label, "толщин") && specification.Thickness == "":
			specification.Thickness = value
		case containsAnyText(label, "формат", "размер листа", "размеры длина х ширина") && specification.Format == "":
			specification.Format = value
		}
	}
	applyCompactPlywoodSize(specification, searchableText)
	if specification.Thickness == "" {
		if match := thicknessPattern.FindString(searchableText); match != "" {
			specification.Thickness = strings.TrimSpace(match)
		} else if strings.Contains(normalizeSearchText(searchableText), "фанер") {
			specification.Thickness = plywoodThicknessFromName(searchableText)
		}
	}
	if specification.Format == "" {
		if match := twoDimensionsPattern.FindString(searchableText); match != "" {
			specification.Format = strings.TrimSpace(match)
		}
	}
	specification.Dimensions = appendCharacteristicDimensions(specification.Dimensions, characteristics)
	if specificationEmpty(specification) {
		return nil
	}
	return specification
}

func applyCompactPlywoodSize(specification *MaterialSpecificationView, value string) {
	if !strings.Contains(normalizeSearchText(value), "фанер") {
		return
	}
	match := plywoodCompactSizePattern.FindStringSubmatch(value)
	if len(match) != 4 {
		return
	}
	if specification.Thickness == "" {
		specification.Thickness = match[1] + " мм"
	}
	if specification.Format == "" {
		specification.Format = match[2] + " х " + match[3] + " мм"
	}
	specification.Dimensions = appendUniqueString(specification.Dimensions, match[1]+" х "+match[2]+" х "+match[3]+" мм")
}

func plywoodThicknessFromName(name string) string {
	for _, match := range millimeterValuePattern.FindAllStringSubmatch(name, -1) {
		if len(match) < 2 {
			continue
		}
		value, err := strconv.ParseFloat(strings.ReplaceAll(match[1], ",", "."), 64)
		if err == nil && value > 0 && value <= 100 {
			return strings.TrimSpace(match[0])
		}
	}
	return ""
}

func physicalFromCharacteristics(characteristics []CharacteristicView) *PhysicalPropertiesView {
	physical := &PhysicalPropertiesView{}
	for _, characteristic := range characteristics {
		label := normalizeSearchText(characteristic.Name)
		measured := firstMeasuredValue(characteristic)
		if measured == nil {
			continue
		}
		switch {
		case containsAnyText(label, "масса единицы", "вес единицы", "масса одного", "вес одного", "вес мешка", "масса мешка", "вес упаковки", "масса упаковки", "вес листа", "масса листа"):
			physical.WeightPerUnit = measured
		case containsAnyText(label, "объем единицы", "объём единицы", "объем одного", "объём одного"):
			physical.VolumePerUnit = measured
		case containsAnyText(label, "общая масса", "общий вес", "масса партии"):
			physical.TotalWeight = measured
		case containsAnyText(label, "общий объем", "общий объём", "объем партии", "объём партии"):
			physical.TotalVolume = measured
		}
	}
	if physical.WeightPerUnit == nil && physical.VolumePerUnit == nil && physical.TotalWeight == nil && physical.TotalVolume == nil {
		return nil
	}
	return physical
}

func packagingFromCharacteristics(characteristics []CharacteristicView) *PackagingView {
	packaging := &PackagingView{}
	for _, characteristic := range characteristics {
		label := normalizeSearchText(characteristic.Name)
		value := firstCharacteristicValue(characteristic)
		switch {
		case containsAnyText(label, "тип упаковки", "вид упаковки", "упаковка") && packaging.Type == "":
			packaging.Type = value
		case containsAnyText(label, "количество в упаковке", "единиц в упаковке", "штук в упаковке"):
			packaging.UnitsPerPackage = value
		case containsAnyText(label, "количество на паллете", "единиц на паллете", "штук на паллете"):
			packaging.UnitsPerPallet = value
		}
	}
	if packaging.Type == "" && packaging.UnitsPerPackage == "" && packaging.UnitsPerPallet == "" {
		return nil
	}
	return packaging
}

func populatePriceMetadata(price *PublishedPriceView, characteristics []CharacteristicView) {
	for _, characteristic := range characteristics {
		label := normalizeSearchText(characteristic.Name)
		value := firstCharacteristicValue(characteristic)
		switch {
		case !strings.Contains(label, "без ндс") && (label == "ндс" || strings.Contains(label, "ставка ндс") || strings.Contains(label, "в том числе ндс")) && price.VAT == "":
			price.VAT = value
		case containsAnyText(label, "дата цены", "дата коммерческого предложения") && price.Date == "":
			price.Date = value
		case containsAnyText(label, "источник цены", "поставщик цены") && value != "":
			price.Source = value
		case containsAnyText(label, "адрес склада", "склад поставщика", "место отгрузки") && price.WarehouseAddress == "":
			price.WarehouseAddress = value
		case containsAnyText(label, "минимальная партия", "минимальный заказ", "минимальный объем заказа", "минимальный объём заказа") && price.MinimumOrder == "":
			price.MinimumOrder = value
		case containsAnyText(label, "наличие", "остаток на складе", "складской остаток") && price.Availability == "":
			price.Availability = value
		case containsAnyText(label, "поставщик", "наименование поставщика", "организация поставщика") && price.Supplier == "":
			price.Supplier = value
		}
	}
}

func publishedPriceHasFacts(price *PublishedPriceView) bool {
	return price != nil && (price.UnitPrice != nil || price.TotalPrice != nil || price.VAT != "" || price.Date != "" || price.Source != "" || price.Supplier != "" || price.WarehouseAddress != "" || price.MinimumOrder != "" || price.Availability != "")
}

func firstCharacteristicValue(characteristic CharacteristicView) string {
	if len(characteristic.Values) == 0 {
		return ""
	}
	return strings.TrimSpace(characteristic.Values[0].Value + " " + characteristic.Values[0].Unit)
}

func firstMeasuredValue(characteristic CharacteristicView) *MeasuredValueView {
	if len(characteristic.Values) == 0 || characteristic.Values[0].Value == "" {
		return nil
	}
	return &MeasuredValueView{Value: characteristic.Values[0].Value, Unit: characteristic.Values[0].Unit}
}

func specificationEmpty(value *MaterialSpecificationView) bool {
	return value.Mark == "" && value.Brand == "" && value.Grade == "" && value.WoodSpecies == "" && value.Standard == "" && value.Thickness == "" && value.Format == "" && len(value.Dimensions) == 0 && len(value.Characteristics) == 0
}

func characteristicsFromAPI(value any) []CharacteristicView {
	result := make([]CharacteristicView, 0)
	for _, characteristic := range objectSlice(value) {
		item := CharacteristicView{
			Name:        strings.TrimSpace(stringValue(characteristic["Name"])),
			Instruction: strings.TrimSpace(stringValue(characteristic["FillingInstruction"])),
			Values:      make([]CharacteristicValueView, 0),
		}
		if item.Name == "" {
			continue
		}
		for _, rawValue := range objectSlice(characteristic["Values"]) {
			value := strings.TrimSpace(stringValue(rawValue["Value"]))
			if value == "" {
				continue
			}
			item.Values = append(item.Values, CharacteristicValueView{
				Value: value,
				Unit:  strings.TrimSpace(stringValue(rawValue["Okei"])),
			})
		}
		result = append(result, item)
	}
	return result
}

func characteristicsFromPosition(values []domain.PositionCharacteristic) []CharacteristicView {
	result := make([]CharacteristicView, 0, len(values))
	for _, value := range values {
		name := strings.TrimSpace(businessHTMLCommentPattern.ReplaceAllString(value.Name, ""))
		text := strings.TrimSpace(value.Value)
		if name == "" || text == "" || isNonTechnicalDocumentCharacteristic(name, text) {
			continue
		}
		parsedValue, unit := splitCharacteristicValue(text)
		result = append(result, CharacteristicView{
			Name:   name,
			Values: []CharacteristicValueView{{Value: parsedValue, Unit: unit}},
		})
	}
	return result
}

func technicalStandardFromText(value string) string {
	match := standardPattern.FindStringSubmatch(value)
	if len(match) < 2 || strings.IndexFunc(match[1], unicode.IsDigit) < 0 {
		return ""
	}
	return strings.TrimSpace(match[1])
}

func isNonTechnicalDocumentCharacteristic(name, value string) bool {
	normalized := normalizeSearchText(name)
	if isDocumentPlaceholder(value) || numberPatternOnly(normalized) || normalized == "пп" || normalized == "п п" {
		return true
	}
	if strings.Contains(normalized, "поставщик") && strings.IndexFunc(normalized, unicode.IsDigit) >= 0 {
		return true
	}
	if strings.Contains(normalized, "шифр расценки") && normalizeSearchText(value) == "цена поставщика" {
		return true
	}
	if strings.Contains(normalized, "коэфф") && strings.Contains(normalized, "попра") {
		return true
	}
	return containsAnyText(
		normalized,
		"среднее квадратичное отклонение",
		"коэффициент вариации",
		"нмцк",
		"наименьшая цена",
		"начальное максимальное значение цены",
		"поправочные коэфф",
		"коэфф зимних",
		"коэфф пересчета",
		"всего затрат",
		"справочно",
		"базис поставки",
		"место поставки",
		"условия оплаты",
		"длительность поставки",
	) || normalized == "источники"
}

func numberPatternOnly(value string) bool {
	if value == "" {
		return false
	}
	for _, character := range value {
		if !unicode.IsDigit(character) && !unicode.IsSpace(character) {
			return false
		}
	}
	return true
}

func splitCharacteristicValue(value string) (string, string) {
	match := characteristicUnitPattern.FindStringSubmatch(strings.TrimSpace(value))
	if len(match) != 3 {
		return strings.TrimSpace(value), ""
	}
	return strings.TrimSpace(match[1]), strings.TrimSpace(match[2])
}

func appendCustomerData(lot *LotView, customer map[string]any) {
	organization, _ := customer["Organization"].(map[string]any)
	customerName := firstString(organization, "Name")
	startDate := strings.TrimSpace(stringValue(customer["StartContractDate"]))
	endDate := strings.TrimSpace(stringValue(customer["EndContractDate"]))
	requirements, _ := customer["CustomerRequirements"].(map[string]any)
	addresses := stringSlice(requirements["DeliveryPlaces"])
	if legacy := strings.TrimSpace(stringValue(requirements["DelieryPlace"])); legacy != "" {
		addresses = appendUniqueString(addresses, legacy)
	}
	if advance := numericValue(requirements["AdvancePayment"]); advance > 0 {
		payment := ensurePayment(lot)
		if payment.AdvancePaymentPercent == nil {
			payment.AdvancePaymentPercent = floatPointer(advance)
		}
	}
	securities := &SecuritiesView{}
	mergeSecurity(&securities.Application, requirements["ApplicationGuarantee"])
	mergeSecurity(&securities.Contract, requirements["ContractGuarantee"])
	mergeSecurity(&securities.Delivery, requirements["DeliveryGuarantee"])
	mergeSecurity(&securities.Service, requirements["ServiceGuarantee"])
	mergeSecurity(&securities.Warranty, requirements["ProvisionWarranty"])
	if securities.Application != nil || securities.Contract != nil || securities.Delivery != nil || securities.Service != nil || securities.Warranty != nil {
		ensureEconomics(lot).Securities = securities
	}
	support := strings.TrimSpace(stringValue(requirements["SupportContractRequirement"]))
	supportType := strings.TrimSpace(stringValue(requirements["TypeSupportContract"]))
	if contractSupport := strings.TrimSpace(strings.Join(nonEmptyStrings(supportType, support), ": ")); contractSupport != "" {
		ensureEconomics(lot).ContractSupport = contractSupport
	}
	if len(addresses) == 0 && (customerName != "" || startDate != "" || endDate != "") {
		appendDeliveryPoint(ensureLogistics(lot), DeliveryPointView{
			Customer: customerName, ContractStartDate: startDate, ContractEndDate: endDate,
		})
	}
	for _, address := range addresses {
		if isDocumentPlaceholder(address) {
			address = ""
		}
		appendDeliveryPoint(ensureLogistics(lot), DeliveryPointView{
			Customer: customerName, Address: address, ContractStartDate: startDate, ContractEndDate: endDate,
		})
	}
}

func mergeSecurity(target **SecurityValueView, value any) {
	if *target != nil {
		return
	}
	if amount := numericValue(value); amount > 0 {
		*target = &SecurityValueView{Amount: floatPointer(amount)}
		return
	}
	object, _ := value.(map[string]any)
	if object == nil {
		return
	}
	security := &SecurityValueView{}
	if amount := numericValue(object["Amount"]); amount > 0 {
		security.Amount = floatPointer(amount)
	}
	if percent := numericValue(object["Part"]); percent > 0 {
		security.Percent = floatPointer(percent)
	}
	if security.Amount != nil || security.Percent != nil {
		*target = security
	}
}

func applyExtractionToTender(view *TenderView, extraction domain.ExtractResult, documentPositions []domain.Position) {
	if len(view.Lots) == 0 {
		view.Lots = append(view.Lots, LotView{Number: 1, Name: view.Name, Materials: []MaterialView{}})
	}
	for _, position := range documentPositions {
		mergeDocumentPosition(view, position)
	}
	for index := range view.Lots {
		lot := &view.Lots[index]
		if extraction.DeliveryAddress != nil {
			applyDocumentDeliveryAddress(lot, extraction.DeliveryAddress.Value)
		}
		logistics := lot.Logistics
		if extraction.DeliveryTerm != nil {
			logistics = ensureLogistics(lot)
			if logistics.DeliveryTerm == "" {
				logistics.DeliveryTerm = extraction.DeliveryTerm.Value
			}
		}
		if hasLogisticsFacts(extraction) {
			logistics = ensureLogistics(lot)
		}
		if logistics != nil {
			copyFact(&logistics.ShippingAddress, extraction.ShippingAddress)
			copyFact(&logistics.DeliverySchedule, extraction.DeliverySchedule)
			copyFact(&logistics.TotalWeight, extraction.TotalWeight)
			copyFact(&logistics.TotalVolume, extraction.TotalVolume)
			copyFact(&logistics.VehicleType, extraction.VehicleType)
			copyFact(&logistics.VehicleCount, extraction.VehicleCount)
			copyFact(&logistics.TripCount, extraction.TripCount)
			copyFact(&logistics.LoadingTerms, extraction.LoadingTerms)
			copyFact(&logistics.UnloadingTerms, extraction.UnloadingTerms)
			copyFact(&logistics.SpecialTransport, extraction.SpecialTransport)
			copyFact(&logistics.TimeRestrictions, extraction.TimeRestrictions)
			copyFact(&logistics.TransportTerms, extraction.TransportTerms)
			copyFact(&logistics.QualityDocuments, extraction.QualityDocuments)
			copyFact(&logistics.ProductionRequirements, extraction.ProductionRequirements)
			if extraction.Manipulator != nil && logistics.ManipulatorRequired == nil {
				logistics.ManipulatorRequired = boolPointer(!containsAnyText(normalizeSearchText(extraction.Manipulator.Value), "не требуется", "не нужен"))
			}
			if extraction.AccessRequirements != nil && logistics.PermitRequired == nil {
				logistics.PermitRequired = boolPointer(!containsAnyText(normalizeSearchText(extraction.AccessRequirements.Value), "не требуется", "свободный доступ"))
			}
		}
		if extraction.PaymentTerms != nil || extraction.PaymentDeferral != nil {
			payment := ensurePayment(lot)
			copyFact(&payment.Terms, extraction.PaymentTerms)
			copyFact(&payment.Deferral, extraction.PaymentDeferral)
		}
		if extraction.LogisticsCost != nil || extraction.LoadingCost != nil || extraction.UnloadingCost != nil || extraction.InsuranceCost != nil || extraction.PlatformCommission != nil {
			costs := ensurePublishedCosts(lot)
			copyFact(&costs.Logistics, extraction.LogisticsCost)
			copyFact(&costs.Loading, extraction.LoadingCost)
			copyFact(&costs.Unloading, extraction.UnloadingCost)
			copyFact(&costs.Insurance, extraction.InsuranceCost)
			copyFact(&costs.PlatformCommission, extraction.PlatformCommission)
		}
		if extraction.Penalties != nil {
			copyFact(&ensureEconomics(lot).Penalties, extraction.Penalties)
		}
		if extraction.WarrantyTerms != nil {
			copyFact(&ensureEconomics(lot).WarrantyTerms, extraction.WarrantyTerms)
		}
		structureDeliveryPoints(lot)
	}
}

func applyDocumentDeliveryAddress(lot *LotView, address string) {
	address = strings.TrimSpace(address)
	if address == "" || isDocumentPlaceholder(address) {
		return
	}
	logistics := ensureLogistics(lot)
	replaced := false
	for index := range logistics.DeliveryPoints {
		if logistics.DeliveryPoints[index].Address == "" || isDocumentPlaceholder(logistics.DeliveryPoints[index].Address) {
			logistics.DeliveryPoints[index].Address = address
			replaced = true
		}
	}
	if !replaced && !hasDeliveryAddress(logistics, address) {
		appendDeliveryPoint(logistics, DeliveryPointView{Address: address})
	}
}

func copyFact(target *string, fact *domain.TextFact) {
	if *target == "" && fact != nil {
		*target = fact.Value
	}
}

func mergeDocumentPosition(view *TenderView, position domain.Position) {
	targetLot := -1
	if position.LotNumber > 0 && position.LotNumber <= len(view.Lots) {
		targetLot = position.LotNumber - 1
	}
	if targetLot < 0 {
		targetLot = 0
	}
	if (position.UnitPrice != nil || position.TotalPrice != nil) && len(view.Lots[targetLot].Materials) > 0 {
		if materialIndex := bestDocumentPriceTarget(view.Lots[targetLot].Materials, position); materialIndex >= 0 {
			mergePositionIntoMaterial(&view.Lots[targetLot].Materials[materialIndex], position)
			return
		}
	}
	for lotIndex := range view.Lots {
		for materialIndex := range view.Lots[lotIndex].Materials {
			if view.Lots[lotIndex].Materials[materialIndex].documentDerived {
				continue
			}
			if materialsMatch(view.Lots[lotIndex].Materials[materialIndex], position) {
				mergePositionIntoMaterial(&view.Lots[lotIndex].Materials[materialIndex], position)
				return
			}
		}
	}
	if materialIndex := bestSemanticMaterialMatch(view.Lots[targetLot].Materials, position); materialIndex >= 0 {
		mergePositionIntoMaterial(&view.Lots[targetLot].Materials[materialIndex], position)
		return
	}
	classificationCompatible := -1
	for materialIndex := range view.Lots[targetLot].Materials {
		material := view.Lots[targetLot].Materials[materialIndex]
		if !material.classificationDerived || (material.Quantity != nil && position.Quantity > 0 && material.Quantity.Value != position.Quantity) {
			continue
		}
		if classificationCompatible >= 0 {
			classificationCompatible = -1
			break
		}
		classificationCompatible = materialIndex
	}
	if classificationCompatible >= 0 {
		mergePositionIntoMaterial(&view.Lots[targetLot].Materials[classificationCompatible], position)
		return
	}
	compatible := -1
	for materialIndex := range view.Lots[targetLot].Materials {
		material := view.Lots[targetLot].Materials[materialIndex]
		if material.Category == "other" || position.Category == "other" || material.Category != position.Category {
			continue
		}
		if material.Quantity != nil && position.Quantity > 0 && material.Quantity.Value != position.Quantity {
			continue
		}
		if compatible >= 0 {
			compatible = -1
			break
		}
		compatible = materialIndex
	}
	if compatible >= 0 {
		mergePositionIntoMaterial(&view.Lots[targetLot].Materials[compatible], position)
		return
	}
	if position.Quantity <= 0 && position.UnitPrice == nil && position.TotalPrice == nil {
		// An unmatched characteristic block is not a separate material. Keeping it
		// would create a synthetic zero-quantity row in the public lot composition.
		return
	}
	characteristics := characteristicsFromPosition(position.Characteristics)
	material := MaterialView{
		Name:                   position.Name,
		Category:               position.Category,
		DocumentPositionNumber: position.DocumentPositionNumber,
		Specification:          specificationFromMaterial(position.Name, characteristics),
		Physical:               physicalFromCharacteristics(characteristics),
		Packaging:              packagingFromCharacteristics(characteristics),
		documentDerived:        true,
	}
	if position.Quantity > 0 {
		material.Quantity = &QuantityView{Value: position.Quantity, Unit: position.Unit}
	}
	publishedPrice := &PublishedPriceView{UnitPrice: position.UnitPrice, TotalPrice: position.TotalPrice}
	populatePriceMetadata(publishedPrice, characteristics)
	if publishedPriceHasFacts(publishedPrice) {
		publishedPrice.Currency = "RUB"
		if publishedPrice.Source == "" {
			publishedPrice.Source = priceSourceFromPosition(position.Source)
		}
		material.PublishedPrice = publishedPrice
	}
	view.Lots[targetLot].Materials = append(view.Lots[targetLot].Materials, material)
}

func bestDocumentPriceTarget(materials []MaterialView, position domain.Position) int {
	bestIndex := -1
	bestScore := 0
	bestScoreCount := 0
	for index := range materials {
		material := materials[index]
		if !material.documentDerived || material.PublishedPrice != nil || material.Quantity == nil || position.Quantity <= 0 || material.Quantity.Value != position.Quantity {
			continue
		}
		if material.Quantity.Unit != "" && position.Unit != "" && material.Quantity.Unit != position.Unit {
			continue
		}
		if conflictingNameNumbers(material.Name, position.Name) {
			continue
		}
		score := materialNameScore(material.Name, position.Name)
		if score > bestScore {
			bestIndex = index
			bestScore = score
			bestScoreCount = 1
		} else if score == bestScore && score > 0 {
			bestScoreCount++
		}
	}
	if bestScore < 4 || bestScoreCount != 1 {
		return -1
	}
	return bestIndex
}

func bestSemanticMaterialMatch(materials []MaterialView, position domain.Position) int {
	if strings.TrimSpace(position.Name) == "" {
		return -1
	}
	bestIndex := -1
	bestScore := 0
	for index := range materials {
		// Fuzzy matching is only an enrichment bridge from a document to a
		// structured API position. Two independent document rows must remain two
		// rows even when their names are very similar (types, sizes, grades).
		if materials[index].documentDerived {
			continue
		}
		if materials[index].Quantity != nil && position.Quantity > 0 && materials[index].Quantity.Value != position.Quantity {
			continue
		}
		if conflictingNameNumbers(materials[index].Name, position.Name) {
			continue
		}
		score := materialNameScore(materials[index].Name, position.Name)
		if score == 0 {
			continue
		}
		if materials[index].Specification != nil && len(materials[index].Specification.Characteristics) > 0 {
			score--
		}
		if score > bestScore {
			bestScore = score
			bestIndex = index
		}
	}
	if bestScore < 2 {
		return -1
	}
	return bestIndex
}

func conflictingNameNumbers(left, right string) bool {
	leftNumbers := materialNameNumberPattern.FindAllString(left, -1)
	rightNumbers := materialNameNumberPattern.FindAllString(right, -1)
	if len(leftNumbers) == 0 || len(rightNumbers) == 0 {
		return false
	}
	for _, leftNumber := range leftNumbers {
		for _, rightNumber := range rightNumbers {
			if strings.ReplaceAll(leftNumber, ",", ".") == strings.ReplaceAll(rightNumber, ",", ".") {
				return false
			}
		}
	}
	return true
}

func materialNameScore(left, right string) int {
	leftTokens := materialNameTokens(left)
	rightTokens := materialNameTokens(right)
	if len(leftTokens) == 0 || len(rightTokens) == 0 {
		return 0
	}
	score := 0
	for token := range leftTokens {
		if _, ok := rightTokens[token]; ok {
			score++
		}
	}
	return score
}

func materialNameTokens(value string) map[string]struct{} {
	result := make(map[string]struct{})
	for _, token := range strings.Fields(normalizeSearchText(value)) {
		for _, suffix := range []string{"ами", "ями", "ого", "ему", "ый", "ий", "ая", "ое"} {
			token = strings.TrimSuffix(token, suffix)
		}
		if len([]rune(token)) < 4 || containsAnyText(token, "предмет", "закупк", "комплект", "полный", "аналог", "поставка") {
			continue
		}
		result[token] = struct{}{}
	}
	return result
}

func materialsMatch(material MaterialView, position domain.Position) bool {
	left := normalizeSearchText(material.Name)
	right := normalizeSearchText(position.Name)
	if left != right && !strings.Contains(left, right) && !strings.Contains(right, left) && canonicalMaterialName(left) != canonicalMaterialName(right) {
		return false
	}
	return material.Quantity == nil || position.Quantity <= 0 || material.Quantity.Value == position.Quantity
}

func mergePositionIntoMaterial(material *MaterialView, position domain.Position) {
	if material.classificationDerived && strings.TrimSpace(position.Name) != "" {
		material.Name = position.Name
		material.Category = position.Category
		material.classificationDerived = false
	}
	if material.DocumentPositionNumber == 0 {
		material.DocumentPositionNumber = position.DocumentPositionNumber
	}
	if material.Quantity == nil && position.Quantity > 0 {
		material.Quantity = &QuantityView{Value: position.Quantity, Unit: position.Unit}
	}
	if material.Quantity != nil && material.Quantity.Unit == "" {
		material.Quantity.Unit = position.Unit
	}
	characteristics := characteristicsFromPosition(position.Characteristics)
	positionPrice := &PublishedPriceView{UnitPrice: position.UnitPrice, TotalPrice: position.TotalPrice}
	populatePriceMetadata(positionPrice, characteristics)
	if material.PublishedPrice == nil && publishedPriceHasFacts(positionPrice) {
		positionPrice.Currency = "RUB"
		if positionPrice.Source == "" {
			positionPrice.Source = priceSourceFromPosition(position.Source)
		}
		material.PublishedPrice = positionPrice
	}
	if material.PublishedPrice != nil {
		if material.PublishedPrice.UnitPrice == nil {
			material.PublishedPrice.UnitPrice = position.UnitPrice
		}
		if material.PublishedPrice.TotalPrice == nil {
			material.PublishedPrice.TotalPrice = position.TotalPrice
		}
		populatePriceMetadata(material.PublishedPrice, characteristics)
	}
	mergeMaterialSpecification(material, position.Name, characteristics)
	if material.Physical == nil {
		material.Physical = physicalFromCharacteristics(characteristics)
	}
	if material.Packaging == nil {
		material.Packaging = packagingFromCharacteristics(characteristics)
	}
}

func mergeMaterialSpecification(material *MaterialView, name string, characteristics []CharacteristicView) {
	candidate := specificationFromMaterial(name, characteristics)
	if candidate == nil {
		return
	}
	if material.Specification == nil {
		material.Specification = candidate
		return
	}
	target := material.Specification
	if target.Mark == "" {
		target.Mark = candidate.Mark
	}
	if target.Brand == "" {
		target.Brand = candidate.Brand
	}
	if target.Grade == "" {
		target.Grade = candidate.Grade
	}
	if target.WoodSpecies == "" {
		target.WoodSpecies = candidate.WoodSpecies
	}
	if target.Standard == "" {
		target.Standard = candidate.Standard
	}
	if target.Thickness == "" {
		target.Thickness = candidate.Thickness
	}
	if target.Format == "" {
		target.Format = candidate.Format
	}
	target.Dimensions = appendUniqueStrings(target.Dimensions, candidate.Dimensions...)
	for _, item := range candidate.Characteristics {
		duplicate := false
		for _, existing := range target.Characteristics {
			if normalizeSearchText(existing.Name) == normalizeSearchText(item.Name) && firstCharacteristicValue(existing) == firstCharacteristicValue(item) {
				duplicate = true
				break
			}
		}
		if !duplicate {
			target.Characteristics = append(target.Characteristics, item)
		}
	}
}

func canonicalMaterialName(value string) string {
	words := strings.Fields(normalizeSearchText(value))
	for index := range words {
		words[index] = trimRussianWordEnding(words[index])
	}
	sort.Strings(words)
	return strings.Join(words, " ")
}

func trimRussianWordEnding(value string) string {
	for _, ending := range []string{"иями", "ями", "ами", "ого", "его", "ому", "ему", "ыми", "ими", "ая", "яя", "ое", "ее", "ые", "ие", "ый", "ий", "ой", "ов", "ев", "ам", "ям", "ах", "ях", "ы", "и", "а", "я"} {
		if !strings.HasSuffix(value, ending) {
			continue
		}
		stem := strings.TrimSuffix(value, ending)
		if len([]rune(stem)) >= 4 {
			return stem
		}
	}
	return value
}

func dimensionsFromText(value string) []string {
	result := make([]string, 0)
	for _, pattern := range []*regexp.Regexp{threeDimensionsPattern, twoDimensionsPattern, diameterPattern, thicknessPattern} {
		for _, match := range pattern.FindAllString(value, -1) {
			cleaned := strings.Join(strings.Fields(match), " ")
			result = appendUniqueString(result, cleaned)
		}
	}
	return result
}

func appendCharacteristicDimensions(dimensions []string, characteristics []CharacteristicView) []string {
	for _, characteristic := range characteristics {
		name := normalizeSearchText(characteristic.Name)
		if !containsAnyText(name, "размер", "длина", "ширина", "высота", "толщина", "диаметр", "формат") {
			continue
		}
		for _, value := range characteristic.Values {
			text := strings.TrimSpace(characteristic.Name + ": " + value.Value + " " + value.Unit)
			dimensions = appendUniqueString(dimensions, text)
		}
	}
	return dimensions
}

func mergePublishedPrice(target **PublishedPriceView, candidate *PublishedPriceView) {
	if candidate == nil {
		return
	}
	if *target == nil {
		*target = candidate
		return
	}
	current := *target
	if current.UnitPrice == nil {
		current.UnitPrice = candidate.UnitPrice
	}
	if current.TotalPrice == nil {
		current.TotalPrice = candidate.TotalPrice
	}
	if current.Currency == "" {
		current.Currency = candidate.Currency
	}
	if current.VAT == "" {
		current.VAT = candidate.VAT
	}
	if current.Date == "" {
		current.Date = candidate.Date
	}
	if current.Source == "" {
		current.Source = candidate.Source
	}
	if current.Supplier == "" {
		current.Supplier = candidate.Supplier
	}
	if current.WarehouseAddress == "" {
		current.WarehouseAddress = candidate.WarehouseAddress
	}
	if current.MinimumOrder == "" {
		current.MinimumOrder = candidate.MinimumOrder
	}
	if current.Availability == "" {
		current.Availability = candidate.Availability
	}
}

func priceSourceFromPosition(source string) string {
	if strings.HasPrefix(source, "Kontur API") {
		return "Контур.Закупки API"
	}
	if separator := strings.Index(source, ":"); separator > 0 {
		return strings.TrimSpace(source[:separator])
	}
	return strings.TrimSpace(source)
}

func appendDeliveryPoint(logistics *LogisticsView, point DeliveryPointView) {
	for _, existing := range logistics.DeliveryPoints {
		if deliveryPointsEqual(existing, point) {
			return
		}
	}
	logistics.DeliveryPoints = append(logistics.DeliveryPoints, point)
}

func deliveryPointsEqual(left, right DeliveryPointView) bool {
	return left.Customer == right.Customer && left.Address == right.Address && left.ContractStartDate == right.ContractStartDate && left.ContractEndDate == right.ContractEndDate
}

func structureDeliveryPoints(lot *LotView) {
	if lot.Logistics == nil || len(lot.Logistics.DeliveryPoints) == 0 {
		return
	}
	structured := make([]DeliveryPointView, 0, len(lot.Logistics.DeliveryPoints))
	for _, point := range lot.Logistics.DeliveryPoints {
		for _, split := range splitDeliveryPoint(point) {
			split.Materials = materialsForDeliveryPoint(lot.Materials, split.PositionNumbers)
			duplicate := false
			for _, existing := range structured {
				if deliveryPointsEqual(existing, split) {
					duplicate = true
					break
				}
			}
			if !duplicate {
				structured = append(structured, split)
			}
		}
	}
	lot.Logistics.DeliveryPoints = structured
}

func splitDeliveryPoint(point DeliveryPointView) []DeliveryPointView {
	matches := deliveryPositionGroupPattern.FindAllStringSubmatchIndex(point.Address, -1)
	if len(matches) == 0 {
		return []DeliveryPointView{point}
	}
	city := deliveryCityPattern.FindString(point.Address)
	result := make([]DeliveryPointView, 0, len(matches))
	lastEnd := 0
	for _, match := range matches {
		address := cleanDeliveryText(point.Address[match[2]:match[3]])
		if city != "" && deliveryCityPattern.FindString(address) == "" {
			address = city + ", " + address
		}
		item := point
		item.Address = address
		item.PositionNumbers = parsePositionNumbers(point.Address[match[4]:match[5]])
		item.Materials = nil
		item.Instructions = ""
		result = append(result, item)
		lastEnd = match[1]
	}
	instructions := cleanDeliveryText(point.Address[lastEnd:])
	if instructions != "" {
		for index := range result {
			result[index].Instructions = instructions
		}
	}
	return result
}

func cleanDeliveryText(value string) string {
	value = strings.TrimSpace(strings.Trim(value, " ,.;:-–—"))
	return strings.Join(strings.Fields(value), " ")
}

func parsePositionNumbers(value string) []int {
	result := make([]int, 0)
	for _, match := range deliveryPositionRangePattern.FindAllString(value, -1) {
		parts := strings.FieldsFunc(match, func(character rune) bool {
			return character == '-' || character == '–' || character == '—'
		})
		start, _ := strconv.Atoi(strings.TrimSpace(parts[0]))
		end := start
		if len(parts) > 1 {
			end, _ = strconv.Atoi(strings.TrimSpace(parts[1]))
		}
		if start <= 0 || end < start || end-start > 1000 {
			continue
		}
		for number := start; number <= end; number++ {
			if !containsInt(result, number) {
				result = append(result, number)
			}
		}
	}
	return result
}

func containsInt(values []int, target int) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func materialsForDeliveryPoint(materials []MaterialView, positionNumbers []int) []DeliveryMaterialView {
	result := make([]DeliveryMaterialView, 0, len(positionNumbers))
	for _, number := range positionNumbers {
		for _, material := range materials {
			if material.DocumentPositionNumber != number {
				continue
			}
			result = append(result, DeliveryMaterialView{DocumentPositionNumber: number, Name: material.Name})
			break
		}
	}
	return result
}

func hasDeliveryAddress(logistics *LogisticsView, address string) bool {
	if logistics == nil {
		return false
	}
	for _, point := range logistics.DeliveryPoints {
		if point.Address == address {
			return true
		}
	}
	return false
}

func ensureLogistics(lot *LotView) *LogisticsView {
	if lot.Logistics == nil {
		lot.Logistics = &LogisticsView{}
	}
	return lot.Logistics
}

func ensureEconomics(lot *LotView) *EconomicsView {
	if lot.Economics == nil {
		lot.Economics = &EconomicsView{}
	}
	return lot.Economics
}

func ensurePayment(lot *LotView) *PaymentView {
	economics := ensureEconomics(lot)
	if economics.Payment == nil {
		economics.Payment = &PaymentView{}
	}
	return economics.Payment
}

func ensurePublishedCosts(lot *LotView) *PublishedCostsView {
	economics := ensureEconomics(lot)
	if economics.PublishedCosts == nil {
		economics.PublishedCosts = &PublishedCostsView{}
	}
	return economics.PublishedCosts
}

func hasLogisticsFacts(extraction domain.ExtractResult) bool {
	return extraction.ShippingAddress != nil || extraction.DeliverySchedule != nil || extraction.TotalWeight != nil || extraction.TotalVolume != nil || extraction.VehicleType != nil || extraction.VehicleCount != nil || extraction.TripCount != nil || extraction.LoadingTerms != nil || extraction.UnloadingTerms != nil || extraction.Manipulator != nil || extraction.AccessRequirements != nil || extraction.SpecialTransport != nil || extraction.TimeRestrictions != nil || extraction.TransportTerms != nil || extraction.QualityDocuments != nil || extraction.ProductionRequirements != nil
}

func stringSlice(value any) []string {
	items, _ := value.([]any)
	result := make([]string, 0, len(items))
	for _, item := range items {
		if text := strings.TrimSpace(stringValue(item)); text != "" {
			result = appendUniqueString(result, text)
		}
	}
	return result
}

func appendUniqueStrings(values []string, candidates ...string) []string {
	for _, candidate := range candidates {
		values = appendUniqueString(values, candidate)
	}
	return values
}

func floatPointer(value float64) *float64 {
	return &value
}

func boolPointer(value bool) *bool {
	return &value
}

func nonEmptyStrings(values ...string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			result = append(result, strings.TrimSpace(value))
		}
	}
	return result
}
