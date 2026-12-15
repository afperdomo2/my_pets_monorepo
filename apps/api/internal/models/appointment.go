package models

import "time"

// Appointment representa una cita veterinaria (visita, control, vacunación, etc.).
// Se diferencia de Exam porque no contiene resultados clínicos sino agenda y notas de la visita.
type Appointment struct {
	ID              string    `json:"id"               gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	UserID          string    `json:"user_id"          gorm:"type:uuid;not null;index;index:idx_appointments_user_start,priority:1;constraint:OnDelete:CASCADE"`
	PetID           string    `json:"pet_id"           gorm:"type:uuid;not null;index;constraint:OnDelete:CASCADE"`
	Title           string    `json:"title"            gorm:"type:varchar(150);not null"`
	VetName         *string   `json:"vet_name"         gorm:"type:varchar(100);default:null"`
	Clinic          *string   `json:"clinic"           gorm:"type:varchar(150);default:null"`
	Address         *string   `json:"address"          gorm:"type:varchar(200);default:null"`
	Phone           *string   `json:"phone"            gorm:"type:varchar(30);default:null"`
	StartsAt        time.Time `json:"starts_at"        gorm:"type:timestamptz;not null;index;index:idx_appointments_user_start,priority:2"`
	DurationMinutes *int      `json:"duration_minutes" gorm:"type:integer;default:null"`
	Reason          *string   `json:"reason"           gorm:"type:text;default:null"`
	Notes           *string   `json:"notes"            gorm:"type:text;default:null"`
	Status          string    `json:"status"           gorm:"type:varchar(20);not null;default:'scheduled';index"`
	CreatedAt       time.Time `json:"created_at"       gorm:"type:timestamptz;not null;default:now()"`
	UpdatedAt       time.Time `json:"updated_at"       gorm:"type:timestamptz;not null;default:now()"`

	Pet Pet `json:"-" gorm:"foreignKey:PetID;constraint:OnDelete:CASCADE"`
}
