package domain

type ExtractRequest struct {
	TenderID string `json:"tender_id,omitempty"`
	Text     string `json:"text"`
}

type TextFact struct {
	Value  string `json:"value"`
	Source string `json:"source"`
}

type MoneyFact struct {
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
	Source   string  `json:"source"`
}

type Position struct {
	Name                   string                   `json:"name"`
	Category               string                   `json:"category"`
	Quantity               float64                  `json:"quantity"`
	Unit                   string                   `json:"unit,omitempty"`
	UnitPrice              *float64                 `json:"unit_price,omitempty"`
	TotalPrice             *float64                 `json:"total_price,omitempty"`
	Status                 string                   `json:"status"`
	MissingFields          []string                 `json:"missing_fields,omitempty"`
	Source                 string                   `json:"source"`
	LotNumber              int                      `json:"-"`
	DocumentPositionNumber int                      `json:"document_position_number,omitempty"`
	Characteristics        []PositionCharacteristic `json:"characteristics,omitempty"`
}

type PositionCharacteristic struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type SourceDocument struct {
	Filename string `json:"filename"`
	Category string `json:"category,omitempty"`
	Text     string `json:"text"`
}

type ExtractResult struct {
	TenderID               string     `json:"tender_id,omitempty"`
	Positions              []Position `json:"positions"`
	CustomerBudget         *MoneyFact `json:"customer_budget,omitempty"`
	DeliveryAddress        *TextFact  `json:"delivery_address,omitempty"`
	DeliveryTerm           *TextFact  `json:"delivery_term,omitempty"`
	PaymentTerms           *TextFact  `json:"payment_terms,omitempty"`
	ShippingAddress        *TextFact  `json:"shipping_address,omitempty"`
	DeliverySchedule       *TextFact  `json:"delivery_schedule,omitempty"`
	TotalWeight            *TextFact  `json:"total_weight,omitempty"`
	TotalVolume            *TextFact  `json:"total_volume,omitempty"`
	VehicleType            *TextFact  `json:"vehicle_type,omitempty"`
	VehicleCount           *TextFact  `json:"vehicle_count,omitempty"`
	TripCount              *TextFact  `json:"trip_count,omitempty"`
	LoadingTerms           *TextFact  `json:"loading_terms,omitempty"`
	UnloadingTerms         *TextFact  `json:"unloading_terms,omitempty"`
	Manipulator            *TextFact  `json:"manipulator,omitempty"`
	AccessRequirements     *TextFact  `json:"access_requirements,omitempty"`
	SpecialTransport       *TextFact  `json:"special_transport,omitempty"`
	TimeRestrictions       *TextFact  `json:"time_restrictions,omitempty"`
	TransportTerms         *TextFact  `json:"transport_terms,omitempty"`
	QualityDocuments       *TextFact  `json:"quality_documents,omitempty"`
	ProductionRequirements *TextFact  `json:"production_requirements,omitempty"`
	PaymentDeferral        *TextFact  `json:"payment_deferral,omitempty"`
	LogisticsCost          *TextFact  `json:"logistics_cost,omitempty"`
	LoadingCost            *TextFact  `json:"loading_cost,omitempty"`
	UnloadingCost          *TextFact  `json:"unloading_cost,omitempty"`
	InsuranceCost          *TextFact  `json:"insurance_cost,omitempty"`
	PlatformCommission     *TextFact  `json:"platform_commission,omitempty"`
	Penalties              *TextFact  `json:"penalties,omitempty"`
	WarrantyTerms          *TextFact  `json:"warranty_terms,omitempty"`
	DocumentsUsed          []string   `json:"documents_used,omitempty"`
	Warnings               []string   `json:"warnings,omitempty"`
}
