package models

import "time"

// WeightEntry representa una medición de peso de una mascota.
// El peso se almacena en gramos para evitar problemas de precisión.
// Pet.WeightGrams se mantiene sincronizado con la medición más reciente.
type WeightEntry struct {
	ID          string    `json:"id"           gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	PetID       string    `json:"pet_id"       gorm:"type:uuid;not null;index;index:idx_weights_pet_measured,priority:1;constraint:OnDelete:CASCADE"`
	UserID      string    `json:"user_id"      gorm:"type:uuid;not null;index;constraint:OnDelete:CASCADE"`
	WeightGrams int       `json:"weight_grams" gorm:"not null"`
	MeasuredAt  time.Time `json:"measured_at"  gorm:"type:date;not null;index;index:idx_weights_pet_measured,priority:2"`
	Notes       *string   `json:"notes"        gorm:"type:text;default:null"`
	CreatedAt   time.Time `json:"created_at"   gorm:"type:timestamptz;not null;default:now()"`
	UpdatedAt   time.Time `json:"updated_at"   gorm:"type:timestamptz;not null;default:now()"`

	Pet Pet `json:"-" gorm:"foreignKey:PetID;constraint:OnDelete:CASCADE"`
}
