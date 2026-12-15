package medication

import "time"

// CreatePayload es el cuerpo aceptado al crear un medicamento o tratamiento.
type CreatePayload struct {
	PetID         string   `json:"pet_id"         binding:"required,uuid"`
	Name          string   `json:"name"           binding:"required,min=1,max=100"`
	Dose          string   `json:"dose"           binding:"required,min=1,max=100"`
	Route         string   `json:"route"          binding:"omitempty,oneof=oral topical injection other"`
	FrequencyType string   `json:"frequency_type" binding:"required,oneof=daily every_days as_needed"`
	IntervalValue *int     `json:"interval_value" binding:"omitempty,min=1,max=365"`
	Times         []string `json:"times"          binding:"omitempty"`
	StartDate     string   `json:"start_date"     binding:"required,datetime=2006-01-02"`
	EndDate       *string  `json:"end_date"       binding:"omitempty,datetime=2006-01-02"`
	Reason        *string  `json:"reason"         binding:"omitempty,max=1000"`
	Prescriber    *string  `json:"prescriber"     binding:"omitempty,max=100"`
	Instructions  *string  `json:"instructions"   binding:"omitempty,max=1000"`
}

// UpdatePayload es el cuerpo aceptado al actualizar un medicamento.
// pet_id no es actualizable; el estado se cambia con PATCH /status.
type UpdatePayload struct {
	Name          string   `json:"name"           binding:"required,min=1,max=100"`
	Dose          string   `json:"dose"           binding:"required,min=1,max=100"`
	Route         string   `json:"route"          binding:"omitempty,oneof=oral topical injection other"`
	FrequencyType string   `json:"frequency_type" binding:"required,oneof=daily every_days as_needed"`
	IntervalValue *int     `json:"interval_value" binding:"omitempty,min=1,max=365"`
	Times         []string `json:"times"          binding:"omitempty"`
	StartDate     string   `json:"start_date"     binding:"required,datetime=2006-01-02"`
	EndDate       *string  `json:"end_date"       binding:"omitempty,datetime=2006-01-02"`
	Reason        *string  `json:"reason"         binding:"omitempty,max=1000"`
	Prescriber    *string  `json:"prescriber"     binding:"omitempty,max=100"`
	Instructions  *string  `json:"instructions"   binding:"omitempty,max=1000"`
}

// StatusPayload es el cuerpo para pausar, reanudar o finalizar un tratamiento.
type StatusPayload struct {
	Status string `json:"status" binding:"required,oneof=active paused finished"`
}

// LogPayload es el cuerpo para registrar una toma administrada u omitida.
type LogPayload struct {
	ScheduledDate string  `json:"scheduled_date" binding:"required,datetime=2006-01-02"`
	ScheduledTime string  `json:"scheduled_time" binding:"required"`
	Status        string  `json:"status"         binding:"required,oneof=given skipped"`
	Notes         *string `json:"notes"          binding:"omitempty,max=500"`
}

// TodayDose representa una toma programada de un medicamento para una fecha.
type TodayDose struct {
	MedicationID   string     `json:"medication_id"`
	PetID          string     `json:"pet_id"`
	PetName        string     `json:"pet_name"`
	Name           string     `json:"name"`
	Dose           string     `json:"dose"`
	Route          string     `json:"route"`
	ScheduledTime  string     `json:"scheduled_time"`
	Status         string     `json:"status"` // pending, given, skipped, missed
	LogID          *string    `json:"log_id"`
	AdministeredAt *time.Time `json:"administered_at"`
	Notes          *string    `json:"notes"`
	Instructions   *string    `json:"instructions"`
}

// TodayResponse es la respuesta de GET /medications/today.
type TodayResponse struct {
	Date     string              `json:"date"`
	Doses    []TodayDose         `json:"doses"`
	AsNeeded []MedicationSummary `json:"as_needed"`
}

// MedicationSummary es una vista liviana del medicamento para la agenda de hoy.
type MedicationSummary struct {
	ID           string   `json:"id"`
	PetID        string   `json:"pet_id"`
	PetName      string   `json:"pet_name"`
	Name         string   `json:"name"`
	Dose         string   `json:"dose"`
	Route        string   `json:"route"`
	Instructions *string  `json:"instructions"`
	Times        []string `json:"times"`
}
