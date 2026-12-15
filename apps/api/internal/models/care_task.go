package models

import (
	"time"

	"github.com/lib/pq"
)

// CareTask representa una tarea recurrente de cuidado diario (comida, paseo, higiene, etc.).
// FrequencyType:
//   - "daily": todos los días en los horarios de Times
//   - "every_days": cada IntervalValue días en los horarios de Times
//   - "weekly": los días de Weekdays (0=domingo..6=sábado) en los horarios de Times
type CareTask struct {
	ID            string         `json:"id"             gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	PetID         string         `json:"pet_id"         gorm:"type:uuid;not null;index;constraint:OnDelete:CASCADE"`
	UserID        string         `json:"user_id"        gorm:"type:uuid;not null;index;constraint:OnDelete:CASCADE"`
	Title         string         `json:"title"          gorm:"type:varchar(100);not null"`
	Category      string         `json:"category"       gorm:"type:varchar(20);not null;default:'other'"`
	FrequencyType string         `json:"frequency_type" gorm:"type:varchar(20);not null"`
	IntervalValue *int           `json:"interval_value" gorm:"type:integer;default:null"`
	Weekdays      pq.Int64Array  `json:"weekdays"       gorm:"type:integer[]"`
	Times         pq.StringArray `json:"times"          gorm:"type:text[]"`
	Notes         *string        `json:"notes"          gorm:"type:text;default:null"`
	Active        bool           `json:"active"         gorm:"not null;default:true;index"`
	CreatedAt     time.Time      `json:"created_at"     gorm:"type:timestamptz;not null;default:now()"`
	UpdatedAt     time.Time      `json:"updated_at"     gorm:"type:timestamptz;not null;default:now()"`

	Pet Pet `json:"-" gorm:"foreignKey:PetID;constraint:OnDelete:CASCADE"`
}

// CareLog registra el cumplimiento (hecho u omitido) de una tarea de rutina.
type CareLog struct {
	ID            string    `json:"id"             gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	TaskID        string    `json:"task_id"        gorm:"type:uuid;not null;uniqueIndex:idx_care_log_slot,priority:1;constraint:OnDelete:CASCADE"`
	PetID         string    `json:"pet_id"         gorm:"type:uuid;not null;index;constraint:OnDelete:CASCADE"`
	UserID        string    `json:"user_id"        gorm:"type:uuid;not null;index;index:idx_care_logs_user_date,priority:1;constraint:OnDelete:CASCADE"`
	ScheduledDate time.Time `json:"scheduled_date" gorm:"type:date;not null;uniqueIndex:idx_care_log_slot,priority:2;index:idx_care_logs_user_date,priority:2"`
	ScheduledTime string    `json:"scheduled_time" gorm:"type:varchar(5);not null;uniqueIndex:idx_care_log_slot,priority:3"`
	Status        string    `json:"status"         gorm:"type:varchar(10);not null"`
	CompletedAt   time.Time `json:"completed_at"   gorm:"type:timestamptz;not null;default:now()"`
	Notes         *string   `json:"notes"          gorm:"type:text;default:null"`
	CreatedAt     time.Time `json:"created_at"     gorm:"type:timestamptz;not null;default:now()"`
	UpdatedAt     time.Time `json:"updated_at"     gorm:"type:timestamptz;not null;default:now()"`

	Pet Pet `json:"-" gorm:"foreignKey:PetID;constraint:OnDelete:CASCADE"`
}
