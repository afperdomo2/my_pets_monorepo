package pet

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/my-pets/api/internal/models"
)

// gormRepo implements Repository using GORM.
type gormRepo struct {
	db *gorm.DB
}

// NewGormRepo creates a new GORM-backed pet repository.
func NewGormRepo(db *gorm.DB) Repository {
	return &gormRepo{db: db}
}

func (r *gormRepo) GetPaginated(ctx context.Context, userID string, page, perPage int) ([]models.Pet, int64, error) {
	var pets []models.Pet
	var total int64

	base := r.db.WithContext(ctx).Model(&models.Pet{}).Where("user_id = ?", userID)

	if err := base.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("pet.GetPaginated count: %w", err)
	}

	offset := (page - 1) * perPage
	if err := base.Order("created_at DESC").Limit(perPage).Offset(offset).Find(&pets).Error; err != nil {
		return nil, 0, fmt.Errorf("pet.GetPaginated: %w", err)
	}

	return pets, total, nil
}

func (r *gormRepo) GetByID(ctx context.Context, id, userID string) (models.Pet, error) {
	var p models.Pet
	result := r.db.WithContext(ctx).Where("id = ? AND user_id = ?", id, userID).First(&p)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return models.Pet{}, ErrNotFound
	}
	if result.Error != nil {
		return models.Pet{}, fmt.Errorf("pet.GetByID: %w", result.Error)
	}
	return p, nil
}

// parseOptionalDate convierte una fecha opcional "YYYY-MM-DD" en *time.Time.
func parseOptionalDate(value *string) (*time.Time, error) {
	if value == nil || *value == "" {
		return nil, nil
	}
	parsed, err := time.Parse("2006-01-02", *value)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}

func (r *gormRepo) Create(ctx context.Context, userID string, payload CreatePetPayload) (models.Pet, error) {
	birthDate, err := time.Parse("2006-01-02", payload.BirthDate)
	if err != nil {
		return models.Pet{}, fmt.Errorf("pet.Create: invalid birth_date format: %w", err)
	}
	microchipDate, err := parseOptionalDate(payload.MicrochipDate)
	if err != nil {
		return models.Pet{}, fmt.Errorf("pet.Create: invalid microchip_date format: %w", err)
	}

	p := models.Pet{
		UserID:                userID,
		Name:                  payload.Name,
		Species:               payload.Species,
		Breed:                 payload.Breed,
		BirthDate:             birthDate,
		BirthDateExact:        payload.BirthDateExact,
		WeightGrams:           payload.WeightGrams,
		LifeStage:             payload.LifeStage,
		Size:                  payload.Size,
		Sex:                   payload.Sex,
		Color:                 payload.Color,
		Sterilized:            payload.Sterilized,
		MicrochipNumber:       payload.MicrochipNumber,
		MicrochipDate:         microchipDate,
		Allergies:             payload.Allergies,
		ChronicConditions:     payload.ChronicConditions,
		Notes:                 payload.Notes,
		VetName:               payload.VetName,
		VetClinic:             payload.VetClinic,
		VetPhone:              payload.VetPhone,
		EmergencyContactName:  payload.EmergencyContactName,
		EmergencyContactPhone: payload.EmergencyContactPhone,
		InsuranceProvider:     payload.InsuranceProvider,
		InsurancePolicy:       payload.InsurancePolicy,
	}

	if err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if result := tx.Create(&p); result.Error != nil {
			return fmt.Errorf("pet.Create: %w", result.Error)
		}
		// Si se registra peso inicial, crear la primera medición del historial.
		if p.WeightGrams != nil && *p.WeightGrams > 0 {
			now := time.Now().UTC()
			measuredAt := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
			entry := models.WeightEntry{
				PetID:       p.ID,
				UserID:      userID,
				WeightGrams: *p.WeightGrams,
				MeasuredAt:  measuredAt,
			}
			if result := tx.Create(&entry); result.Error != nil {
				return fmt.Errorf("pet.Create weight entry: %w", result.Error)
			}
		}
		return nil
	}); err != nil {
		return models.Pet{}, err
	}
	return p, nil
}

func (r *gormRepo) Update(ctx context.Context, id, userID string, payload UpdatePetPayload) (models.Pet, error) {
	var p models.Pet
	result := r.db.WithContext(ctx).Where("id = ? AND user_id = ?", id, userID).First(&p)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return models.Pet{}, ErrNotFound
	}
	if result.Error != nil {
		return models.Pet{}, fmt.Errorf("pet.Update: %w", result.Error)
	}

	birthDate, err := time.Parse("2006-01-02", payload.BirthDate)
	if err != nil {
		return models.Pet{}, fmt.Errorf("pet.Update: invalid birth_date format: %w", err)
	}
	microchipDate, err := parseOptionalDate(payload.MicrochipDate)
	if err != nil {
		return models.Pet{}, fmt.Errorf("pet.Update: invalid microchip_date format: %w", err)
	}

	p.Name = payload.Name
	p.Breed = payload.Breed
	p.BirthDate = birthDate
	p.BirthDateExact = payload.BirthDateExact
	p.Size = payload.Size
	p.LifeStage = payload.LifeStage // recalculated by handler for dogs; nil for other species
	// WeightGrams is intentionally not updated here.
	// Species is intentionally not updated here — it cannot be changed after creation.
	p.Sex = payload.Sex
	p.Color = payload.Color
	p.Sterilized = payload.Sterilized
	p.MicrochipNumber = payload.MicrochipNumber
	p.MicrochipDate = microchipDate
	p.Allergies = payload.Allergies
	p.ChronicConditions = payload.ChronicConditions
	p.Notes = payload.Notes
	p.VetName = payload.VetName
	p.VetClinic = payload.VetClinic
	p.VetPhone = payload.VetPhone
	p.EmergencyContactName = payload.EmergencyContactName
	p.EmergencyContactPhone = payload.EmergencyContactPhone
	p.InsuranceProvider = payload.InsuranceProvider
	p.InsurancePolicy = payload.InsurancePolicy

	if result := r.db.WithContext(ctx).Save(&p); result.Error != nil {
		return models.Pet{}, fmt.Errorf("pet.Update: %w", result.Error)
	}
	return p, nil
}

func (r *gormRepo) Delete(ctx context.Context, id, userID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var examIDs []string
		if err := tx.Model(&models.Exam{}).
			Where("pet_id = ?", id).
			Pluck("id", &examIDs).Error; err != nil {
			return fmt.Errorf("pet.Delete: obtener exam_ids: %w", err)
		}
		if len(examIDs) > 0 {
			if err := tx.Where("exam_id IN ?", examIDs).
				Delete(&models.ExamResult{}).Error; err != nil {
				return fmt.Errorf("pet.Delete exam_results: %w", err)
			}
		}
		if err := tx.Where("pet_id = ?", id).
			Delete(&models.Exam{}).Error; err != nil {
			return fmt.Errorf("pet.Delete exams: %w", err)
		}

		var healthRecordIDs []string
		if err := tx.Model(&models.HealthRecord{}).
			Where("pet_id = ?", id).
			Pluck("id", &healthRecordIDs).Error; err != nil {
			return fmt.Errorf("pet.Delete: obtener health_record_ids: %w", err)
		}
		if len(healthRecordIDs) > 0 {
			if err := tx.Where("health_record_id IN ?", healthRecordIDs).
				Delete(&models.VaccineApplication{}).Error; err != nil {
				return fmt.Errorf("pet.Delete vaccine_applications: %w", err)
			}
		}
		if err := tx.Where("pet_id = ?", id).
			Delete(&models.HealthRecord{}).Error; err != nil {
			return fmt.Errorf("pet.Delete health_records: %w", err)
		}

		if err := tx.Where("pet_id = ?", id).
			Delete(&models.WeightEntry{}).Error; err != nil {
			return fmt.Errorf("pet.Delete weight_entries: %w", err)
		}

		if err := tx.Where("pet_id = ?", id).
			Delete(&models.MedicationLog{}).Error; err != nil {
			return fmt.Errorf("pet.Delete medication_logs: %w", err)
		}
		if err := tx.Where("pet_id = ?", id).
			Delete(&models.Medication{}).Error; err != nil {
			return fmt.Errorf("pet.Delete medications: %w", err)
		}

		if err := tx.Where("pet_id = ?", id).
			Delete(&models.CareLog{}).Error; err != nil {
			return fmt.Errorf("pet.Delete care_logs: %w", err)
		}
		if err := tx.Where("pet_id = ?", id).
			Delete(&models.CareTask{}).Error; err != nil {
			return fmt.Errorf("pet.Delete care_tasks: %w", err)
		}
		if err := tx.Where("pet_id = ?", id).
			Delete(&models.Expense{}).Error; err != nil {
			return fmt.Errorf("pet.Delete expenses: %w", err)
		}
		if err := tx.Where("pet_id = ?", id).
			Delete(&models.Appointment{}).Error; err != nil {
			return fmt.Errorf("pet.Delete appointments: %w", err)
		}

		result := tx.Where("id = ? AND user_id = ?", id, userID).
			Delete(&models.Pet{})
		if result.Error != nil {
			return fmt.Errorf("pet.Delete: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return ErrNotFound
		}
		return nil
	})
}

func (r *gormRepo) CountByOwner(ctx context.Context, userID string) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&models.Pet{}).Where("user_id = ?", userID).Count(&count).Error; err != nil {
		return 0, fmt.Errorf("pet.CountByOwner: %w", err)
	}
	return count, nil
}

func (r *gormRepo) CountByOwners(ctx context.Context, ownerIDs []string) (map[string]int64, error) {
	counts := make(map[string]int64, len(ownerIDs))
	if len(ownerIDs) == 0 {
		return counts, nil
	}

	var rows []struct {
		UserID string
		Count  int64
	}
	if err := r.db.WithContext(ctx).
		Model(&models.Pet{}).
		Select("user_id, COUNT(*) AS count").
		Where("user_id IN ?", ownerIDs).
		Group("user_id").
		Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("pet.CountByOwners: %w", err)
	}
	for _, row := range rows {
		counts[row.UserID] = row.Count
	}
	return counts, nil
}
