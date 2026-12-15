package vaccine_application

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/my-pets/api/internal/models"
)

// gormRepo implementa Repository usando GORM.
type gormRepo struct {
	db *gorm.DB
}

// NewGormRepo crea un nuevo repositorio de vaccine_application respaldado por GORM.
func NewGormRepo(db *gorm.DB) Repository {
	return &gormRepo{db: db}
}

// parseDateString convierte una cadena "YYYY-MM-DD" en time.Time.
func parseDateString(s string) (time.Time, error) {
	return time.Parse("2006-01-02", s)
}

func (r *gormRepo) GetByHealthRecordID(ctx context.Context, healthRecordID, ownerID string) ([]models.VaccineApplication, error) {
	var apps []models.VaccineApplication
	result := r.db.WithContext(ctx).
		Model(&models.VaccineApplication{}).
		Joins("JOIN health_records ON health_records.id = vaccine_applications.health_record_id").
		Where("vaccine_applications.health_record_id = ? AND health_records.user_id = ?", healthRecordID, ownerID).
		Order("vaccine_applications.application_date ASC").
		Find(&apps)
	if result.Error != nil {
		return nil, fmt.Errorf("vaccine_application.GetByHealthRecordID: %w", result.Error)
	}
	return apps, nil
}

func (r *gormRepo) GetByID(ctx context.Context, id, ownerID string) (models.VaccineApplication, error) {
	var app models.VaccineApplication
	result := r.db.WithContext(ctx).
		Model(&models.VaccineApplication{}).
		Joins("JOIN health_records ON health_records.id = vaccine_applications.health_record_id").
		Where("vaccine_applications.id = ? AND health_records.user_id = ?", id, ownerID).
		First(&app)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return models.VaccineApplication{}, ErrNotFound
	}
	if result.Error != nil {
		return models.VaccineApplication{}, fmt.Errorf("vaccine_application.GetByID: %w", result.Error)
	}
	return app, nil
}

func (r *gormRepo) Create(ctx context.Context, ownerID string, app models.VaccineApplication) (models.VaccineApplication, error) {
	var count int64
	if err := r.db.WithContext(ctx).
		Model(&models.HealthRecord{}).
		Where("id = ? AND user_id = ?", app.HealthRecordID, ownerID).
		Count(&count).Error; err != nil {
		return models.VaccineApplication{}, fmt.Errorf("vaccine_application.Create ownership: %w", err)
	}
	if count == 0 {
		return models.VaccineApplication{}, ErrNotFound
	}

	result := r.db.WithContext(ctx).Create(&app)
	if result.Error != nil {
		return models.VaccineApplication{}, fmt.Errorf("vaccine_application.Create: %w", result.Error)
	}
	return app, nil
}

func (r *gormRepo) Update(ctx context.Context, ownerID string, app models.VaccineApplication) (models.VaccineApplication, error) {
	if _, err := r.GetByID(ctx, app.ID, ownerID); err != nil {
		return models.VaccineApplication{}, err
	}
	result := r.db.WithContext(ctx).Save(&app)
	if result.Error != nil {
		return models.VaccineApplication{}, fmt.Errorf("vaccine_application.Update: %w", result.Error)
	}
	return app, nil
}

func (r *gormRepo) Delete(ctx context.Context, id, ownerID string) error {
	result := r.db.WithContext(ctx).
		Where("id = ? AND health_record_id IN (?)", id,
			r.db.Model(&models.HealthRecord{}).Select("id").Where("user_id = ?", ownerID)).
		Delete(&models.VaccineApplication{})
	if result.Error != nil {
		return fmt.Errorf("vaccine_application.Delete: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *gormRepo) UpdateHealthRecordAfterApplication(ctx context.Context, healthRecordID, ownerID string, applicationDate string, nextDoseDate *string) error {
	appDate, err := parseDateString(applicationDate)
	if err != nil {
		return fmt.Errorf("vaccine_application.UpdateHealthRecord: formato de fecha inválido: %w", err)
	}

	// Siempre actualizar next_dose_date: si hay fecha usarla, si no (null/empty) poner null.
	var nextDate *time.Time
	if nextDoseDate != nil && *nextDoseDate != "" {
		t, err := parseDateString(*nextDoseDate)
		if err != nil {
			return fmt.Errorf("vaccine_application.UpdateHealthRecord: formato de next_dose_date inválido: %w", err)
		}
		nextDate = &t
	}

	result := r.db.WithContext(ctx).
		Model(&models.HealthRecord{}).
		Where("id = ? AND user_id = ?", healthRecordID, ownerID).
		Updates(map[string]any{
			"last_dose_date":      appDate,
			"applied_doses_count": gorm.Expr("applied_doses_count + 1"),
			"next_dose_date":      nextDate,
		})
	if result.Error != nil {
		return fmt.Errorf("vaccine_application.UpdateHealthRecord: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
