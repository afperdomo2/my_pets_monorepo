package models

import (
	"time"

	"github.com/lib/pq"
)

// Medication representa un tratamiento o medicamento con pauta de administración.
// FrequencyType define cómo se calculan las tomas:
//   - "daily": todos los días en los horarios de Times
//   - "every_days": cada IntervalValue días en los horarios de Times
//   - "as_needed": a demanda, sin horarios fijos
type Medication struct {
	ID            string         `json:"id"             gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	PetID         string         `json:"pet_id"         gorm:"type:uuid;not null;index;constraint:OnDelete:CASCADE"`
	UserID        string         `json:"user_id"        gorm:"type:uuid;not null;index;constraint:OnDelete:CASCADE"`
	Name          string         `json:"name"           gorm:"type:varchar(100);not null"`
	Dose          string         `json:"dose"           gorm:"type:varchar(100);not null"`
	Route         string         `json:"route"          gorm:"type:varchar(20);not null;default:'oral'"`
	FrequencyType string         `json:"frequency_type" gorm:"type:varchar(20);not null"`
	IntervalValue *int           `json:"interval_value" gorm:"type:integer;default:null"`
	Times         pq.StringArray `json:"times"          gorm:"type:text[]"`
	StartDate     time.Time      `json:"start_date"     gorm:"type:date;not null"`
	EndDate       *time.Time     `json:"end_date"       gorm:"type:date;default:null"`
	Status        string         `json:"status"         gorm:"type:varchar(20);not null;default:'active';index"`
	Reason        *string        `json:"reason"         gorm:"type:text;default:null"`
	Prescriber    *string        `json:"prescriber"     gorm:"type:varchar(100);default:null"`
	Instructions  *string        `json:"instructions"   gorm:"type:text;default:null"`
	CreatedAt     time.Time      `json:"created_at"     gorm:"type:timestamptz;not null;default:now()"`
	UpdatedAt     time.Time      `json:"updated_at"     gorm:"type:timestamptz;not null;default:now()"`

	Pet Pet `json:"-" gorm:"foreignKey:PetID;constraint:OnDelete:CASCADE"`
}

// MedicationLog registra una toma administrada u omitida de un medicamento.
// La combinación medication_id + scheduled_date + scheduled_time es única
// para evitar registrar dos veces la misma toma programada.
type MedicationLog struct {
	ID             string    `json:"id"              gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	MedicationID   string    `json:"medication_id"   gorm:"type:uuid;not null;uniqueIndex:idx_med_log_slot,priority:1;constraint:OnDelete:CASCADE"`
	PetID          string    `json:"pet_id"          gorm:"type:uuid;not null;index;constraint:OnDelete:CASCADE"`
	UserID         string    `json:"user_id"         gorm:"type:uuid;not null;index;index:idx_med_logs_user_date,priority:1;constraint:OnDelete:CASCADE"`
	ScheduledDate  time.Time `json:"scheduled_date"  gorm:"type:date;not null;uniqueIndex:idx_med_log_slot,priority:2;index:idx_med_logs_user_date,priority:2"`
	ScheduledTime  string    `json:"scheduled_time"  gorm:"type:varchar(5);not null;uniqueIndex:idx_med_log_slot,priority:3"`
	Status         string    `json:"status"          gorm:"type:varchar(10);not null"`
	AdministeredAt time.Time `json:"administered_at" gorm:"type:timestamptz;not null;default:now()"`
	Notes          *string   `json:"notes"           gorm:"type:text;default:null"`
	CreatedAt      time.Time `json:"created_at"      gorm:"type:timestamptz;not null;default:now()"`
	UpdatedAt      time.Time `json:"updated_at"      gorm:"type:timestamptz;not null;default:now()"`

	Pet Pet `json:"-" gorm:"foreignKey:PetID;constraint:OnDelete:CASCADE"`
}
