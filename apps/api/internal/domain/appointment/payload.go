package appointment

import "time"

// CreatePayload es el cuerpo para crear una cita veterinaria.
type CreatePayload struct {
	PetID           string    `json:"pet_id"           binding:"required,uuid"`
	Title           string    `json:"title"            binding:"required,min=1,max=150"`
	VetName         *string   `json:"vet_name"         binding:"omitempty,max=100"`
	Clinic          *string   `json:"clinic"           binding:"omitempty,max=150"`
	Address         *string   `json:"address"          binding:"omitempty,max=200"`
	Phone           *string   `json:"phone"            binding:"omitempty,max=30"`
	StartsAt        time.Time `json:"starts_at"        binding:"required"`
	DurationMinutes *int      `json:"duration_minutes" binding:"omitempty,min=5,max=1440"`
	Reason          *string   `json:"reason"           binding:"omitempty,max=1000"`
	Notes           *string   `json:"notes"            binding:"omitempty,max=1000"`
	Status          string    `json:"status"           binding:"omitempty,oneof=scheduled completed cancelled"`
}

// UpdatePayload es el cuerpo para actualizar una cita.
type UpdatePayload struct {
	PetID           string    `json:"pet_id"           binding:"required,uuid"`
	Title           string    `json:"title"            binding:"required,min=1,max=150"`
	VetName         *string   `json:"vet_name"         binding:"omitempty,max=100"`
	Clinic          *string   `json:"clinic"           binding:"omitempty,max=150"`
	Address         *string   `json:"address"          binding:"omitempty,max=200"`
	Phone           *string   `json:"phone"            binding:"omitempty,max=30"`
	StartsAt        time.Time `json:"starts_at"        binding:"required"`
	DurationMinutes *int      `json:"duration_minutes" binding:"omitempty,min=5,max=1440"`
	Reason          *string   `json:"reason"           binding:"omitempty,max=1000"`
	Notes           *string   `json:"notes"            binding:"omitempty,max=1000"`
	Status          string    `json:"status"           binding:"required,oneof=scheduled completed cancelled"`
}

// StatusPayload cambia el estado de una cita.
type StatusPayload struct {
	Status string `json:"status" binding:"required,oneof=scheduled completed cancelled"`
}
