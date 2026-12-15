package medication

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/lib/pq"
	"gorm.io/gorm"

	"github.com/my-pets/api/internal/models"
)

type gormRepo struct {
	db *gorm.DB
}

// NewGormRepo crea el repositorio GORM de medicamentos.
func NewGormRepo(db *gorm.DB) Repository {
	return &gormRepo{db: db}
}

func parseDate(value string) (time.Time, error) {
	return time.Parse("2006-01-02", value)
}

func parseOptionalDate(value *string) (*time.Time, error) {
	if value == nil || *value == "" {
		return nil, nil
	}
	parsed, err := parseDate(*value)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}

func petBelongsToOwner(tx *gorm.DB, petID, ownerID string) error {
	var count int64
	if err := tx.Model(&models.Pet{}).
		Where("id = ? AND user_id = ?", petID, ownerID).
		Count(&count).Error; err != nil {
		return fmt.Errorf("medication: verificar mascota: %w", err)
	}
	if count == 0 {
		return ErrNotFound
	}
	return nil
}

func normalizeRoute(route string) string {
	if route == "" {
		return "oral"
	}
	return route
}

func (r *gormRepo) List(ctx context.Context, ownerID, petID, status string) ([]models.Medication, error) {
	query := r.db.WithContext(ctx).
		Preload("Pet").
		Where("user_id = ?", ownerID)
	if petID != "" {
		query = query.Where("pet_id = ?", petID)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}
	var meds []models.Medication
	if err := query.Order("CASE status WHEN 'active' THEN 0 WHEN 'paused' THEN 1 ELSE 2 END, start_date DESC, created_at DESC").Find(&meds).Error; err != nil {
		return nil, fmt.Errorf("medication.List: %w", err)
	}
	return meds, nil
}

func (r *gormRepo) GetByID(ctx context.Context, id, ownerID string) (models.Medication, error) {
	var med models.Medication
	result := r.db.WithContext(ctx).Preload("Pet").
		Where("id = ? AND user_id = ?", id, ownerID).First(&med)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return models.Medication{}, ErrNotFound
	}
	if result.Error != nil {
		return models.Medication{}, fmt.Errorf("medication.GetByID: %w", result.Error)
	}
	return med, nil
}

func (r *gormRepo) Create(ctx context.Context, ownerID string, payload CreatePayload, times []string) (models.Medication, error) {
	startDate, err := parseDate(payload.StartDate)
	if err != nil {
		return models.Medication{}, fmt.Errorf("medication.Create: fecha inicio inválida: %w", err)
	}
	endDate, err := parseOptionalDate(payload.EndDate)
	if err != nil {
		return models.Medication{}, fmt.Errorf("medication.Create: fecha fin inválida: %w", err)
	}
	if err := petBelongsToOwner(r.db.WithContext(ctx), payload.PetID, ownerID); err != nil {
		return models.Medication{}, err
	}
	med := models.Medication{
		PetID:         payload.PetID,
		UserID:        ownerID,
		Name:          payload.Name,
		Dose:          payload.Dose,
		Route:         normalizeRoute(payload.Route),
		FrequencyType: payload.FrequencyType,
		IntervalValue: payload.IntervalValue,
		Times:         pq.StringArray(times),
		StartDate:     startDate,
		EndDate:       endDate,
		Status:        "active",
		Reason:        payload.Reason,
		Prescriber:    payload.Prescriber,
		Instructions:  payload.Instructions,
	}
	if err := r.db.WithContext(ctx).Create(&med).Error; err != nil {
		return models.Medication{}, fmt.Errorf("medication.Create: %w", err)
	}
	return r.GetByID(ctx, med.ID, ownerID)
}

func (r *gormRepo) Update(ctx context.Context, id, ownerID string, payload UpdatePayload, times []string) (models.Medication, error) {
	startDate, err := parseDate(payload.StartDate)
	if err != nil {
		return models.Medication{}, fmt.Errorf("medication.Update: fecha inicio inválida: %w", err)
	}
	endDate, err := parseOptionalDate(payload.EndDate)
	if err != nil {
		return models.Medication{}, fmt.Errorf("medication.Update: fecha fin inválida: %w", err)
	}
	med, err := r.GetByID(ctx, id, ownerID)
	if err != nil {
		return models.Medication{}, err
	}
	med.Name = payload.Name
	med.Dose = payload.Dose
	med.Route = normalizeRoute(payload.Route)
	med.FrequencyType = payload.FrequencyType
	med.IntervalValue = payload.IntervalValue
	med.Times = pq.StringArray(times)
	med.StartDate = startDate
	med.EndDate = endDate
	med.Reason = payload.Reason
	med.Prescriber = payload.Prescriber
	med.Instructions = payload.Instructions
	if err := r.db.WithContext(ctx).Save(&med).Error; err != nil {
		return models.Medication{}, fmt.Errorf("medication.Update: %w", err)
	}
	return r.GetByID(ctx, med.ID, ownerID)
}

func (r *gormRepo) UpdateStatus(ctx context.Context, id, ownerID, status string) (models.Medication, error) {
	med, err := r.GetByID(ctx, id, ownerID)
	if err != nil {
		return models.Medication{}, err
	}
	med.Status = status
	if err := r.db.WithContext(ctx).Model(&med).Update("status", status).Error; err != nil {
		return models.Medication{}, fmt.Errorf("medication.UpdateStatus: %w", err)
	}
	return r.GetByID(ctx, id, ownerID)
}

func (r *gormRepo) Delete(ctx context.Context, id, ownerID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var med models.Medication
		result := tx.Where("id = ? AND user_id = ?", id, ownerID).First(&med)
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		if result.Error != nil {
			return fmt.Errorf("medication.Delete: %w", result.Error)
		}
		if err := tx.Where("medication_id = ?", id).Delete(&models.MedicationLog{}).Error; err != nil {
			return fmt.Errorf("medication.Delete logs: %w", err)
		}
		if err := tx.Delete(&models.Medication{}, "id = ?", id).Error; err != nil {
			return fmt.Errorf("medication.Delete: %w", err)
		}
		return nil
	})
}

func (r *gormRepo) Today(ctx context.Context, ownerID string, date, now time.Time) (TodayResponse, error) {
	day := dateOnly(date)
	var meds []models.Medication
	if err := r.db.WithContext(ctx).Preload("Pet").
		Where("user_id = ? AND status = ?", ownerID, "active").
		Order("created_at ASC").
		Find(&meds).Error; err != nil {
		return TodayResponse{}, fmt.Errorf("medication.Today meds: %w", err)
	}

	// Cargar logs del día para todos los medicamentos del usuario.
	var logs []models.MedicationLog
	if err := r.db.WithContext(ctx).
		Where("user_id = ? AND scheduled_date = ?", ownerID, day).
		Find(&logs).Error; err != nil {
		return TodayResponse{}, fmt.Errorf("medication.Today logs: %w", err)
	}
	logBySlot := make(map[string]models.MedicationLog, len(logs))
	for _, log := range logs {
		key := log.MedicationID + "|" + log.ScheduledTime
		logBySlot[key] = log
	}

	resp := TodayResponse{
		Date:     day.Format("2006-01-02"),
		Doses:    make([]TodayDose, 0),
		AsNeeded: make([]MedicationSummary, 0),
	}

	for _, med := range meds {
		petName := ""
		if med.Pet.ID != "" {
			petName = med.Pet.Name
		}
		if med.FrequencyType == "as_needed" {
			resp.AsNeeded = append(resp.AsNeeded, MedicationSummary{
				ID:           med.ID,
				PetID:        med.PetID,
				PetName:      petName,
				Name:         med.Name,
				Dose:         med.Dose,
				Route:        med.Route,
				Instructions: med.Instructions,
				Times:        []string(med.Times),
			})
			continue
		}
		hasEnd := med.EndDate != nil
		var end time.Time
		if hasEnd {
			end = *med.EndDate
		}
		if !IsDueOnDate(med.FrequencyType, med.IntervalValue, med.StartDate, end, hasEnd, day) {
			continue
		}
		for _, scheduledTime := range med.Times {
			dose := TodayDose{
				MedicationID:  med.ID,
				PetID:         med.PetID,
				PetName:       petName,
				Name:          med.Name,
				Dose:          med.Dose,
				Route:         med.Route,
				ScheduledTime: scheduledTime,
				Status:        "pending",
				Instructions:  med.Instructions,
			}
			if log, ok := logBySlot[med.ID+"|"+scheduledTime]; ok {
				dose.Status = log.Status
				logID := log.ID
				dose.LogID = &logID
				dose.AdministeredAt = &log.AdministeredAt
				dose.Notes = log.Notes
			} else if IsPastScheduledTime(day, scheduledTime, now) {
				dose.Status = "missed"
			}
			resp.Doses = append(resp.Doses, dose)
		}
	}
	return resp, nil
}

func (r *gormRepo) ListLogs(ctx context.Context, medicationID, ownerID string) ([]models.MedicationLog, error) {
	if _, err := r.GetByID(ctx, medicationID, ownerID); err != nil {
		return nil, err
	}
	var logs []models.MedicationLog
	if err := r.db.WithContext(ctx).
		Where("medication_id = ? AND user_id = ?", medicationID, ownerID).
		Order("scheduled_date DESC, scheduled_time DESC, created_at DESC").
		Find(&logs).Error; err != nil {
		return nil, fmt.Errorf("medication.ListLogs: %w", err)
	}
	return logs, nil
}

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "duplicate key") || strings.Contains(msg, "23505")
}

func (r *gormRepo) CreateLog(ctx context.Context, medicationID, ownerID string, payload LogPayload, now time.Time) (models.MedicationLog, error) {
	med, err := r.GetByID(ctx, medicationID, ownerID)
	if err != nil {
		return models.MedicationLog{}, err
	}
	scheduledDate, err := parseDate(payload.ScheduledDate)
	if err != nil {
		return models.MedicationLog{}, fmt.Errorf("%w: fecha inválida", ErrInvalid)
	}
	scheduledTime, err := NormalizeTimes([]string{payload.ScheduledTime})
	if err != nil || len(scheduledTime) == 0 {
		return models.MedicationLog{}, fmt.Errorf("%w: horario inválido", ErrInvalid)
	}
	timeStr := scheduledTime[0]

	if med.FrequencyType != "as_needed" {
		hasEnd := med.EndDate != nil
		var end time.Time
		if hasEnd {
			end = *med.EndDate
		}
		if !IsDueOnDate(med.FrequencyType, med.IntervalValue, med.StartDate, end, hasEnd, scheduledDate) {
			return models.MedicationLog{}, fmt.Errorf("%w: la fecha no corresponde a una toma programada", ErrInvalid)
		}
		found := false
		for _, t := range med.Times {
			if t == timeStr {
				found = true
				break
			}
		}
		if !found {
			return models.MedicationLog{}, fmt.Errorf("%w: el horario no está programado para este medicamento", ErrInvalid)
		}
	}

	var existing models.MedicationLog
	result := r.db.WithContext(ctx).
		Where("medication_id = ? AND scheduled_date = ? AND scheduled_time = ?", med.ID, scheduledDate, timeStr).
		First(&existing)
	if result.Error == nil {
		return models.MedicationLog{}, ErrAlreadyLogged
	}
	if !errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return models.MedicationLog{}, fmt.Errorf("medication.CreateLog verificar duplicado: %w", result.Error)
	}

	log := models.MedicationLog{
		MedicationID:   med.ID,
		PetID:          med.PetID,
		UserID:         ownerID,
		ScheduledDate:  scheduledDate,
		ScheduledTime:  timeStr,
		Status:         payload.Status,
		AdministeredAt: now,
		Notes:          payload.Notes,
	}
	if err := r.db.WithContext(ctx).Create(&log).Error; err != nil {
		if isUniqueViolation(err) {
			return models.MedicationLog{}, ErrAlreadyLogged
		}
		return models.MedicationLog{}, fmt.Errorf("medication.CreateLog: %w", err)
	}
	return log, nil
}

func (r *gormRepo) DeleteLog(ctx context.Context, logID, ownerID string) error {
	result := r.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", logID, ownerID).
		Delete(&models.MedicationLog{})
	if result.Error != nil {
		return fmt.Errorf("medication.DeleteLog: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
