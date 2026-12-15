package models

import "time"

// Pet is the full entity stored in the database and returned by the API.
// GORM uses the struct tags to manage the schema via AutoMigrate.
type Pet struct {
	ID             string    `json:"id"               gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	UserID         string    `json:"user_id"         gorm:"type:uuid;not null;index;index:idx_pets_user_created,priority:1;constraint:OnDelete:CASCADE"`
	Name           string    `json:"name"             gorm:"type:varchar(100);not null"`
	Species        string    `json:"species"          gorm:"type:varchar(50);not null"`
	Breed          string    `json:"breed"            gorm:"type:varchar(100)"`
	BirthDate      time.Time `json:"birth_date"       gorm:"not null"`
	BirthDateExact bool      `json:"birth_date_exact" gorm:"not null;default:false"`
	WeightGrams    *int      `json:"weight_grams"     gorm:"default:null"`
	LifeStage      *string   `json:"life_stage"       gorm:"type:varchar(20);default:null"`
	Size           *string   `json:"size"             gorm:"type:varchar(20);default:null"`

	// Perfil ampliado (todos opcionales para mantener compatibilidad)
	Sex                   *string    `json:"sex"                     gorm:"type:varchar(10);default:null"`
	Color                 *string    `json:"color"                   gorm:"type:varchar(50);default:null"`
	Sterilized            bool       `json:"sterilized"              gorm:"not null;default:false"`
	MicrochipNumber       *string    `json:"microchip_number"        gorm:"type:varchar(50);default:null;index"`
	MicrochipDate         *time.Time `json:"microchip_date"          gorm:"type:date;default:null"`
	Allergies             *string    `json:"allergies"               gorm:"type:text;default:null"`
	ChronicConditions     *string    `json:"chronic_conditions"      gorm:"type:text;default:null"`
	Notes                 *string    `json:"notes"                   gorm:"type:text;default:null"`
	VetName               *string    `json:"vet_name"                gorm:"type:varchar(100);default:null"`
	VetClinic             *string    `json:"vet_clinic"              gorm:"type:varchar(150);default:null"`
	VetPhone              *string    `json:"vet_phone"               gorm:"type:varchar(30);default:null"`
	EmergencyContactName  *string    `json:"emergency_contact_name"  gorm:"type:varchar(100);default:null"`
	EmergencyContactPhone *string    `json:"emergency_contact_phone" gorm:"type:varchar(30);default:null"`
	InsuranceProvider     *string    `json:"insurance_provider"      gorm:"type:varchar(100);default:null"`
	InsurancePolicy       *string    `json:"insurance_policy"        gorm:"type:varchar(100);default:null"`

	CreatedAt time.Time `json:"created_at" gorm:"type:timestamptz;not null;default:now();index:idx_pets_user_created,priority:2"`
	UpdatedAt time.Time `json:"updated_at" gorm:"type:timestamptz;not null;default:now()"`

	// Relaciones
	Exams []Exam `json:"exams" gorm:"foreignKey:PetID"`
}
