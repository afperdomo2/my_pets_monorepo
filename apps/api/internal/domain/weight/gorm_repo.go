package weight

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/my-pets/api/internal/models"
)

type gormRepo struct {
	db *gorm.DB
}

// NewGormRepo crea el repositorio GORM del historial de peso.
func NewGormRepo(db *gorm.DB) Repository {
	return &gormRepo{db: db}
}

func parseDate(value string) (time.Time, error) {
	return time.Parse("2006-01-02", value)
}

// petBelongsToOwner verifica que la mascota exista y pertenezca al usuario.
func petBelongsToOwner(tx *gorm.DB, petID, ownerID string) error {
	var count int64
	if err := tx.Model(&models.Pet{}).
		Where("id = ? AND user_id = ?", petID, ownerID).
		Count(&count).Error; err != nil {
		return fmt.Errorf("weight: verificar mascota: %w", err)
	}
	if count == 0 {
		return ErrNotFound
	}
	return nil
}

// syncPetWeight actualiza pets.weight_grams con la medición más reciente.
func syncPetWeight(tx *gorm.DB, petID string) error {
	var latest models.WeightEntry
	err := tx.Where("pet_id = ?", petID).
		Order("measured_at DESC, created_at DESC, id DESC").
		First(&latest).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return tx.Model(&models.Pet{}).Where("id = ?", petID).
			Update("weight_grams", nil).Error
	}
	if err != nil {
		return fmt.Errorf("weight: obtener última medición: %w", err)
	}
	if err := tx.Model(&models.Pet{}).Where("id = ?", petID).
		Update("weight_grams", latest.WeightGrams).Error; err != nil {
		return fmt.Errorf("weight: sincronizar peso: %w", err)
	}
	return nil
}

func (r *gormRepo) ListByPet(ctx context.Context, petID, ownerID string) ([]models.WeightEntry, error) {
	if err := petBelongsToOwner(r.db.WithContext(ctx), petID, ownerID); err != nil {
		return nil, err
	}
	var entries []models.WeightEntry
	if err := r.db.WithContext(ctx).
		Where("pet_id = ? AND user_id = ?", petID, ownerID).
		Order("measured_at ASC, created_at ASC, id ASC").
		Find(&entries).Error; err != nil {
		return nil, fmt.Errorf("weight.ListByPet: %w", err)
	}
	return entries, nil
}

func (r *gormRepo) Create(ctx context.Context, petID, ownerID string, payload CreatePayload) (models.WeightEntry, error) {
	measuredAt, err := parseDate(payload.MeasuredAt)
	if err != nil {
		return models.WeightEntry{}, fmt.Errorf("weight.Create: fecha inválida: %w", err)
	}
	var entry models.WeightEntry
	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := petBelongsToOwner(tx, petID, ownerID); err != nil {
			return err
		}
		entry = models.WeightEntry{
			PetID:       petID,
			UserID:      ownerID,
			WeightGrams: payload.WeightGrams,
			MeasuredAt:  measuredAt,
			Notes:       payload.Notes,
		}
		if err := tx.Create(&entry).Error; err != nil {
			return fmt.Errorf("weight.Create: %w", err)
		}
		return syncPetWeight(tx, petID)
	})
	if err != nil {
		return models.WeightEntry{}, err
	}
	return entry, nil
}

func (r *gormRepo) Update(ctx context.Context, id, ownerID string, payload UpdatePayload) (models.WeightEntry, error) {
	measuredAt, err := parseDate(payload.MeasuredAt)
	if err != nil {
		return models.WeightEntry{}, fmt.Errorf("weight.Update: fecha inválida: %w", err)
	}
	var entry models.WeightEntry
	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Where("id = ? AND user_id = ?", id, ownerID).First(&entry)
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		if result.Error != nil {
			return fmt.Errorf("weight.Update: %w", result.Error)
		}
		entry.WeightGrams = payload.WeightGrams
		entry.MeasuredAt = measuredAt
		entry.Notes = payload.Notes
		if err := tx.Save(&entry).Error; err != nil {
			return fmt.Errorf("weight.Update: %w", err)
		}
		return syncPetWeight(tx, entry.PetID)
	})
	if err != nil {
		return models.WeightEntry{}, err
	}
	return entry, nil
}

func (r *gormRepo) Delete(ctx context.Context, id, ownerID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var entry models.WeightEntry
		result := tx.Where("id = ? AND user_id = ?", id, ownerID).First(&entry)
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		if result.Error != nil {
			return fmt.Errorf("weight.Delete: %w", result.Error)
		}
		if err := tx.Delete(&models.WeightEntry{}, "id = ?", id).Error; err != nil {
			return fmt.Errorf("weight.Delete: %w", err)
		}
		return syncPetWeight(tx, entry.PetID)
	})
}
