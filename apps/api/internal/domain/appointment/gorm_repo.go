package appointment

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

// NewGormRepo crea el repositorio GORM de citas.
func NewGormRepo(db *gorm.DB) Repository {
	return &gormRepo{db: db}
}

func petBelongsToOwner(tx *gorm.DB, petID, ownerID string) error {
	var count int64
	if err := tx.Model(&models.Pet{}).
		Where("id = ? AND user_id = ?", petID, ownerID).
		Count(&count).Error; err != nil {
		return fmt.Errorf("appointment: verificar mascota: %w", err)
	}
	if count == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *gormRepo) List(ctx context.Context, ownerID, petID, scope string, page, perPage int) ([]models.Appointment, int64, error) {
	var items []models.Appointment
	var total int64
	now := time.Now().UTC()
	base := r.db.WithContext(ctx).Model(&models.Appointment{}).Where("user_id = ?", ownerID)
	if petID != "" {
		base = base.Where("pet_id = ?", petID)
	}
	switch scope {
	case "upcoming":
		base = base.Where("starts_at >= ? AND status = ?", now, "scheduled")
	case "past":
		base = base.Where("starts_at < ? OR status <> ?", now, "scheduled")
	}
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("appointment.List count: %w", err)
	}
	order := "starts_at DESC, created_at DESC"
	if scope == "upcoming" {
		order = "starts_at ASC, created_at ASC"
	}
	offset := (page - 1) * perPage
	if err := base.Order(order).Limit(perPage).Offset(offset).Find(&items).Error; err != nil {
		return nil, 0, fmt.Errorf("appointment.List: %w", err)
	}
	return items, total, nil
}

func (r *gormRepo) Upcoming(ctx context.Context, ownerID string, now time.Time, limit int) ([]models.Appointment, error) {
	if limit < 1 || limit > 50 {
		limit = 5
	}
	var items []models.Appointment
	if err := r.db.WithContext(ctx).
		Where("user_id = ? AND status = ? AND starts_at >= ?", ownerID, "scheduled", now).
		Order("starts_at ASC").
		Limit(limit).
		Find(&items).Error; err != nil {
		return nil, fmt.Errorf("appointment.Upcoming: %w", err)
	}
	return items, nil
}

func (r *gormRepo) Create(ctx context.Context, ownerID string, payload CreatePayload) (models.Appointment, error) {
	if err := petBelongsToOwner(r.db.WithContext(ctx), payload.PetID, ownerID); err != nil {
		return models.Appointment{}, err
	}
	status := payload.Status
	if status == "" {
		status = "scheduled"
	}
	item := models.Appointment{
		UserID:          ownerID,
		PetID:           payload.PetID,
		Title:           payload.Title,
		VetName:         payload.VetName,
		Clinic:          payload.Clinic,
		Address:         payload.Address,
		Phone:           payload.Phone,
		StartsAt:        payload.StartsAt,
		DurationMinutes: payload.DurationMinutes,
		Reason:          payload.Reason,
		Notes:           payload.Notes,
		Status:          status,
	}
	if err := r.db.WithContext(ctx).Create(&item).Error; err != nil {
		return models.Appointment{}, fmt.Errorf("appointment.Create: %w", err)
	}
	return item, nil
}

func (r *gormRepo) Update(ctx context.Context, id, ownerID string, payload UpdatePayload) (models.Appointment, error) {
	var item models.Appointment
	result := r.db.WithContext(ctx).Where("id = ? AND user_id = ?", id, ownerID).First(&item)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return models.Appointment{}, ErrNotFound
	}
	if result.Error != nil {
		return models.Appointment{}, fmt.Errorf("appointment.Update: %w", result.Error)
	}
	if err := petBelongsToOwner(r.db.WithContext(ctx), payload.PetID, ownerID); err != nil {
		return models.Appointment{}, err
	}
	item.PetID = payload.PetID
	item.Title = payload.Title
	item.VetName = payload.VetName
	item.Clinic = payload.Clinic
	item.Address = payload.Address
	item.Phone = payload.Phone
	item.StartsAt = payload.StartsAt
	item.DurationMinutes = payload.DurationMinutes
	item.Reason = payload.Reason
	item.Notes = payload.Notes
	item.Status = payload.Status
	if err := r.db.WithContext(ctx).Save(&item).Error; err != nil {
		return models.Appointment{}, fmt.Errorf("appointment.Update: %w", err)
	}
	return item, nil
}

func (r *gormRepo) UpdateStatus(ctx context.Context, id, ownerID, status string) (models.Appointment, error) {
	var item models.Appointment
	result := r.db.WithContext(ctx).Where("id = ? AND user_id = ?", id, ownerID).First(&item)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return models.Appointment{}, ErrNotFound
	}
	if result.Error != nil {
		return models.Appointment{}, fmt.Errorf("appointment.UpdateStatus: %w", result.Error)
	}
	item.Status = status
	if err := r.db.WithContext(ctx).Model(&item).Update("status", status).Error; err != nil {
		return models.Appointment{}, fmt.Errorf("appointment.UpdateStatus: %w", err)
	}
	return item, nil
}

func (r *gormRepo) Delete(ctx context.Context, id, ownerID string) error {
	result := r.db.WithContext(ctx).Where("id = ? AND user_id = ?", id, ownerID).Delete(&models.Appointment{})
	if result.Error != nil {
		return fmt.Errorf("appointment.Delete: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
