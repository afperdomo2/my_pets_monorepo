package care

import "time"

// CreateTaskPayload es el cuerpo para crear una tarea de rutina.
type CreateTaskPayload struct {
	PetID         string   `json:"pet_id"         binding:"required,uuid"`
	Title         string   `json:"title"          binding:"required,min=1,max=100"`
	Category      string   `json:"category"       binding:"omitempty,oneof=feeding walk hygiene grooming training other"`
	FrequencyType string   `json:"frequency_type" binding:"required,oneof=daily every_days weekly"`
	IntervalValue *int     `json:"interval_value" binding:"omitempty,min=1,max=365"`
	Weekdays      []int    `json:"weekdays"       binding:"omitempty"`
	Times         []string `json:"times"          binding:"required"`
	Notes         *string  `json:"notes"          binding:"omitempty,max=1000"`
}

// UpdateTaskPayload es el cuerpo para actualizar una tarea de rutina.
type UpdateTaskPayload struct {
	Title         string   `json:"title"          binding:"required,min=1,max=100"`
	Category      string   `json:"category"       binding:"omitempty,oneof=feeding walk hygiene grooming training other"`
	FrequencyType string   `json:"frequency_type" binding:"required,oneof=daily every_days weekly"`
	IntervalValue *int     `json:"interval_value" binding:"omitempty,min=1,max=365"`
	Weekdays      []int    `json:"weekdays"       binding:"omitempty"`
	Times         []string `json:"times"          binding:"required"`
	Notes         *string  `json:"notes"          binding:"omitempty,max=1000"`
	Active        bool     `json:"active"`
}

// LogPayload es el cuerpo para registrar el cumplimiento de una tarea.
type LogPayload struct {
	TaskID        string  `json:"task_id"        binding:"required,uuid"`
	ScheduledDate string  `json:"scheduled_date" binding:"required,datetime=2006-01-02"`
	ScheduledTime string  `json:"scheduled_time" binding:"required"`
	Status        string  `json:"status"         binding:"required,oneof=done skipped"`
	Notes         *string `json:"notes"          binding:"omitempty,max=500"`
}

// TodayTask representa una ocurrencia de tarea de rutina para una fecha.
type TodayTask struct {
	TaskID        string     `json:"task_id"`
	PetID         string     `json:"pet_id"`
	PetName       string     `json:"pet_name"`
	Title         string     `json:"title"`
	Category      string     `json:"category"`
	ScheduledTime string     `json:"scheduled_time"`
	Status        string     `json:"status"` // pending, done, skipped, missed
	LogID         *string    `json:"log_id"`
	CompletedAt   *time.Time `json:"completed_at"`
	Notes         *string    `json:"notes"`
	TaskNotes     *string    `json:"task_notes"`
}

// TodayResponse es la respuesta de GET /care-tasks/today.
type TodayResponse struct {
	Date  string      `json:"date"`
	Tasks []TodayTask `json:"tasks"`
}
