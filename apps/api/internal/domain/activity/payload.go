package activity

import "time"

// ActivityItem representa un evento normalizado del feed de actividad.
type ActivityItem struct {
	ID          string    `json:"id"`
	Type        string    `json:"type"`
	Action      string    `json:"action"`
	Title       string    `json:"title"`
	Description *string   `json:"description"`
	PetID       *string   `json:"pet_id"`
	PetName     *string   `json:"pet_name"`
	OccurredAt  time.Time `json:"occurred_at"`
}

// ActivityReport es la respuesta paginada del feed de actividad.
type ActivityReport struct {
	Data       []ActivityItem `json:"data"`
	Total      int            `json:"total"`
	Page       int            `json:"page"`
	PerPage    int            `json:"per_page"`
	TotalPages int            `json:"total_pages"`
}
