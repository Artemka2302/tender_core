package extractor

import (
	"context"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"tender-core/internal/domain"
)

type Service struct{}

func New() *Service {
	return &Service{}
}

var (
	quantityPattern     = regexp.MustCompile(`(?i)(?P<qty>[0-9][0-9 \x{00a0}]*([.,][0-9]+)?)\s*(?P<unit>лист(ов|а|ы)?|л\.|штук(а|и)?|шт\.?|упаков(ка|ки|ок)|упак\.?|пач(ка|ки|ек)|рулон(ов|а|ы)?|комплект(ов|а|ы)?|комп\.?|усл\.?\s*ед\.?|ед\.?|килограмм(ов|а|ы)?|кг\.?|тонн(а|ы)?|т\.|куб\.?\s*м|м3|м³|кв\.?\s*м|м2|м²|пог\.?\s*м|метр(ов|а|ы)?)`)
	moneyPattern        = regexp.MustCompile(`(?i)(?P<amount>[0-9][0-9 \x{00a0}]*([.,][0-9]{1,2})?)\s*(руб(\.|лей|ля|ль)?|₽)`)
	numberPattern       = regexp.MustCompile(`[0-9][0-9 \x{00a0}]*([.,][0-9]+)?`)
	leadingNumber       = regexp.MustCompile(`^\s*[0-9]+[.)\-–—\s]+`)
	leadingFactMarker   = regexp.MustCompile(`^\s*(?:[-•]\s*)?(?:\d+(?:\.\d+)+\.?\s*)?`)
	markdownMarker      = regexp.MustCompile(`(?:\*{2,}|_+|#+)`)
	lotHeadingPattern   = regexp.MustCompile(`(?i)\bлот\s*№?\s*([0-9]+)\b`)
	htmlCommentPattern  = regexp.MustCompile(`(?s)<!--.*?-->`)
	okpdCodePattern     = regexp.MustCompile(`\b\d{2}\.\d{2}\.\d{2}\.\d{3}\b`)
	positionFilePattern = regexp.MustCompile(`(?i)поз(?:иция)?\.?\s*(\d+(?:\s*(?:и|,)\s*\d+)*)`)
)

var budgetKeywords = []string{
	"нмцк",
	"нмцд",
	"начальная максимальная цена",
	"начальная цена контракта",
	"бюджет заказчика",
	"бюджет закупки",
}

var deliveryAddressKeywords = []string{
	"место поставки",
	"адрес поставки",
	"место доставки",
	"адрес доставки",
}

var deliveryTermKeywords = []string{
	"срок поставки",
	"период поставки",
	"срок доставки",
	"поставка товара осуществляется в следующие сроки",
}

var paymentKeywords = []string{
	"условия оплаты",
	"порядок оплаты",
	"срок оплаты",
	"оплата производится",
	"оплата за поставленный и принятый товар осуществляется",
	"расчёт за фактически поставленный товар производится",
	"расчет за фактически поставленный товар производится",
}

var shippingAddressKeywords = []string{"место отгрузки", "адрес отгрузки", "склад отгрузки"}
var deliveryScheduleKeywords = []string{"график поставки", "этапы поставки", "периодичность поставки"}
var totalWeightKeywords = []string{"общий вес", "общая масса", "масса груза"}
var totalVolumeKeywords = []string{"общий объем", "общий объём", "объем груза", "объём груза"}
var vehicleTypeKeywords = []string{"тип транспорта", "тип транспортного средства", "требования к транспорту"}
var vehicleCountKeywords = []string{"количество автомобилей", "количество машин"}
var tripCountKeywords = []string{"количество рейсов"}
var loadingKeywords = []string{"условия погрузки", "погрузка осуществляется", "погрузочные работы", "погрузочных работ"}
var unloadingKeywords = []string{"условия разгрузки", "разгрузка осуществляется", "разгрузочные работы", "разгрузочных работ", "поставка включает в себя разгрузку"}
var manipulatorKeywords = []string{"манипулятор", "требуется манипулятор"}
var accessKeywords = []string{"пропускной режим", "оформление пропуска", "требования к пропуску"}
var specialTransportKeywords = []string{"специальный транспорт", "спецтранспорт"}
var timeRestrictionKeywords = []string{"время доставки", "время приемки", "время приёмки", "режим работы склада"}
var paymentDeferralKeywords = []string{"отсрочка платежа", "срок отсрочки"}
var logisticsCostKeywords = []string{"стоимость доставки", "транспортные расходы"}
var loadingCostKeywords = []string{"стоимость погрузки"}
var unloadingCostKeywords = []string{"стоимость разгрузки"}
var insuranceCostKeywords = []string{"стоимость страхования", "страхование груза"}
var platformCommissionKeywords = []string{"комиссия площадки", "тариф площадки"}
var penaltiesKeywords = []string{"размер штрафа", "штраф составляет", "размер пени"}
var warrantyKeywords = []string{"гарантийный срок", "гарантийные обязательства", "срок гарантии"}
var transportLineMarkers = []string{"поставка осуществляется транспортом", "доставка осуществляется транспортом", "поставка товара осуществляется силами и за счет поставщика", "поставка товара осуществляется силами и за счёт поставщика", "средствами и силами поставщика"}
var handlingLineMarkers = []string{"погрузочно разгрузочных работ", "погрузочно разгрузочные работы"}
var oneTimeDeliveryLineMarkers = []string{"поставлен в полном объеме единоразово", "поставлен в полном объёме единоразово", "поставка товара осуществляется единовременно"}
var deliveryTimeLineMarkers = []string{"поставка товара осуществляется в рабочие дни", "доставка осуществляется в рабочие дни"}
var qualityDocumentsLineMarkers = []string{"документы подтверждающие качество", "документы подтверждающие его качество", "документы подтверждающие соответствие", "документов подтверждающих его качество", "сертификаты соответствия качества паспорта"}
var productionRequirementsLineMarkers = []string{"должны быть произведены не ранее", "должен быть произведен не ранее", "должен быть произведён не ранее"}
var priceInclusionLineMarkers = []string{"в цену договора включаются", "в цену контракта включаются", "цена договора включает", "цена контракта включает"}
var directPaymentLineMarkers = []string{"расчёт за фактически поставленный товар производится", "расчет за фактически поставленный товар производится"}

var factKeywordGroups = [][]string{
	budgetKeywords,
	deliveryAddressKeywords,
	deliveryTermKeywords,
	paymentKeywords,
	shippingAddressKeywords,
	deliveryScheduleKeywords,
	totalWeightKeywords,
	totalVolumeKeywords,
	vehicleTypeKeywords,
	vehicleCountKeywords,
	tripCountKeywords,
	loadingKeywords,
	unloadingKeywords,
	manipulatorKeywords,
	accessKeywords,
	specialTransportKeywords,
	timeRestrictionKeywords,
	paymentDeferralKeywords,
	logisticsCostKeywords,
	loadingCostKeywords,
	unloadingCostKeywords,
	insuranceCostKeywords,
	platformCommissionKeywords,
	penaltiesKeywords,
	warrantyKeywords,
}

func (s *Service) Extract(_ context.Context, tenderID, text string) domain.ExtractResult {
	lines := logicalLines(text)
	positions := extractPositions(lines)
	result := domain.ExtractResult{
		TenderID:        strings.TrimSpace(tenderID),
		Positions:       positions,
		CustomerBudget:  extractBudget(lines),
		DeliveryAddress: extractDeliveryAddress(lines),
		DeliveryTerm:    extractTextFact(lines, deliveryTermKeywords),
		PaymentTerms:    extractTextFact(lines, paymentKeywords),
	}
	mergeExtendedFacts(&result, lines)
	if len(result.Positions) == 0 {
		result.Warnings = append(result.Warnings, "positions_not_found")
	}
	return result
}

func (s *Service) ExtractDocuments(
	_ context.Context,
	tenderID string,
	documents []domain.SourceDocument,
) domain.ExtractResult {
	result := domain.ExtractResult{
		TenderID:  strings.TrimSpace(tenderID),
		Positions: []domain.Position{},
	}
	for _, document := range documents {
		lines := logicalLines(document.Text)
		if len(lines) == 0 {
			continue
		}
		roleHint := documentRole(document)
		documentUsed := false
		for _, section := range splitDocumentSections(lines) {
			capabilities := detectSectionCapabilities(document, roleHint, section)
			positions := make([]domain.Position, 0)
			switch {
			case capabilities.positions:
				positions = extractStrictPositions(section)
			case capabilities.contractSpecifications:
				positions = extractContractSpecificationPositions(section)
			}
			if capabilities.positions && roleHint == "positions" {
				positions = mergeStandaloneSpecifications(positions, extractStandalonePositionSpecifications(document.Filename, section))
			}
			for index := range positions {
				positions[index].Source = document.Filename + ": " + positions[index].Source
			}
			result.Positions = append(result.Positions, positions...)
			documentUsed = len(positions) > 0 || documentUsed
			if capabilities.facts {
				documentUsed = mergeDocumentFacts(&result, section) || documentUsed
			}
		}
		if documentUsed {
			result.DocumentsUsed = appendUnique(result.DocumentsUsed, document.Filename)
		}
	}
	result.Positions = deduplicatePositions(result.Positions)
	if len(result.Positions) == 0 {
		result.Warnings = append(result.Warnings, "positions_not_found")
	}
	return result
}

type sectionCapabilities struct {
	positions              bool
	contractSpecifications bool
	facts                  bool
}

func splitDocumentSections(lines []string) [][]string {
	sections := make([][]string, 0)
	current := make([]string, 0)
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") && len(current) > 0 {
			sections = append(sections, current)
			current = make([]string, 0)
		}
		current = append(current, line)
	}
	if len(current) > 0 {
		sections = append(sections, current)
	}
	if len(sections) == 0 && len(lines) > 0 {
		return [][]string{lines}
	}
	return sections
}

func detectSectionCapabilities(document domain.SourceDocument, roleHint string, lines []string) sectionCapabilities {
	normalized := normalizeLabel(strings.Join(lines, " "))
	technicalSection := containsAny(
		normalized,
		"техническое задание",
		"технические требования",
		"описание объекта закупки",
		"спецификация товара",
		"спецификация поставки",
		"перечень товаров",
		"перечень материалов",
		"ведомость объемов",
		"ведомость объёмов",
	)
	priceSection := containsAny(normalized, "расчет нмц", "расчёт нмц", "обоснование цены", "коммерческое предложение", "сметный расчет", "сметный расчёт")
	contractSection := containsAny(
		normalized,
		"проект договора",
		"проект контракта",
		"предмет договора",
		"предмет контракта",
		"цена договора порядок и срок оплаты",
		"цена контракта порядок и срок оплаты",
	)
	capabilities := sectionCapabilities{
		positions:              roleHint == "positions" || roleHint == "prices" || technicalSection || priceSection || hasStrongPositionTable(lines),
		contractSpecifications: roleHint == "contract" || contractSection,
		facts:                  roleHint != "skip" || contractSection || technicalSection || hasKnownFactSignal(lines),
	}
	if strings.EqualFold(document.Category, "notice") {
		capabilities.facts = capabilities.facts || hasKnownFactSignal(lines)
	}
	return capabilities
}

func hasStrongPositionTable(lines []string) bool {
	for _, line := range lines {
		if !isMarkdownRow(line) {
			continue
		}
		columns, ok := detectTableHeader(markdownCells(line))
		if !ok {
			continue
		}
		if columns.unitPrice >= 0 || columns.totalPrice >= 0 {
			return true
		}
		if columns.unit < 0 {
			continue
		}
		for _, header := range columns.extras {
			normalized := normalizeLabel(header)
			if containsAny(normalized, "характерист", "описание", "марка", "модель", "сорт", "размер", "гост", "материал") {
				return true
			}
		}
	}
	return false
}

func hasKnownFactSignal(lines []string) bool {
	for _, line := range lines {
		for _, keywords := range factKeywordGroups {
			if factLabelNearStart(line, keywords) {
				return true
			}
		}
		normalized := normalizeLabel(line)
		if containsAny(normalized, append(append(append(append([]string{}, transportLineMarkers...), handlingLineMarkers...), qualityDocumentsLineMarkers...), priceInclusionLineMarkers...)...) {
			return true
		}
	}
	return false
}

func mergeDocumentFacts(result *domain.ExtractResult, lines []string) bool {
	changed := false
	var fieldChanged bool
	result.DeliveryAddress, fieldChanged = chooseFactWithChange(result.DeliveryAddress, extractDeliveryAddress(lines))
	changed = changed || fieldChanged
	result.DeliveryTerm, fieldChanged = chooseFactWithChange(result.DeliveryTerm, extractTextFact(lines, deliveryTermKeywords))
	changed = changed || fieldChanged
	result.PaymentTerms, fieldChanged = chooseFactWithChange(result.PaymentTerms, extractTextFact(lines, paymentKeywords))
	changed = changed || fieldChanged
	return mergeExtendedFacts(result, lines) || changed
}

func mergeStandaloneSpecifications(positions, specifications []domain.Position) []domain.Position {
	if len(specifications) == 0 {
		return positions
	}
	// A numbered file often contains one short item table followed by a separate
	// characteristic table. They describe the same item and must not become two
	// public materials.
	if len(positions) == 1 {
		specification := specifications[0]
		if positions[0].DocumentPositionNumber == 0 {
			positions[0].DocumentPositionNumber = specification.DocumentPositionNumber
		}
		for _, characteristic := range specification.Characteristics {
			appendPositionCharacteristic(&positions[0], characteristic.Name, characteristic.Value)
		}
		finalizePosition(&positions[0])
		return positions
	}
	return append(positions, specifications...)
}

func mergeExtendedFacts(result *domain.ExtractResult, lines []string) bool {
	changed := false
	merge := func(target **domain.TextFact, keywords []string) {
		var fieldChanged bool
		*target, fieldChanged = chooseFactWithChange(*target, extractTextFact(lines, keywords))
		changed = changed || fieldChanged
	}
	merge(&result.ShippingAddress, shippingAddressKeywords)
	merge(&result.DeliverySchedule, deliveryScheduleKeywords)
	merge(&result.TotalWeight, totalWeightKeywords)
	merge(&result.TotalVolume, totalVolumeKeywords)
	merge(&result.VehicleType, vehicleTypeKeywords)
	merge(&result.VehicleCount, vehicleCountKeywords)
	merge(&result.TripCount, tripCountKeywords)
	merge(&result.LoadingTerms, loadingKeywords)
	merge(&result.UnloadingTerms, unloadingKeywords)
	merge(&result.Manipulator, manipulatorKeywords)
	merge(&result.AccessRequirements, accessKeywords)
	merge(&result.SpecialTransport, specialTransportKeywords)
	merge(&result.TimeRestrictions, timeRestrictionKeywords)
	merge(&result.PaymentDeferral, paymentDeferralKeywords)
	merge(&result.LogisticsCost, logisticsCostKeywords)
	merge(&result.LoadingCost, loadingCostKeywords)
	merge(&result.UnloadingCost, unloadingCostKeywords)
	merge(&result.InsuranceCost, insuranceCostKeywords)
	merge(&result.PlatformCommission, platformCommissionKeywords)
	merge(&result.Penalties, penaltiesKeywords)
	merge(&result.WarrantyTerms, warrantyKeywords)
	mergeLine := func(target **domain.TextFact, markers []string) {
		var fieldChanged bool
		*target, fieldChanged = chooseFactWithChange(*target, extractMatchingLineFact(lines, markers))
		changed = changed || fieldChanged
	}
	mergeLine(&result.TransportTerms, transportLineMarkers)
	mergeLine(&result.DeliverySchedule, oneTimeDeliveryLineMarkers)
	mergeLine(&result.TimeRestrictions, deliveryTimeLineMarkers)
	mergeLine(&result.QualityDocuments, qualityDocumentsLineMarkers)
	mergeLine(&result.ProductionRequirements, productionRequirementsLineMarkers)
	mergeLine(&result.PaymentTerms, directPaymentLineMarkers)
	if inclusion := extractMatchingLineFact(lines, priceInclusionLineMarkers); inclusion != nil {
		normalized := normalizeLabel(inclusion.Value)
		mergeIncludedCost := func(target **domain.TextFact, applies bool) {
			if !applies {
				return
			}
			var inclusionChanged bool
			*target, inclusionChanged = chooseFactWithChange(*target, inclusion)
			changed = changed || inclusionChanged
		}
		mergeIncludedCost(&result.LogisticsCost, containsAny(normalized, "перевозк", "доставк", "транспорт"))
		mergeIncludedCost(&result.LoadingCost, strings.Contains(normalized, "погрузк"))
		mergeIncludedCost(&result.UnloadingCost, strings.Contains(normalized, "разгрузк"))
		mergeIncludedCost(&result.InsuranceCost, strings.Contains(normalized, "страхован"))
	}
	handling := extractMatchingLineFact(lines, handlingLineMarkers)
	var fieldChanged bool
	result.LoadingTerms, fieldChanged = chooseHandlingFact(result.LoadingTerms, handling)
	changed = changed || fieldChanged
	result.UnloadingTerms, fieldChanged = chooseHandlingFact(result.UnloadingTerms, handling)
	changed = changed || fieldChanged
	return changed
}

func chooseHandlingFact(current, candidate *domain.TextFact) (*domain.TextFact, bool) {
	if candidate == nil || !validHandlingFact(candidate.Value) {
		return current, false
	}
	if current == nil || handlingFactScore(candidate.Value) > handlingFactScore(current.Value) || (handlingFactScore(candidate.Value) == handlingFactScore(current.Value) && len([]rune(candidate.Value)) > len([]rune(current.Value))) {
		return candidate, candidate != current
	}
	return current, false
}

func validHandlingFact(value string) bool {
	normalized := normalizeLabel(value)
	if containsAny(normalized, "правилами по охране труда", "правила по охране труда", "нормативных документов") {
		return false
	}
	if len([]rune(normalized)) > 500 {
		return false
	}
	return containsAny(
		normalized,
		"осуществляется поставщиком",
		"осуществляются поставщиком",
		"выполняется поставщиком",
		"выполняются поставщиком",
		"силами поставщика",
		"за счет поставщика",
		"за счёт поставщика",
		"включены в цену",
		"включена в цену",
	)
}

func handlingFactScore(value string) int {
	normalized := normalizeLabel(value)
	switch {
	case containsAny(normalized, "осуществляются поставщиком", "осуществляется поставщиком", "силами поставщика", "за счет поставщика"):
		return 3
	case containsAny(normalized, "цена товара", "с учетом", "включены в цену", "транспортных расходов"):
		return 1
	default:
		return 2
	}
}

type tableColumns struct {
	name       int
	quantity   int
	unit       int
	unitPrice  int
	totalPrice int
	extras     map[int]string
}

type verticalTableColumns struct {
	positionNumber     int
	name               int
	brand              int
	characteristic     int
	characteristicUnit int
	value              int
	unitPrice          int
	totalPrice         int
}

type verticalPositionBuilder struct {
	position         domain.Position
	quantityPriority int
}

func emptyTableColumns() tableColumns {
	return tableColumns{name: -1, quantity: -1, unit: -1, unitPrice: -1, totalPrice: -1, extras: make(map[int]string)}
}

func emptyVerticalTableColumns() verticalTableColumns {
	return verticalTableColumns{
		positionNumber:     -1,
		name:               -1,
		brand:              -1,
		characteristic:     -1,
		characteristicUnit: -1,
		value:              -1,
		unitPrice:          -1,
		totalPrice:         -1,
	}
}

func extractPositions(lines []string) []domain.Position {
	positions := make([]domain.Position, 0)
	columns := emptyTableColumns()
	hasHeader := false

	for _, line := range lines {
		if isMarkdownRow(line) {
			cells := markdownCells(line)
			if isMarkdownSeparator(cells) {
				continue
			}
			if detected, ok := detectTableHeader(cells); ok {
				columns = detected
				hasHeader = true
				continue
			}
			if hasHeader {
				if position, ok := positionFromTable(cells, columns, line); ok {
					positions = append(positions, position)
				}
				continue
			}
			if position, ok := positionFromLooseTable(cells, line); ok {
				positions = append(positions, position)
			}
			continue
		}

		hasHeader = false
		columns = emptyTableColumns()
		if position, ok := positionFromLine(line); ok {
			positions = append(positions, position)
		}
	}

	return deduplicatePositions(positions)
}

func extractStrictPositions(lines []string) []domain.Position {
	positions := make([]domain.Position, 0)
	columns := emptyTableColumns()
	hasHeader := false
	currentLot := 0
	for _, line := range lines {
		if !isMarkdownRow(line) {
			if lotNumber := extractLotNumber(line); lotNumber > 0 {
				currentLot = lotNumber
			}
			hasHeader = false
			columns = emptyTableColumns()
			continue
		}
		cells := markdownCells(line)
		if isMarkdownSeparator(cells) {
			continue
		}
		if detected, ok := detectTableHeader(cells); ok {
			columns = detected
			hasHeader = true
			continue
		}
		if looksLikeTableHeader(cells) {
			hasHeader = false
			columns = emptyTableColumns()
			continue
		}
		if !hasHeader {
			continue
		}
		position, ok := positionFromTable(cells, columns, line)
		if !ok || position.Quantity <= 0 || (position.Unit == "" && position.UnitPrice == nil) {
			continue
		}
		position.LotNumber = currentLot
		positions = append(positions, position)
	}
	positions = append(positions, extractVerticalPositions(lines)...)
	return deduplicatePositions(positions)
}

func extractContractSpecificationPositions(lines []string) []domain.Position {
	positions := make([]domain.Position, 0)
	columns := emptyTableColumns()
	hasStrongHeader := false
	currentLot := 0
	for _, line := range lines {
		if !isMarkdownRow(line) {
			if lotNumber := extractLotNumber(line); lotNumber > 0 {
				currentLot = lotNumber
			}
			hasStrongHeader = false
			columns = emptyTableColumns()
			continue
		}
		cells := markdownCells(line)
		if isMarkdownSeparator(cells) {
			continue
		}
		if detected, ok := detectTableHeader(cells); ok {
			columns = detected
			hasStrongHeader = detected.unitPrice >= 0 || detected.totalPrice >= 0 || contractHeaderHasSpecification(detected)
			continue
		}
		if looksLikeTableHeader(cells) {
			hasStrongHeader = false
			columns = emptyTableColumns()
			continue
		}
		if !hasStrongHeader {
			continue
		}
		position, ok := positionFromTable(cells, columns, line)
		if !ok || position.Quantity <= 0 || (position.Unit == "" && position.UnitPrice == nil) {
			continue
		}
		position.LotNumber = currentLot
		positions = append(positions, position)
	}
	return deduplicatePositions(positions)
}

func extractStandalonePositionSpecifications(filename string, lines []string) []domain.Position {
	positionNumbers := positionNumbersFromFilename(filename)
	if len(positionNumbers) == 0 {
		return nil
	}
	characteristics := make([]domain.PositionCharacteristic, 0)
	positionName := documentSubject(lines)
	for _, line := range lines {
		if !isMarkdownRow(line) {
			continue
		}
		cells := markdownCells(line)
		if isMarkdownSeparator(cells) || len(cells) < 2 {
			continue
		}
		labelIndex := 0
		valueIndex := 1
		if len(cells) >= 3 {
			if _, ok := firstNumber(cells[0]); ok && len([]rune(normalizeLabel(cells[0]))) <= 4 {
				labelIndex = 1
				valueIndex = 2
			}
		}
		label := cleanTableValue(cells[labelIndex])
		value := cleanTableValue(strings.Join(cells[valueIndex:], " "))
		normalizedLabel := normalizeLabel(label)
		if label == "" || normalizedLabel == "" || len([]rune(normalizedLabel)) > 120 || !usefulCharacteristicValue(value) || containsAny(
			normalizedLabel,
			"п п", "номер позиции", "значение показателя", "контактная информация", "спецификация", "технические требования", "объект назначения",
		) {
			continue
		}
		if containsAny(normalizedLabel, "наименование товара", "наименование продукции", "наименование позиции") {
			positionName = value
			continue
		}
		characteristics = append(characteristics, domain.PositionCharacteristic{Name: label, Value: value})
	}
	if len(characteristics) == 0 {
		return nil
	}
	positions := make([]domain.Position, 0, len(positionNumbers))
	for _, number := range positionNumbers {
		position := domain.Position{
			Name:                   positionName,
			Category:               classify(positionName),
			Source:                 filename,
			DocumentPositionNumber: number,
			Characteristics:        append([]domain.PositionCharacteristic(nil), characteristics...),
		}
		finalizePosition(&position)
		positions = append(positions, position)
	}
	return positions
}

func documentSubject(lines []string) string {
	for _, line := range lines {
		if isMarkdownRow(line) {
			continue
		}
		cleaned := strings.TrimSpace(markdownMarker.ReplaceAllString(line, ""))
		lower := strings.ToLower(cleaned)
		for _, marker := range []string{"предмет закупки", "опросный лист на"} {
			position := strings.Index(lower, marker)
			if position < 0 {
				continue
			}
			value := strings.TrimSpace(strings.Trim(cleaned[position+len(marker):], ":;-–—"))
			if validDocumentSubject(value) {
				return value
			}
		}
	}
	for _, line := range lines {
		if isMarkdownRow(line) {
			continue
		}
		candidate := strings.TrimSpace(markdownMarker.ReplaceAllString(line, ""))
		if validDocumentSubject(candidate) {
			return candidate
		}
	}
	return ""
}

func validDocumentSubject(value string) bool {
	normalized := normalizeLabel(value)
	if len([]rune(normalized)) < 5 || len([]rune(normalized)) > 180 {
		return false
	}
	return !containsAny(
		normalized,
		"утверждаю", "технические требования", "характеристики", "контактная информация",
		"организация", "приложение", "комплект документации", "должность", "дата", "опросный лист",
	)
}

func usefulCharacteristicValue(value string) bool {
	normalized := normalizeLabel(value)
	return normalized != "" && normalized != "нет" && normalized != "не указано" && !containsAny(normalized, "значение показателя", "характеристика товара")
}

func positionNumbersFromFilename(filename string) []int {
	match := positionFilePattern.FindStringSubmatch(strings.ToLower(filename))
	if len(match) < 2 {
		return nil
	}
	result := make([]int, 0)
	for _, value := range regexp.MustCompile(`\d+`).FindAllString(match[1], -1) {
		number, _ := strconv.Atoi(value)
		if number > 0 {
			result = append(result, number)
		}
	}
	return result
}

func contractHeaderHasSpecification(columns tableColumns) bool {
	for _, header := range columns.extras {
		normalized := normalizeLabel(header)
		if containsAny(normalized, "характеристик", "гост", "марка", "сорт", "размер", "толщина") {
			return true
		}
	}
	return false
}

func extractVerticalPositions(lines []string) []domain.Position {
	columns := emptyVerticalTableColumns()
	hasHeader := false
	currentLot := 0
	builders := make(map[string]*verticalPositionBuilder)
	order := make([]string, 0)

	for _, line := range lines {
		if !isMarkdownRow(line) {
			if lotNumber := extractLotNumber(line); lotNumber > 0 {
				currentLot = lotNumber
			}
			hasHeader = false
			columns = emptyVerticalTableColumns()
			continue
		}
		cells := markdownCells(line)
		if isMarkdownSeparator(cells) {
			continue
		}
		if detected, ok := detectVerticalTableHeader(cells); ok {
			columns = detected
			hasHeader = true
			continue
		}
		if !hasHeader || columns.name >= len(cells) {
			continue
		}

		name := cleanVerticalPositionName(cells[columns.name])
		if !validPositionName(name) {
			continue
		}
		key := verticalPositionKey(cells, columns, currentLot, name)
		builder, exists := builders[key]
		if !exists {
			documentPositionNumber := 0
			if columns.positionNumber >= 0 && columns.positionNumber < len(cells) {
				if parsed, ok := firstNumber(cells[columns.positionNumber]); ok {
					documentPositionNumber = int(parsed)
				}
			}
			builder = &verticalPositionBuilder{position: domain.Position{
				Name: name, Category: classify(name), LotNumber: currentLot, DocumentPositionNumber: documentPositionNumber, Source: line,
			}}
			builders[key] = builder
			order = append(order, key)
		}

		if builder.position.UnitPrice == nil && columns.unitPrice >= 0 && columns.unitPrice < len(cells) {
			builder.position.UnitPrice = positiveNumberPointer(cells[columns.unitPrice])
		}
		if builder.position.TotalPrice == nil && columns.totalPrice >= 0 && columns.totalPrice < len(cells) {
			builder.position.TotalPrice = positiveNumberPointer(cells[columns.totalPrice])
		}
		if columns.brand >= 0 && columns.brand < len(cells) {
			brand := cleanTableValue(cells[columns.brand])
			if brand != "" {
				appendPositionCharacteristic(&builder.position, "Товарный знак", brand)
			}
		}
		if columns.characteristic >= len(cells) || columns.value >= len(cells) {
			continue
		}
		characteristic := cleanTableValue(cells[columns.characteristic])
		value := cleanTableValue(cells[columns.value])
		unit := ""
		if columns.characteristicUnit >= 0 && columns.characteristicUnit < len(cells) {
			unit = cleanTableValue(cells[columns.characteristicUnit])
		}
		if characteristic == "" || value == "" {
			continue
		}
		fullValue := strings.TrimSpace(value + " " + unit)
		priority := quantityCharacteristicPriority(characteristic)
		if priority < 2 {
			appendPositionCharacteristic(&builder.position, characteristic, fullValue)
		}
		if priority > 0 && priority >= builder.quantityPriority {
			if quantity, ok := firstNumber(value); ok {
				builder.position.Quantity = quantity
				builder.position.Unit = normalizeUnit(unit)
				builder.quantityPriority = priority
			}
		}
	}

	positions := make([]domain.Position, 0, len(order))
	for _, key := range order {
		position := builders[key].position
		if position.Quantity <= 0 && len(position.Characteristics) == 0 && position.UnitPrice == nil && position.TotalPrice == nil {
			continue
		}
		finalizePosition(&position)
		positions = append(positions, position)
	}
	return positions
}

func detectVerticalTableHeader(cells []string) (verticalTableColumns, bool) {
	columns := emptyVerticalTableColumns()
	for index, cell := range cells {
		value := normalizeLabel(cell)
		switch {
		case columns.positionNumber == -1 && containsAny(value, "п п", "номер позиции", "позиция"):
			columns.positionNumber = index
		case columns.name == -1 && isPositionNameHeader(value):
			columns.name = index
		case columns.brand == -1 && containsAny(value, "товарный знак", "бренд", "производитель"):
			columns.brand = index
		case columns.unitPrice == -1 && strings.Contains(value, "цена") && !strings.Contains(value, "сумма"):
			columns.unitPrice = index
		case columns.totalPrice == -1 && containsAny(value, "сумма", "общая стоимость", "итого", "всего затрат"):
			columns.totalPrice = index
		case columns.characteristicUnit == -1 && containsAny(value, "ед изм показателя", "единица измерения показателя"):
			columns.characteristicUnit = index
		case columns.value == -1 && containsAny(value, "значение показателя", "значения показателя"):
			columns.value = index
		case columns.characteristic == -1 && containsAny(value, "показатель товара", "наименование показателя", "характеристика товара"):
			columns.characteristic = index
		}
	}
	return columns, columns.name >= 0 && columns.characteristic >= 0 && columns.value >= 0
}

func verticalPositionKey(cells []string, columns verticalTableColumns, lotNumber int, name string) string {
	positionNumber := ""
	if columns.positionNumber >= 0 && columns.positionNumber < len(cells) {
		positionNumber = normalizeLabel(cells[columns.positionNumber])
	}
	if positionNumber == "" {
		positionNumber = normalizeLabel(name)
	}
	return strconv.Itoa(lotNumber) + "|" + positionNumber
}

func cleanVerticalPositionName(value string) string {
	value = htmlCommentPattern.ReplaceAllString(value, " ")
	value = okpdCodePattern.ReplaceAllString(value, " ")
	return cleanName(strings.Join(strings.Fields(value), " "))
}

func cleanTableValue(value string) string {
	value = htmlCommentPattern.ReplaceAllString(value, " ")
	value = markdownMarker.ReplaceAllString(value, "")
	value = strings.TrimSpace(strings.Trim(value, "|:;-–—"))
	if value == "-" || value == "—" {
		return ""
	}
	return strings.Join(strings.Fields(value), " ")
}

func appendPositionCharacteristic(position *domain.Position, name, value string) {
	name = strings.TrimSpace(name)
	value = strings.TrimSpace(value)
	if name == "" || value == "" {
		return
	}
	for _, characteristic := range position.Characteristics {
		if normalizeLabel(characteristic.Name) == normalizeLabel(name) && characteristic.Value == value {
			return
		}
	}
	position.Characteristics = append(position.Characteristics, domain.PositionCharacteristic{Name: name, Value: value})
}

func quantityCharacteristicPriority(value string) int {
	normalized := normalizeLabel(value)
	if !strings.HasPrefix(normalized, "количество") {
		return 0
	}
	if normalized == "количество" || containsAny(normalized, "всего", "общее количество") {
		return 2
	}
	return 1
}

func extractLotNumber(value string) int {
	match := lotHeadingPattern.FindStringSubmatch(value)
	if len(match) < 2 {
		return 0
	}
	number, _ := strconv.Atoi(match[1])
	return number
}

func detectTableHeader(cells []string) (tableColumns, bool) {
	columns := emptyTableColumns()
	for _, cell := range cells {
		value := normalizeLabel(cell)
		if containsAny(value, "значение показателя", "наименование показателя") {
			return columns, false
		}
	}
	for index, cell := range cells {
		value := normalizeLabel(cell)
		switch {
		case columns.name == -1 && isPositionNameHeader(value):
			columns.name = index
		case columns.quantity == -1 && containsAny(value, "количество", "кол во", "объем", "объём"):
			columns.quantity = index
		case columns.unit == -1 && !containsAny(value, "цена", "стоимость") && containsAny(value, "ед изм", "ед изме", "единица измерения", "единица"):
			columns.unit = index
		case columns.unitPrice == -1 && strings.Contains(value, "цена") && !strings.Contains(value, "сумма"):
			columns.unitPrice = index
		case columns.totalPrice == -1 && containsAny(value, "сумма", "общая стоимость", "итого", "всего затрат"):
			columns.totalPrice = index
		case strings.Contains(value, "стоимость") && columns.totalPrice == -1:
			columns.totalPrice = index
		}
	}
	// In price-calculation spreadsheets these final columns contain the
	// published calculation. Prefer them to earlier service columns that merely
	// include the words "цена" or "стоимость".
	for index, cell := range cells {
		value := normalizeLabel(cell)
		if value == "средняя" || value == "средняя цена" || value == "средняя цена за единицу" {
			columns.unitPrice = index
		}
		if value == "стоимость" || value == "итоговая стоимость" || value == "общая стоимость" {
			columns.totalPrice = index
		}
		if strings.Contains(value, "всего затрат") {
			columns.totalPrice = index
		}
	}
	if columns.name >= 0 && columns.quantity >= 0 {
		for index, cell := range cells {
			if index == columns.name || index == columns.quantity || index == columns.unit || index == columns.unitPrice || index == columns.totalPrice {
				continue
			}
			header := strings.TrimSpace(markdownMarker.ReplaceAllString(cell, ""))
			normalized := normalizeLabel(header)
			if header == "" || containsAny(normalized, "п п", "пп", "номер", "позиция") || normalized == "" || normalized == "n" {
				continue
			}
			columns.extras[index] = header
		}
	}
	return columns, columns.name >= 0 && columns.quantity >= 0
}

func looksLikeTableHeader(cells []string) bool {
	signals := 0
	for _, cell := range cells {
		value := normalizeLabel(cell)
		switch {
		case isPositionNameHeader(value):
			signals++
		case containsAny(value, "наименование показателя", "значение показателя"):
			signals++
		case value == "количество" || value == "кол во" || value == "количество всего":
			signals++
		case value == "единица измерения" || value == "ед изм" || strings.HasPrefix(value, "ед изме"):
			signals++
		}
	}
	return signals >= 2
}

func positionFromTable(cells []string, columns tableColumns, source string) (domain.Position, bool) {
	if columns.name >= len(cells) {
		return domain.Position{}, false
	}
	name := cleanName(cells[columns.name])
	if !validPositionName(name) {
		return domain.Position{}, false
	}

	var quantity float64
	unit := ""
	if columns.quantity >= 0 && columns.quantity < len(cells) {
		quantity, _ = firstNumber(cells[columns.quantity])
		if match := quantityPattern.FindStringSubmatch(cells[columns.quantity]); match != nil {
			unit = normalizeUnit(namedMatch(quantityPattern, match, "unit"))
		}
	}
	if columns.unit >= 0 && columns.unit < len(cells) {
		unit = normalizeUnit(cells[columns.unit])
	}

	position := domain.Position{Name: name, Category: classify(name), Quantity: quantity, Unit: unit, Source: source}
	for index, header := range columns.extras {
		if index >= len(cells) {
			continue
		}
		value := strings.TrimSpace(markdownMarker.ReplaceAllString(cells[index], ""))
		if value == "" || value == "-" || value == "—" {
			continue
		}
		position.Characteristics = append(position.Characteristics, expandedTableCharacteristics(header, value)...)
	}
	if columns.unitPrice >= 0 && columns.unitPrice < len(cells) {
		position.UnitPrice = positiveNumberPointer(cells[columns.unitPrice])
	}
	if columns.totalPrice >= 0 && columns.totalPrice < len(cells) {
		position.TotalPrice = positiveNumberPointer(cells[columns.totalPrice])
	}
	finalizePosition(&position)
	return position, true
}

func positionFromLooseTable(cells []string, source string) (domain.Position, bool) {
	for index, cell := range cells {
		match := quantityPattern.FindStringSubmatch(cell)
		if match == nil {
			continue
		}
		quantity, ok := parseNumber(namedMatch(quantityPattern, match, "qty"))
		if !ok {
			continue
		}
		name := nearestName(cells, index)
		if !validName(name) {
			continue
		}
		position := domain.Position{
			Name:     name,
			Category: classify(name),
			Quantity: quantity,
			Unit:     normalizeUnit(namedMatch(quantityPattern, match, "unit")),
			Source:   source,
		}
		finalizePosition(&position)
		return position, true
	}

	for index := 0; index+1 < len(cells); index++ {
		quantity, ok := exactNumber(cells[index])
		if !ok || normalizeUnit(cells[index+1]) == "" {
			continue
		}
		name := nearestName(cells, index)
		if !validName(name) {
			continue
		}
		position := domain.Position{
			Name:     name,
			Category: classify(name),
			Quantity: quantity,
			Unit:     normalizeUnit(cells[index+1]),
			Source:   source,
		}
		finalizePosition(&position)
		return position, true
	}
	return domain.Position{}, false
}

func positionFromLine(line string) (domain.Position, bool) {
	matchIndex := quantityPattern.FindStringSubmatchIndex(line)
	if matchIndex == nil {
		return domain.Position{}, false
	}
	match := quantityPattern.FindStringSubmatch(line)
	quantity, ok := parseNumber(namedMatch(quantityPattern, match, "qty"))
	if !ok {
		return domain.Position{}, false
	}
	name := cleanName(line[:matchIndex[0]])
	if !validName(name) {
		return domain.Position{}, false
	}
	position := domain.Position{
		Name:     name,
		Category: classify(name),
		Quantity: quantity,
		Unit:     normalizeUnit(namedMatch(quantityPattern, match, "unit")),
		Source:   line,
	}
	lower := strings.ToLower(line)
	amounts := moneyAmounts(line)
	if len(amounts) > 0 && containsAny(lower, "цена за", "за единицу", "цена ед") {
		position.UnitPrice = &amounts[0]
	}
	if len(amounts) > 0 && containsAny(lower, "сумма", "итого", "общая стоимость") {
		position.TotalPrice = &amounts[len(amounts)-1]
	}
	finalizePosition(&position)
	return position, true
}

func finalizePosition(position *domain.Position) {
	missing := make([]string, 0, 2)
	if position.Quantity <= 0 {
		missing = append(missing, "quantity")
	}
	if position.Unit == "" {
		missing = append(missing, "unit")
	}
	position.MissingFields = missing
	if len(missing) == 0 {
		position.Status = "complete"
	} else {
		position.Status = "incomplete"
	}
}

func extractBudget(lines []string) *domain.MoneyFact {
	for index, line := range lines {
		lower := strings.ToLower(line)
		if !containsAny(lower, budgetKeywords...) {
			continue
		}
		if amount, ok := firstMoneyOrNumber(valueAfterLabel(line, budgetKeywords)); ok {
			return &domain.MoneyFact{Amount: amount, Currency: "RUB", Source: line}
		}
		if index+1 < len(lines) {
			if amount, ok := firstMoneyOrNumber(lines[index+1]); ok {
				return &domain.MoneyFact{Amount: amount, Currency: "RUB", Source: line + " " + lines[index+1]}
			}
		}
	}
	return nil
}

func extractTextFact(lines, keywords []string) *domain.TextFact {
	for index, line := range lines {
		if !factLabelNearStart(line, keywords) || rejectedFactContext(line, keywords) {
			continue
		}
		if isMarkdownRow(line) {
			cells := markdownCells(line)
			for cellIndex, cell := range cells {
				if !factCellLabel(cell, keywords) {
					continue
				}
				if looksLikeTableHeader(cells) {
					if fact := factBelowTableHeader(lines, index, cellIndex, keywords); fact != nil {
						return fact
					}
					continue
				}
				for valueIndex := cellIndex + 1; valueIndex < len(cells); valueIndex++ {
					value := cleanFactValue(cells[valueIndex])
					if usefulFactForKeywords(value, keywords) {
						if !factAppearsTruncated(value, keywords) {
							return &domain.TextFact{Value: value, Source: line}
						}
						if index+1 < len(lines) && !startsWithDifferentFactLabel(lines[index+1], keywords) {
							continuation := cleanFactValue(strings.Join(markdownCells(lines[index+1]), " "))
							if continuation == "" {
								continuation = cleanFactValue(lines[index+1])
							}
							combined := strings.TrimSpace(value + " " + continuation)
							if usefulFactForKeywords(combined, keywords) && !factAppearsTruncated(combined, keywords) {
								return &domain.TextFact{Value: combined, Source: line + " " + lines[index+1]}
							}
						}
					}
				}
			}
			continue
		}
		value := valueAfterLabel(line, keywords)
		value = cleanFactValue(value)
		if usefulFactForKeywords(value, keywords) {
			if !factAppearsTruncated(value, keywords) {
				return &domain.TextFact{Value: value, Source: line}
			}
			if index+1 < len(lines) && !rejectedFactContext(lines[index+1], keywords) && !startsWithDifferentFactLabel(lines[index+1], keywords) {
				nextValue := cleanFactValue(lines[index+1])
				combined := strings.TrimSpace(value + " " + nextValue)
				if usefulFactForKeywords(combined, keywords) && !factAppearsTruncated(combined, keywords) {
					return &domain.TextFact{Value: combined, Source: line + " " + lines[index+1]}
				}
			}
			continue
		}
		if index+1 < len(lines) && !rejectedFactContext(lines[index+1], keywords) && !startsWithDifferentFactLabel(lines[index+1], keywords) {
			nextValue := cleanFactValue(lines[index+1])
			if usefulFactForKeywords(nextValue, keywords) {
				if !factAppearsTruncated(nextValue, keywords) {
					return &domain.TextFact{Value: nextValue, Source: line + " " + lines[index+1]}
				}
				if index+2 < len(lines) && !rejectedFactContext(lines[index+2], keywords) && !startsWithDifferentFactLabel(lines[index+2], keywords) {
					continuation := cleanFactValue(lines[index+2])
					combined := strings.TrimSpace(nextValue + " " + continuation)
					if usefulFactForKeywords(combined, keywords) && !factAppearsTruncated(combined, keywords) {
						return &domain.TextFact{Value: combined, Source: line + " " + lines[index+1] + " " + lines[index+2]}
					}
				}
			}
		}
	}
	return nil
}

func factBelowTableHeader(lines []string, headerIndex, columnIndex int, keywords []string) *domain.TextFact {
	const maxRowsToInspect = 4
	for index := headerIndex + 1; index < len(lines) && index <= headerIndex+maxRowsToInspect; index++ {
		if !isMarkdownRow(lines[index]) {
			continue
		}
		cells := markdownCells(lines[index])
		if isMarkdownSeparator(cells) || columnIndex >= len(cells) {
			continue
		}
		value := cleanFactValue(cells[columnIndex])
		if factLabelNearStart(value, keywords) || startsWithDifferentFactLabel(value, keywords) {
			continue
		}
		if usefulFactForKeywords(value, keywords) && !factAppearsTruncated(value, keywords) {
			return &domain.TextFact{Value: value, Source: lines[headerIndex] + " " + lines[index]}
		}
	}
	return nil
}

func factAppearsTruncated(value string, keywords []string) bool {
	isPayment := false
	for _, keyword := range keywords {
		isPayment = isPayment || strings.Contains(normalizeLabel(keyword), "оплат")
	}
	if !isPayment {
		return false
	}
	words := strings.Fields(normalizeLabel(value))
	if len(words) == 0 {
		return true
	}
	switch words[len(words)-1] {
	case "получения", "предоставления", "представления", "направления", "передачи", "и", "или", "после", "до", "при":
		return true
	default:
		return false
	}
}

func usefulFactForKeywords(value string, keywords []string) bool {
	if !usefulFactValue(value) {
		return false
	}
	normalized := normalizeLabel(value)
	isPayment := false
	isDeliveryTerm := false
	isPenalty := false
	isWarranty := false
	for _, keyword := range keywords {
		normalizedKeyword := normalizeLabel(keyword)
		isPayment = isPayment || containsAny(normalizedKeyword, "оплат")
		isDeliveryTerm = isDeliveryTerm || containsAny(normalizedKeyword, "срок поставки", "период поставки", "срок доставки")
		isPenalty = isPenalty || containsAny(normalizedKeyword, "штраф", "пени")
		isWarranty = isWarranty || containsAny(normalizedKeyword, "гарантийн")
	}
	if isPayment {
		if strings.HasPrefix(normalized, "и ") || !containsAny(normalized, "дн", "после", "аванс", "оплат", "перечисл", "прием", "приём", "поставк", "счет", "счёт") {
			return false
		}
	}
	if isDeliveryTerm {
		if containsAny(normalized, "предмет закупки", "наименование закупки") {
			return false
		}
		if !containsAny(normalized, "дн", "дат", "месяц", "год", "период", "график", "заявк", "в течение", "до ") {
			return false
		}
	}
	if isPenalty {
		if containsAny(normalized, "устанавливается контрактом", "устанавливается договором", "в порядке установленном настоящей статьей") {
			return false
		}
		hasNumber := numberPattern.MatchString(value)
		if !hasNumber && !containsAny(normalized, "процент", "ключевой ставк") {
			return false
		}
	}
	if isWarranty && strings.HasPrefix(normalized, "период времени") {
		return false
	}
	if isWarranty && isGenericDocumentReference(value) {
		return false
	}
	if isWarranty && !containsAny(normalized, "гарант", "качество", "товар", "устран", "замен", "месяц", "год", "лет", "дн", "срок", "пробег", "км") {
		return false
	}
	if isWarranty && ((strings.Contains(normalized, "гарантийн") && strings.Contains(normalized, "удержан")) || strings.HasPrefix(normalized, "начинает течь") || strings.HasPrefix(normalized, "исчисляется") || strings.HasSuffix(normalized, "продолжительностью")) {
		return false
	}
	return true
}

func extractDeliveryAddress(lines []string) *domain.TextFact {
	if direct := extractTextFact(lines, deliveryAddressKeywords); direct != nil && looksLikeDeliveryAddress(direct.Value) {
		return direct
	}
	for _, line := range lines {
		normalized := normalizeLabel(line)
		if !strings.Contains(normalized, "адрес") || !containsAny(normalized, "доставк", "склад покупател", "склада покупател", "склад заказчик", "склада заказчик") {
			continue
		}
		lower := strings.ToLower(line)
		for _, marker := range []string{"по адресу", "адрес:"} {
			position := strings.Index(lower, marker)
			if position < 0 {
				continue
			}
			value := cleanFactValue(line[position+len(marker):])
			if colon := strings.Index(value, ":"); colon >= 0 && containsAny(normalizeLabel(value[:colon]), "местонахождения склада", "склада покупателя", "склада заказчика") {
				value = cleanFactValue(value[colon+1:])
			}
			if looksLikeDeliveryAddress(value) {
				return &domain.TextFact{Value: value, Source: line}
			}
		}
	}
	return nil
}

func isGenericDocumentReference(value string) bool {
	normalized := normalizeLabel(value)
	return containsAny(
		normalized,
		"в соответствии с документац",
		"согласно документац",
		"указано в документац",
		"в соответствии с техническим заданием",
		"в соответствии с тз",
		"согласно тз",
		"указанному в договоре",
		"указано в договоре",
		"указан в договоре",
		"в соответствии со спецификац",
		"в соответствии с условиями технического задания",
	)
}

func looksLikeDeliveryAddress(value string) bool {
	normalized := normalizeLabel(value)
	if isGenericDocumentReference(value) || len([]rune(normalized)) > 350 {
		return false
	}
	return containsAny(
		normalized,
		"область",
		"обл ",
		"город",
		"г ",
		"улица",
		"ул ",
		"проспект",
		"проезд",
		"шоссе",
		"район",
		"республика",
	)
}

func extractMatchingLineFact(lines, markers []string) *domain.TextFact {
	for _, line := range lines {
		normalized := normalizeLabel(line)
		matched := false
		for _, marker := range markers {
			if strings.Contains(normalized, normalizeLabel(marker)) {
				matched = true
				break
			}
		}
		if !matched {
			continue
		}
		value := cleanFactValue(line)
		if usefulFactValue(value) {
			return &domain.TextFact{Value: value, Source: line}
		}
	}
	return nil
}

func factCellLabel(value string, keywords []string) bool {
	normalized := normalizeLabel(value)
	for _, keyword := range keywords {
		label := normalizeLabel(keyword)
		if normalized == label || strings.HasPrefix(normalized, label+" ") {
			return true
		}
	}
	return false
}

func factLabelNearStart(value string, keywords []string) bool {
	if isMarkdownRow(value) {
		for _, cell := range markdownCells(value) {
			if factCellLabel(cell, keywords) {
				return true
			}
		}
		return false
	}
	normalized := normalizeLabel(value)
	for _, keyword := range keywords {
		position := strings.Index(normalized, normalizeLabel(keyword))
		if position >= 0 && position <= 24 {
			return true
		}
	}
	return false
}

func startsWithDifferentFactLabel(value string, currentKeywords []string) bool {
	if factLabelNearStart(value, currentKeywords) {
		return false
	}
	for _, keywords := range factKeywordGroups {
		if factLabelNearStart(value, keywords) {
			return true
		}
	}
	return false
}

func rejectedFactContext(value string, keywords []string) bool {
	normalized := normalizeLabel(value)
	isPayment := false
	isDeliveryTerm := false
	for _, keyword := range keywords {
		normalizedKeyword := normalizeLabel(keyword)
		if normalizedKeyword == "оплата производится" {
			isPayment = true
		}
		if normalizedKeyword == "период поставки" || normalizedKeyword == "срок поставки" {
			isDeliveryTerm = true
		}
	}
	if isDeliveryTerm && containsAny(
		normalized,
		"период поставки временной промежуток",
		"срок поставки временной промежуток",
	) {
		return true
	}
	return isPayment && containsAny(
		normalized,
		"оплата производится поставщиком",
		"оплата поставщиком",
		"поставщик обязуется возместить",
	)
}

func valueAfterLabel(line string, keywords []string) string {
	lower := strings.ToLower(line)
	for _, keyword := range keywords {
		position := strings.Index(lower, keyword)
		if position < 0 {
			continue
		}
		remainder := strings.TrimSpace(line[position+len(keyword):])
		if colon := strings.IndexAny(remainder, ":"); colon >= 0 {
			remainder = remainder[colon+1:]
		}
		return strings.Trim(strings.TrimSpace(remainder), "-–—:;|")
	}
	return ""
}

func logicalLines(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	text = strings.ReplaceAll(text, "\u00a0", " ")
	parts := strings.Split(text, "\n")
	lines := make([]string, 0, len(parts))
	for _, part := range parts {
		line := strings.Join(strings.Fields(part), " ")
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

func isMarkdownRow(line string) bool {
	return strings.Count(line, "|") >= 2
}

func markdownCells(line string) []string {
	parts := strings.Split(strings.TrimSpace(line), "|")
	if len(parts) > 0 && strings.TrimSpace(parts[0]) == "" {
		parts = parts[1:]
	}
	if len(parts) > 0 && strings.TrimSpace(parts[len(parts)-1]) == "" {
		parts = parts[:len(parts)-1]
	}
	for index := range parts {
		parts[index] = strings.TrimSpace(parts[index])
	}
	return parts
}

func isMarkdownSeparator(cells []string) bool {
	if len(cells) == 0 {
		return false
	}
	for _, cell := range cells {
		trimmed := strings.Trim(cell, " :-")
		if trimmed != "" {
			return false
		}
	}
	return true
}

func normalizeLabel(value string) string {
	value = strings.ToLower(value)
	var builder strings.Builder
	for _, character := range value {
		if unicode.IsLetter(character) || unicode.IsDigit(character) {
			builder.WriteRune(character)
		} else {
			builder.WriteByte(' ')
		}
	}
	return strings.Join(strings.Fields(builder.String()), " ")
}

func cleanName(value string) string {
	value = htmlCommentPattern.ReplaceAllString(value, "")
	value = markdownMarker.ReplaceAllString(value, "")
	value = strings.TrimSpace(strings.Trim(value, "|:;-–—"))
	value = leadingNumber.ReplaceAllString(value, "")
	lower := strings.ToLower(value)
	for _, prefix := range []string{"наименование товара", "наименование материала", "наименование", "позиция"} {
		if strings.HasPrefix(lower, prefix) {
			value = strings.TrimSpace(strings.Trim(value[len(prefix):], ":;-–—"))
			break
		}
	}
	for _, suffix := range []string{"количество", "кол-во", "кол во"} {
		if strings.HasSuffix(strings.ToLower(value), suffix) {
			value = strings.TrimSpace(value[:len(value)-len(suffix)])
		}
	}
	return value
}

func expandedTableCharacteristics(header, value string) []domain.PositionCharacteristic {
	base := domain.PositionCharacteristic{Name: header, Value: value}
	normalizedHeader := normalizeLabel(header)
	if !containsAny(normalizedHeader, "характерист", "описание", "технические требования") || !strings.Contains(value, ";") {
		return []domain.PositionCharacteristic{base}
	}
	result := make([]domain.PositionCharacteristic, 0)
	for _, fragment := range strings.Split(value, ";") {
		fragment = strings.TrimSpace(fragment)
		separator := strings.Index(fragment, ":")
		if separator <= 0 {
			continue
		}
		name := cleanTableValue(fragment[:separator])
		characteristicValue := cleanTableValue(fragment[separator+1:])
		if name == "" || len([]rune(normalizeLabel(name))) > 120 || !usefulCharacteristicValue(characteristicValue) {
			continue
		}
		result = append(result, domain.PositionCharacteristic{Name: name, Value: characteristicValue})
	}
	if len(result) < 2 {
		return []domain.PositionCharacteristic{base}
	}
	return result
}

func validName(value string) bool {
	normalized := normalizeLabel(value)
	if len([]rune(normalized)) < 3 {
		return false
	}
	for _, label := range []string{"количество", "единица измерения", "место поставки", "срок поставки", "условия оплаты"} {
		if normalized == label || strings.HasPrefix(normalized, label+" ") {
			return false
		}
	}
	return true
}

func validPositionName(value string) bool {
	if !validName(value) {
		return false
	}
	normalized := normalizeLabel(value)
	return !containsAny(
		normalized,
		"итого",
		"источник",
		"значение показателя",
		"наименование показателя",
		"заполняется по итогам",
		"поставщик предоставляет",
		"покупатель вправе",
		"в соответствии с п",
		"договора по следующей форме",
	)
}

func nearestName(cells []string, quantityIndex int) string {
	for index := quantityIndex - 1; index >= 0; index-- {
		candidate := cleanName(cells[index])
		if _, ok := exactNumber(candidate); ok {
			continue
		}
		if validName(candidate) {
			return candidate
		}
	}
	return ""
}

func normalizeUnit(value string) string {
	normalized := normalizeLabel(value)
	switch {
	case strings.HasPrefix(normalized, "лист") || normalized == "л":
		return "sheet"
	case strings.HasPrefix(normalized, "шт") || strings.HasPrefix(normalized, "штук"):
		return "piece"
	case strings.HasPrefix(normalized, "упаков") || strings.HasPrefix(normalized, "упак"):
		return "package"
	case strings.HasPrefix(normalized, "пач"):
		return "pack"
	case strings.HasPrefix(normalized, "рулон"):
		return "roll"
	case strings.HasPrefix(normalized, "комплект") || strings.HasPrefix(normalized, "компл") || normalized == "комп" || strings.HasPrefix(normalized, "набор"):
		return "set"
	case strings.HasPrefix(normalized, "пар"):
		return "pair"
	case containsAny(normalized, "условная единица", "усл ед"):
		return "unit"
	case normalized == "ед" || normalized == "единица":
		return "unit"
	case normalized == "кг" || strings.HasPrefix(normalized, "килограмм"):
		return "kilogram"
	case normalized == "т" || strings.HasPrefix(normalized, "тонн"):
		return "ton"
	case normalized == "м2" || normalized == "м²" || strings.Contains(normalized, "кв м"):
		return "square_meter"
	case normalized == "м3" || normalized == "м³" || strings.Contains(normalized, "куб м"):
		return "cubic_meter"
	case strings.Contains(normalized, "пог м"):
		return "linear_meter"
	case normalized == "м" || strings.HasPrefix(normalized, "метр"):
		return "meter"
	default:
		return ""
	}
}

func isPositionNameHeader(value string) bool {
	if containsAny(value, "показател", "источник") {
		return false
	}
	if strings.HasPrefix(value, "наименование ") && containsAny(value, "товар", "материал", "работ", "услуг", "продукц") {
		return true
	}
	return containsAny(
		value,
		"наименование товара",
		"наименование материала",
		"наименование и характеристика",
		"наименование и техническая характеристика",
		"наименование работы",
		"наименование работ",
		"наименование услуги",
		"наименование продукции",
		"наименование позиции",
		"наименование мтр",
		"предмет закупки",
	) || value == "наименование" || value == "материал" || value == "товар"
}

func shouldIgnoreDocument(filename string) bool {
	value := strings.ToLower(strings.ReplaceAll(filename, "ё", "е"))
	return containsAny(
		value,
		"приказ",
		"стандарт",
		"визуализац",
		"чертеж",
		"чертёж",
		"сертификат",
		"протокол",
	)
}

func documentRole(document domain.SourceDocument) string {
	category := strings.ToLower(document.Category)
	name := strings.ToLower(strings.ReplaceAll(document.Filename, "ё", "е"))
	switch category {
	case "price_calculation":
		return "prices"
	case "contract":
		return "contract"
	case "technical_specification":
		return "positions"
	}
	if containsAny(name, "нмцк", "нмцд", "расчет цены", "расчёт цены", "смета", "калькуляц", "форма подачи кп", "форма коммерческого предложения", "формат оферты") {
		return "prices"
	}
	if strings.Contains(name, "ткп") {
		return "prices"
	}
	if containsAny(name, "техническ", "спецификац", "ведомость объемов", "ведомость объёмов", "вор ", "опросный лист") || (strings.Contains(name, "приложение") && containsAny(name, "тз", "тт")) {
		return "positions"
	}
	if len(positionNumbersFromFilename(name)) > 0 {
		return "positions"
	}
	if containsAny(name, "договор", "контракт") {
		return "contract"
	}
	return "skip"
}

func chooseFact(current, candidate *domain.TextFact) *domain.TextFact {
	if candidate == nil {
		return current
	}
	if current == nil || len([]rune(candidate.Value)) > len([]rune(current.Value)) {
		return candidate
	}
	return current
}

func chooseFactWithChange(current, candidate *domain.TextFact) (*domain.TextFact, bool) {
	chosen := chooseFact(current, candidate)
	return chosen, chosen != current
}

func appendUnique(values []string, value string) []string {
	for _, current := range values {
		if current == value {
			return values
		}
	}
	return append(values, value)
}

func cleanFactValue(value string) string {
	value = markdownMarker.ReplaceAllString(value, "")
	value = leadingFactMarker.ReplaceAllString(value, "")
	value = strings.TrimSpace(strings.Trim(value, "|,:;-–—"))
	parts := strings.Split(value, "|")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if usefulFactValue(part) {
			return part
		}
	}
	return value
}

func usefulFactValue(value string) bool {
	normalized := normalizeLabel(value)
	if len([]rune(normalized)) < 6 {
		return false
	}
	return !containsAny(normalized, "место поставки товара", "срок поставки товара", "условия оплаты", "срок оплаты заказчиком")
}

func classify(name string) string {
	value := strings.ToLower(name)
	switch {
	case strings.Contains(value, "фанер"):
		return "plywood"
	case containsAny(value, "мдф", "дсп", "двп", "хдф"):
		return "wood_panel"
	case containsAny(value, "брус", "доска", "рейка", "пиломатериал"):
		return "timber"
	case containsAny(value, "саморез", "болт", "гайка", "гвозд", "дюбел"):
		return "fastener"
	case containsAny(value, "краска", "эмаль", "грунтовка", "лак"):
		return "paint"
	default:
		return "other"
	}
}

func firstMoneyOrNumber(value string) (float64, bool) {
	amounts := moneyAmounts(value)
	if len(amounts) > 0 {
		return amounts[0], true
	}
	return firstNumber(value)
}

func moneyAmounts(value string) []float64 {
	matches := moneyPattern.FindAllStringSubmatch(value, -1)
	amounts := make([]float64, 0, len(matches))
	for _, match := range matches {
		if amount, ok := parseNumber(namedMatch(moneyPattern, match, "amount")); ok {
			amounts = append(amounts, amount)
		}
	}
	return amounts
}

func numberPointer(value string) *float64 {
	number, ok := firstNumber(value)
	if !ok {
		return nil
	}
	return &number
}

func positiveNumberPointer(value string) *float64 {
	number := numberPointer(value)
	if number == nil || *number <= 0 {
		return nil
	}
	return number
}

func firstNumber(value string) (float64, bool) {
	match := numberPattern.FindString(value)
	return parseNumber(match)
}

func exactNumber(value string) (float64, bool) {
	trimmed := strings.TrimSpace(value)
	match := numberPattern.FindString(trimmed)
	if match == "" || strings.TrimSpace(match) != trimmed {
		return 0, false
	}
	return parseNumber(match)
}

func parseNumber(value string) (float64, bool) {
	value = strings.ReplaceAll(value, "\u00a0", "")
	value = strings.ReplaceAll(value, " ", "")
	value = strings.ReplaceAll(value, ",", ".")
	if value == "" {
		return 0, false
	}
	number, err := strconv.ParseFloat(value, 64)
	return number, err == nil
}

func namedMatch(expression *regexp.Regexp, match []string, name string) string {
	index := expression.SubexpIndex(name)
	if index < 0 || index >= len(match) {
		return ""
	}
	return match[index]
}

func containsAny(value string, candidates ...string) bool {
	for _, candidate := range candidates {
		if strings.Contains(value, candidate) {
			return true
		}
	}
	return false
}

func deduplicatePositions(positions []domain.Position) []domain.Position {
	result := make([]domain.Position, 0, len(positions))
	seen := make(map[string]struct{}, len(positions))
	for _, position := range positions {
		key := strconv.Itoa(position.DocumentPositionNumber) + "|" + strings.ToLower(position.Name) + "|" + strconv.FormatFloat(position.Quantity, 'f', -1, 64) + "|" + position.Unit + "|" + position.Source
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, position)
	}
	return result
}
