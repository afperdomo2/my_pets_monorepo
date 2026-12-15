package models

import "time"

// Expense representa un gasto asociado (opcionalmente) a una mascota.
// El monto se almacena en centavos para evitar errores de punto flotante.
type Expense struct {
	ID          string    `json:"id"           gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	UserID      string    `json:"user_id"      gorm:"type:uuid;not null;index;index:idx_expenses_user_date,priority:1;constraint:OnDelete:CASCADE"`
	PetID       *string   `json:"pet_id"       gorm:"type:uuid;index;default:null"`
	Category    string    `json:"category"     gorm:"type:varchar(20);not null;index"`
	AmountCents int64     `json:"amount_cents" gorm:"not null"`
	Currency    string    `json:"currency"     gorm:"type:varchar(3);not null;default:'COP'"`
	Date        time.Time `json:"date"         gorm:"type:date;not null;index;index:idx_expenses_user_date,priority:2"`
	Description string    `json:"description"  gorm:"type:varchar(200);not null;default:''"`
	CreatedAt   time.Time `json:"created_at"   gorm:"type:timestamptz;not null;default:now()"`
	UpdatedAt   time.Time `json:"updated_at"   gorm:"type:timestamptz;not null;default:now()"`

	Pet *Pet `json:"-" gorm:"foreignKey:PetID;constraint:OnDelete:CASCADE"`
}
