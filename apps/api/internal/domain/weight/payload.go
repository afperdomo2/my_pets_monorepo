package weight

// CreatePayload es el cuerpo para registrar una medición de peso.
type CreatePayload struct {
	WeightGrams int     `json:"weight_grams" binding:"required,min=1,max=500000"`
	MeasuredAt  string  `json:"measured_at"  binding:"required,datetime=2006-01-02"`
	Notes       *string `json:"notes"        binding:"omitempty,max=500"`
}

// UpdatePayload es el cuerpo para actualizar una medición de peso.
type UpdatePayload struct {
	WeightGrams int     `json:"weight_grams" binding:"required,min=1,max=500000"`
	MeasuredAt  string  `json:"measured_at"  binding:"required,datetime=2006-01-02"`
	Notes       *string `json:"notes"        binding:"omitempty,max=500"`
}
