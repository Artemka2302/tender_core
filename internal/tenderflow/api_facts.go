package tenderflow

import (
	"encoding/json"
	"strconv"
	"strings"
	"unicode"

	"tender-core/internal/domain"
)

func extractAPIPositions(card map[string]any) []domain.Position {
	positions := make([]domain.Position, 0)
	for lotIndex, lot := range objectSlice(card["Lots"]) {
		positions = appendPurchaseObjects(positions, lot["JointObjects"], "Kontur API: Lots[].JointObjects", lotIndex+1)
		for _, customer := range objectSlice(lot["Customers"]) {
			positions = appendPurchaseObjects(positions, customer["Objects"], "Kontur API: Lots[].Customers[].Objects", lotIndex+1)
		}
	}
	return positions
}

func appendPurchaseObjects(positions []domain.Position, value any, source string, lotNumber int) []domain.Position {
	for _, object := range objectSlice(value) {
		name := strings.TrimSpace(stringValue(object["Name"]))
		if name == "" {
			continue
		}
		position := domain.Position{
			Name:                   name,
			Category:               classifyAPIPosition(name),
			Quantity:               numericValue(object["Quantity"]),
			Unit:                   normalizeAPIUnit(stringValue(object["Okei"])),
			Source:                 source,
			LotNumber:              lotNumber,
			DocumentPositionNumber: nextPositionNumber(positions, lotNumber),
		}
		if value, ok := numberPointer(object["ItemPrice"]); ok {
			position.UnitPrice = value
		}
		if value, ok := numberPointer(object["PositionPrice"]); ok {
			position.TotalPrice = value
		}
		finalizeAPIPosition(&position)
		positions = append(positions, position)
	}
	return positions
}

func nextPositionNumber(positions []domain.Position, lotNumber int) int {
	count := 0
	for _, position := range positions {
		if position.LotNumber == lotNumber {
			count++
		}
	}
	return count + 1
}

func extractAPIDeliveryAddress(card map[string]any) *domain.TextFact {
	for _, lot := range objectSlice(card["Lots"]) {
		for _, customer := range objectSlice(lot["Customers"]) {
			requirements, _ := customer["CustomerRequirements"].(map[string]any)
			if requirements == nil {
				continue
			}
			if places, ok := requirements["DeliveryPlaces"].([]any); ok {
				for _, raw := range places {
					if place := strings.TrimSpace(stringValue(raw)); place != "" {
						return &domain.TextFact{Value: place, Source: "Kontur API: CustomerRequirements.DeliveryPlaces"}
					}
				}
			}
			if place := strings.TrimSpace(stringValue(requirements["DelieryPlace"])); place != "" {
				return &domain.TextFact{Value: place, Source: "Kontur API: CustomerRequirements.DelieryPlace"}
			}
		}
	}
	return nil
}

func positionsNeedDocuments(positions []domain.Position) bool {
	if len(positions) == 0 {
		return true
	}
	for _, position := range positions {
		if strings.TrimSpace(position.Name) == "" || position.Quantity <= 0 || position.Unit == "" {
			return true
		}
	}
	return false
}

func pricesNeedDocuments(positions []domain.Position) bool {
	if len(positions) == 0 {
		return true
	}
	for _, position := range positions {
		if position.UnitPrice == nil && position.TotalPrice == nil {
			return true
		}
	}
	return false
}

func mergePositions(apiPositions, documentPositions []domain.Position) []domain.Position {
	result := append([]domain.Position{}, apiPositions...)
	index := make(map[string]int, len(result))
	for current, position := range result {
		index[positionIdentity(position)] = current
	}
	for _, candidate := range documentPositions {
		key := positionIdentity(candidate)
		if existingIndex, exists := index[key]; exists {
			existing := &result[existingIndex]
			if existing.UnitPrice == nil {
				existing.UnitPrice = candidate.UnitPrice
			}
			if existing.TotalPrice == nil {
				existing.TotalPrice = candidate.TotalPrice
			}
			continue
		}
		result = append(result, candidate)
	}
	return result
}

func preferFact(primary, fallback *domain.TextFact) *domain.TextFact {
	if primary != nil && !isDocumentPlaceholder(primary.Value) {
		return primary
	}
	if fallback != nil {
		return fallback
	}
	return primary
}

func isDocumentPlaceholder(value string) bool {
	normalized := normalizeSearchText(value)
	return containsAnyText(
		normalized,
		"в соответствии с документац",
		"согласно документац",
		"указано в документац",
		"в соответствии с техническим заданием",
		"согласно техническому заданию",
		"в соответствии с проектом договора",
		"согласно проекту договора",
		"указанному в договоре",
		"указано в договоре",
		"указан в договоре",
		"в соответствии с тз",
		"согласно тз",
		"в соответствии со спецификац",
		"в соответствии с условиями технического задания",
	)
}

func objectSlice(value any) []map[string]any {
	items, _ := value.([]any)
	result := make([]map[string]any, 0, len(items))
	for _, item := range items {
		if object, ok := item.(map[string]any); ok {
			result = append(result, object)
		}
	}
	return result
}

func stringValue(value any) string {
	text, _ := value.(string)
	return text
}

func numericValue(value any) float64 {
	switch number := value.(type) {
	case float64:
		return number
	case json.Number:
		parsed, _ := number.Float64()
		return parsed
	case string:
		parsed, _ := strconv.ParseFloat(strings.ReplaceAll(number, ",", "."), 64)
		return parsed
	default:
		return 0
	}
}

func numberPointer(value any) (*float64, bool) {
	number := numericValue(value)
	if number <= 0 {
		return nil, false
	}
	return &number, true
}

func finalizeAPIPosition(position *domain.Position) {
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

func normalizeAPIUnit(value string) string {
	normalized := normalizeSearchText(value)
	switch {
	case strings.HasPrefix(normalized, "лист") || normalized == "л" || normalized == "л.":
		return "sheet"
	case strings.HasPrefix(normalized, "шт") || strings.HasPrefix(normalized, "штук"):
		return "piece"
	case strings.HasPrefix(normalized, "упаков") || strings.HasPrefix(normalized, "упак"):
		return "package"
	case strings.HasPrefix(normalized, "пач"):
		return "pack"
	case strings.HasPrefix(normalized, "рулон"):
		return "roll"
	case strings.HasPrefix(normalized, "комплект") || strings.HasPrefix(normalized, "компл"):
		return "set"
	case strings.HasPrefix(normalized, "набор"):
		return "set"
	case strings.HasPrefix(normalized, "пар"):
		return "pair"
	case (strings.Contains(normalized, "условн") || strings.HasPrefix(normalized, "усл")) && strings.Contains(normalized, "ед"):
		return "unit"
	case normalized == "ед" || normalized == "единица":
		return "unit"
	case normalized == "кг" || strings.HasPrefix(normalized, "килограмм"):
		return "kilogram"
	case normalized == "т" || strings.HasPrefix(normalized, "тонн"):
		return "ton"
	case normalized == "м2" || strings.Contains(normalized, "кв м"):
		return "square_meter"
	case normalized == "м3" || strings.Contains(normalized, "куб м"):
		return "cubic_meter"
	case strings.HasPrefix(normalized, "литр") || normalized == "л" || strings.Contains(normalized, "кубический дециметр"):
		return "liter"
	case strings.Contains(normalized, "пог м"):
		return "linear_meter"
	case normalized == "м" || strings.HasPrefix(normalized, "метр"):
		return "meter"
	default:
		return ""
	}
}

func classifyAPIPosition(name string) string {
	value := normalizeSearchText(name)
	switch {
	case strings.Contains(value, "фанер"):
		return "plywood"
	case containsAnyText(value, "мдф", "дсп", "двп", "хдф"):
		return "wood_panel"
	case containsAnyText(value, "брус", "доска", "рейка", "пиломатериал"):
		return "timber"
	case containsAnyText(value, "саморез", "болт", "гайка", "гвозд", "дюбел"):
		return "fastener"
	case containsAnyText(value, "краска", "эмаль", "грунтовка", "лак"):
		return "paint"
	default:
		return "other"
	}
}

func positionIdentity(position domain.Position) string {
	return strconv.Itoa(position.LotNumber) + "|" + normalizeSearchText(position.Name) + "|" + strconv.FormatFloat(position.Quantity, 'f', -1, 64) + "|" + position.Unit
}

func normalizeSearchText(value string) string {
	value = strings.ToLower(strings.ReplaceAll(value, "ё", "е"))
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

func containsAnyText(value string, candidates ...string) bool {
	for _, candidate := range candidates {
		if strings.Contains(value, candidate) {
			return true
		}
	}
	return false
}

func appendUniqueString(values []string, value string) []string {
	for _, existing := range values {
		if existing == value {
			return values
		}
	}
	return append(values, value)
}
