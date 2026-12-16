package expense

import (
	"strings"
	"time"
)

// CreatePayload es el cuerpo para registrar un gasto.
type CreatePayload struct {
	PetID       *string `json:"pet_id"       binding:"omitempty,uuid"`
	Category    string  `json:"category"     binding:"required,oneof=vet food medicine grooming insurance accessories other"`
	AmountCents int64   `json:"amount_cents" binding:"required,min=1"`
	Currency    string  `json:"currency"     binding:"omitempty,len=3"`
	Date        string  `json:"date"         binding:"required,datetime=2006-01-02"`
	Description string  `json:"description"  binding:"required,min=1,max=200"`
}

// UpdatePayload es el cuerpo para actualizar un gasto.
type UpdatePayload struct {
	PetID       *string `json:"pet_id"       binding:"omitempty,uuid"`
	Category    string  `json:"category"     binding:"required,oneof=vet food medicine grooming insurance accessories other"`
	AmountCents int64   `json:"amount_cents" binding:"required,min=1"`
	Currency    string  `json:"currency"     binding:"omitempty,len=3"`
	Date        string  `json:"date"         binding:"required,datetime=2006-01-02"`
	Description string  `json:"description"  binding:"required,min=1,max=200"`
}

// NormalizeCurrency aplica default COP y pasa a mayúsculas.
func NormalizeCurrency(currency string) string {
	currency = strings.ToUpper(strings.TrimSpace(currency))
	if currency == "" {
		return "COP"
	}
	return currency
}

// CategoryTotal es el subtotal de una categoría dentro de una moneda.
type CategoryTotal struct {
	Category   string `json:"category"`
	TotalCents int64  `json:"total_cents"`
}

// CurrencySummary agrupa los gastos de una moneda.
type CurrencySummary struct {
	Currency   string          `json:"currency"`
	TotalCents int64           `json:"total_cents"`
	ByCategory []CategoryTotal `json:"by_category"`
}

// SummaryReport es la respuesta de GET /expenses/summary.
type SummaryReport struct {
	From       string            `json:"from"`
	To         string            `json:"to"`
	Currencies []CurrencySummary `json:"currencies"`
}

// SummaryFilters contiene los filtros opcionales del resumen.
type SummaryFilters struct {
	PetID string
	From  *time.Time
	To    *time.Time
}
