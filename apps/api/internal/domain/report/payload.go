package report

import "time"

// Estados posibles de cobertura de un ítem del esquema preventivo.
const (
	ItemStatusUpToDate = "up_to_date"
	ItemStatusOverdue  = "overdue"
	ItemStatusMissing  = "missing"
)

// Estados posibles de cobertura de una mascota.
const (
	PetStatusUpToDate       = "up_to_date"
	PetStatusOverdue        = "overdue"
	PetStatusIncomplete     = "incomplete"
	PetStatusNoRequirements = "no_requirements"
)

// CoverageSummary resume la cobertura preventiva de todas las mascotas del usuario.
type CoverageSummary struct {
	TotalPets          int `json:"total_pets"`
	UpToDatePets       int `json:"up_to_date_pets"`
	PetsWithOverdue    int `json:"pets_with_overdue"`
	PetsWithMissing    int `json:"pets_with_missing"`
	TotalRequiredItems int `json:"total_required_items"`
	UpToDateItems      int `json:"up_to_date_items"`
	OverdueItems       int `json:"overdue_items"`
	MissingItems       int `json:"missing_items"`
}

// CoverageItem representa el estado de un ítem obligatorio del catálogo para una mascota.
type CoverageItem struct {
	HealthCatalogID string     `json:"health_catalog_id"`
	Name            string     `json:"name"`
	Category        string     `json:"category"`
	FrequencyMonths *int       `json:"frequency_months"`
	Status          string     `json:"status"`
	RecordID        *string    `json:"record_id"`
	LastAppliedDate *time.Time `json:"last_applied_date"`
	NextDueDate     *time.Time `json:"next_due_date"`
}

// PetCoverage agrupa la cobertura preventiva de una mascota.
type PetCoverage struct {
	PetID         string         `json:"pet_id"`
	PetName       string         `json:"pet_name"`
	Species       string         `json:"species"`
	Breed         string         `json:"breed"`
	Status        string         `json:"status"`
	TotalRequired int            `json:"total_required"`
	UpToDateCount int            `json:"up_to_date_count"`
	OverdueCount  int            `json:"overdue_count"`
	MissingCount  int            `json:"missing_count"`
	Items         []CoverageItem `json:"items"`
}

// CoverageReport es la respuesta de GET /api/v1/reports/coverage.
type CoverageReport struct {
	Summary CoverageSummary `json:"summary"`
	Pets    []PetCoverage   `json:"pets"`
}

// PetInfo contiene los datos de la mascota para el informe de salud.
type PetInfo struct {
	ID                    string     `json:"id"`
	Name                  string     `json:"name"`
	Species               string     `json:"species"`
	Breed                 string     `json:"breed"`
	BirthDate             time.Time  `json:"birth_date"`
	BirthDateExact        bool       `json:"birth_date_exact"`
	WeightGrams           *int       `json:"weight_grams"`
	LifeStage             *string    `json:"life_stage"`
	Size                  *string    `json:"size"`
	Sex                   *string    `json:"sex"`
	Color                 *string    `json:"color"`
	Sterilized            bool       `json:"sterilized"`
	MicrochipNumber       *string    `json:"microchip_number"`
	MicrochipDate         *time.Time `json:"microchip_date"`
	Allergies             *string    `json:"allergies"`
	ChronicConditions     *string    `json:"chronic_conditions"`
	Notes                 *string    `json:"notes"`
	VetName               *string    `json:"vet_name"`
	VetClinic             *string    `json:"vet_clinic"`
	VetPhone              *string    `json:"vet_phone"`
	EmergencyContactName  *string    `json:"emergency_contact_name"`
	EmergencyContactPhone *string    `json:"emergency_contact_phone"`
	InsuranceProvider     *string    `json:"insurance_provider"`
	InsurancePolicy       *string    `json:"insurance_policy"`
	CreatedAt             time.Time  `json:"created_at"`
	UpdatedAt             time.Time  `json:"updated_at"`
}

// WeightReport representa una medición de peso dentro del informe.
type WeightReport struct {
	ID          string    `json:"id"`
	WeightGrams int       `json:"weight_grams"`
	MeasuredAt  time.Time `json:"measured_at"`
	Notes       *string   `json:"notes"`
}

// MedicationReport representa un medicamento o tratamiento dentro del informe.
type MedicationReport struct {
	ID            string     `json:"id"`
	Name          string     `json:"name"`
	Dose          string     `json:"dose"`
	Route         string     `json:"route"`
	FrequencyType string     `json:"frequency_type"`
	IntervalValue *int       `json:"interval_value"`
	Times         []string   `json:"times"`
	StartDate     time.Time  `json:"start_date"`
	EndDate       *time.Time `json:"end_date"`
	Status        string     `json:"status"`
	Reason        *string    `json:"reason"`
	Prescriber    *string    `json:"prescriber"`
	Instructions  *string    `json:"instructions"`
}

// ApplicationReport representa una dosis aplicada dentro del informe.
type ApplicationReport struct {
	ID              string    `json:"id"`
	ApplicationDate time.Time `json:"application_date"`
	Notes           *string   `json:"notes"`
}

// HealthRecordReport representa un registro de vacuna o desparasitación en el informe.
type HealthRecordReport struct {
	ID                string              `json:"id"`
	Category          string              `json:"category"`
	Name              string              `json:"name"`
	ApplicationDate   time.Time           `json:"application_date"`
	LastDoseDate      *time.Time          `json:"last_dose_date"`
	NextDoseDate      *time.Time          `json:"next_dose_date"`
	Notes             *string             `json:"notes"`
	TotalDoses        *int                `json:"total_doses"`
	AppliedDosesCount int                 `json:"applied_doses_count"`
	Applications      []ApplicationReport `json:"applications"`
}

// ExamResultReport representa un resultado de parámetro de un examen.
type ExamResultReport struct {
	ID            string  `json:"id"`
	ParameterName string  `json:"parameter_name"`
	Value         string  `json:"value"`
	Unit          *string `json:"unit"`
}

// ExamReport representa un examen veterinario con sus resultados.
type ExamReport struct {
	ID            string             `json:"id"`
	Name          string             `json:"name"`
	Reason        *string            `json:"reason"`
	Status        string             `json:"status"`
	ScheduledDate *time.Time         `json:"scheduled_date"`
	CompletedDate *time.Time         `json:"completed_date"`
	Notes         *string            `json:"notes"`
	Results       []ExamResultReport `json:"results"`
}

// PetHealthReport es la respuesta de GET /api/v1/reports/pets/:pet_id.
type PetHealthReport struct {
	OwnerName     string               `json:"owner_name"`
	Pet           PetInfo              `json:"pet"`
	GeneratedAt   time.Time            `json:"generated_at"`
	Coverage      PetCoverage          `json:"coverage"`
	HealthRecords []HealthRecordReport `json:"health_records"`
	Exams         []ExamReport         `json:"exams"`
	Weights       []WeightReport       `json:"weights"`
	Medications   []MedicationReport   `json:"medications"`
}
