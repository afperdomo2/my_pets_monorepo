package pet

// CreatePetPayload is the shape accepted from HTTP clients on create.
// It includes fields that can only be set at creation time (WeightGrams, LifeStage).
type CreatePetPayload struct {
	Name           string  `json:"name"             binding:"required,min=1,max=100"`
	Species        string  `json:"species"          binding:"required,oneof=dog cat bird rabbit fish other"`
	Breed          string  `json:"breed"            binding:"omitempty,max=100"`
	BirthDate      string  `json:"birth_date"       binding:"required"`
	BirthDateExact bool    `json:"birth_date_exact"`
	WeightGrams    *int    `json:"weight_grams"     binding:"omitempty,min=1,max=500000"`
	LifeStage      *string `json:"life_stage"       binding:"omitempty"`
	Size           *string `json:"size"             binding:"omitempty"`

	// Perfil ampliado (opcional)
	Sex                   *string `json:"sex"                     binding:"omitempty,oneof=male female unknown"`
	Color                 *string `json:"color"                   binding:"omitempty,max=50"`
	Sterilized            bool    `json:"sterilized"`
	MicrochipNumber       *string `json:"microchip_number"        binding:"omitempty,max=50"`
	MicrochipDate         *string `json:"microchip_date"          binding:"omitempty,datetime=2006-01-02"`
	Allergies             *string `json:"allergies"               binding:"omitempty,max=2000"`
	ChronicConditions     *string `json:"chronic_conditions"      binding:"omitempty,max=2000"`
	Notes                 *string `json:"notes"                   binding:"omitempty,max=2000"`
	VetName               *string `json:"vet_name"                binding:"omitempty,max=100"`
	VetClinic             *string `json:"vet_clinic"              binding:"omitempty,max=150"`
	VetPhone              *string `json:"vet_phone"               binding:"omitempty,max=30"`
	EmergencyContactName  *string `json:"emergency_contact_name"  binding:"omitempty,max=100"`
	EmergencyContactPhone *string `json:"emergency_contact_phone" binding:"omitempty,max=30"`
	InsuranceProvider     *string `json:"insurance_provider"      binding:"omitempty,max=100"`
	InsurancePolicy       *string `json:"insurance_policy"        binding:"omitempty,max=100"`
}

// UpdatePetPayload is the shape accepted from HTTP clients on update.
// WeightGrams is intentionally excluded — weight is managed via a dedicated weighing log.
// LifeStage is NOT sent by the client; it is computed by the handler and stored here
// before being passed to the repository.
// Species is intentionally excluded — it cannot be changed after creation.
type UpdatePetPayload struct {
	Name           string  `json:"name"             binding:"required,min=1,max=100"`
	Breed          string  `json:"breed"            binding:"omitempty,max=100"`
	BirthDate      string  `json:"birth_date"       binding:"required"`
	BirthDateExact bool    `json:"birth_date_exact"`
	Size           *string `json:"size"             binding:"omitempty"`
	LifeStage      *string `json:"-"` // set by handler, not from client

	// Perfil ampliado (opcional)
	Sex                   *string `json:"sex"                     binding:"omitempty,oneof=male female unknown"`
	Color                 *string `json:"color"                   binding:"omitempty,max=50"`
	Sterilized            bool    `json:"sterilized"`
	MicrochipNumber       *string `json:"microchip_number"        binding:"omitempty,max=50"`
	MicrochipDate         *string `json:"microchip_date"          binding:"omitempty,datetime=2006-01-02"`
	Allergies             *string `json:"allergies"               binding:"omitempty,max=2000"`
	ChronicConditions     *string `json:"chronic_conditions"      binding:"omitempty,max=2000"`
	Notes                 *string `json:"notes"                   binding:"omitempty,max=2000"`
	VetName               *string `json:"vet_name"                binding:"omitempty,max=100"`
	VetClinic             *string `json:"vet_clinic"              binding:"omitempty,max=150"`
	VetPhone              *string `json:"vet_phone"               binding:"omitempty,max=30"`
	EmergencyContactName  *string `json:"emergency_contact_name"  binding:"omitempty,max=100"`
	EmergencyContactPhone *string `json:"emergency_contact_phone" binding:"omitempty,max=30"`
	InsuranceProvider     *string `json:"insurance_provider"      binding:"omitempty,max=100"`
	InsurancePolicy       *string `json:"insurance_policy"        binding:"omitempty,max=100"`
}
