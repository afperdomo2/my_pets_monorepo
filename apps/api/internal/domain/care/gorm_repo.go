package care

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/lib/pq"
	"gorm.io/gorm"

	"github.com/my-pets/api/internal/models"
)

type gormRepo struct {
	db *gorm.DB
}

// NewGormRepo crea el repositorio GORM de rutina diaria.
func NewGormRepo(db *gorm.DB) Repository {
	return &gormRepo{db: db}
}

func parseDate(value string) (time.Time, error) {
	return time.Parse("2006-01-02", value)
}

func normalizeCategory(category string) string {
	if category == "" {
		return "other"
	}
	return category
}

func intArrayToSlice(arr pq.Int64Array) []int {
	result := make([]int, 0, len(arr))
	for _, v := range arr {
		result = append(result, int(v))
	}
	return result
}

func intSliceToArray(values []int) pq.Int64Array {
	result := make(pq.Int64Array, 0, len(values))
	for _, v := range values {
		result = append(result, int64(v))
	}
	return result
}

func petBelongsToOwner(tx *gorm.DB, petID, ownerID string) error {
	var count int64
	if err := tx.Model(&models.Pet{}).
		Where("id = ? AND user_id = ?", petID, ownerID).
		Count(&count).Error; err != nil {
		return fmt.Errorf("care: verificar mascota: %w", err)
	}
	if count == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *gormRepo) ListTasks(ctx context.Context, ownerID, petID string, active *bool) ([]models.CareTask, error) {
	query := r.db.WithContext(ctx).Preload("Pet").Where("user_id = ?", ownerID)
	if petID != "" {
		query = query.Where("pet_id = ?", petID)
	}
	if active != nil {
		query = query.Where("active = ?", *active)
	}
	var tasks []models.CareTask
	if err := query.Order("active DESC, created_at DESC").Find(&tasks).Error; err != nil {
		return nil, fmt.Errorf("care.ListTasks: %w", err)
	}
	return tasks, nil
}

func (r *gormRepo) CreateTask(ctx context.Context, ownerID string, payload CreateTaskPayload, times []string, weekdays []int) (models.CareTask, error) {
	if err := petBelongsToOwner(r.db.WithContext(ctx), payload.PetID, ownerID); err != nil {
		return models.CareTask{}, err
	}
	task := models.CareTask{
		PetID:         payload.PetID,
		UserID:        ownerID,
		Title:         payload.Title,
		Category:      normalizeCategory(payload.Category),
		FrequencyType: payload.FrequencyType,
		IntervalValue: payload.IntervalValue,
		Weekdays:      intSliceToArray(weekdays),
		Times:         pq.StringArray(times),
		Notes:         payload.Notes,
		Active:        true,
	}
	if err := r.db.WithContext(ctx).Create(&task).Error; err != nil {
		return models.CareTask{}, fmt.Errorf("care.CreateTask: %w", err)
	}
	var created models.CareTask
	if err := r.db.WithContext(ctx).Preload("Pet").Where("id = ?", task.ID).First(&created).Error; err != nil {
		return models.CareTask{}, fmt.Errorf("care.CreateTask reload: %w", err)
	}
	return created, nil
}

func (r *gormRepo) UpdateTask(ctx context.Context, id, ownerID string, payload UpdateTaskPayload, times []string, weekdays []int) (models.CareTask, error) {
	var task models.CareTask
	result := r.db.WithContext(ctx).Where("id = ? AND user_id = ?", id, ownerID).First(&task)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return models.CareTask{}, ErrNotFound
	}
	if result.Error != nil {
		return models.CareTask{}, fmt.Errorf("care.UpdateTask: %w", result.Error)
	}
	task.Title = payload.Title
	task.Category = normalizeCategory(payload.Category)
	task.FrequencyType = payload.FrequencyType
	task.IntervalValue = payload.IntervalValue
	task.Weekdays = intSliceToArray(weekdays)
	task.Times = pq.StringArray(times)
	task.Notes = payload.Notes
	task.Active = payload.Active
	if err := r.db.WithContext(ctx).Save(&task).Error; err != nil {
		return models.CareTask{}, fmt.Errorf("care.UpdateTask: %w", err)
	}
	var updated models.CareTask
	if err := r.db.WithContext(ctx).Preload("Pet").Where("id = ?", id).First(&updated).Error; err != nil {
		return models.CareTask{}, fmt.Errorf("care.UpdateTask reload: %w", err)
	}
	return updated, nil
}

func (r *gormRepo) DeleteTask(ctx context.Context, id, ownerID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var task models.CareTask
		result := tx.Where("id = ? AND user_id = ?", id, ownerID).First(&task)
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		if result.Error != nil {
			return fmt.Errorf("care.DeleteTask: %w", result.Error)
		}
		if err := tx.Where("task_id = ?", id).Delete(&models.CareLog{}).Error; err != nil {
			return fmt.Errorf("care.DeleteTask logs: %w", err)
		}
		if err := tx.Delete(&models.CareTask{}, "id = ?", id).Error; err != nil {
			return fmt.Errorf("care.DeleteTask: %w", err)
		}
		return nil
	})
}

func (r *gormRepo) Today(ctx context.Context, ownerID string, date, now time.Time) (TodayResponse, error) {
	day := dateOnly(date)
	var tasks []models.CareTask
	if err := r.db.WithContext(ctx).Preload("Pet").
		Where("user_id = ? AND active = ?", ownerID, true).
		Find(&tasks).Error; err != nil {
		return TodayResponse{}, fmt.Errorf("care.Today tasks: %w", err)
	}

	var logs []models.CareLog
	if err := r.db.WithContext(ctx).
		Where("user_id = ? AND scheduled_date = ?", ownerID, day).
		Find(&logs).Error; err != nil {
		return TodayResponse{}, fmt.Errorf("care.Today logs: %w", err)
	}
	logBySlot := make(map[string]models.CareLog, len(logs))
	for _, log := range logs {
		logBySlot[log.TaskID+"|"+log.ScheduledTime] = log
	}

	resp := TodayResponse{Date: day.Format("2006-01-02"), Tasks: make([]TodayTask, 0)}
	for _, task := range tasks {
		if !IsTaskDueOnDate(task.FrequencyType, task.IntervalValue, intArrayToSlice(task.Weekdays), task.CreatedAt, day) {
			continue
		}
		petName := ""
		if task.Pet.ID != "" {
			petName = task.Pet.Name
		}
		for _, scheduledTime := range task.Times {
			item := TodayTask{
				TaskID:        task.ID,
				PetID:         task.PetID,
				PetName:       petName,
				Title:         task.Title,
				Category:      task.Category,
				ScheduledTime: scheduledTime,
				Status:        "pending",
				TaskNotes:     task.Notes,
			}
			if log, ok := logBySlot[task.ID+"|"+scheduledTime]; ok {
				item.Status = log.Status
				logID := log.ID
				item.LogID = &logID
				item.CompletedAt = &log.CompletedAt
				item.Notes = log.Notes
			} else if IsPastScheduledTime(day, scheduledTime, now) {
				item.Status = "missed"
			}
			resp.Tasks = append(resp.Tasks, item)
		}
	}
	sort.SliceStable(resp.Tasks, func(i, j int) bool {
		if resp.Tasks[i].PetName != resp.Tasks[j].PetName {
			return resp.Tasks[i].PetName < resp.Tasks[j].PetName
		}
		if resp.Tasks[i].ScheduledTime != resp.Tasks[j].ScheduledTime {
			return resp.Tasks[i].ScheduledTime < resp.Tasks[j].ScheduledTime
		}
		return resp.Tasks[i].Title < resp.Tasks[j].Title
	})
	return resp, nil
}

func (r *gormRepo) ListLogs(ctx context.Context, ownerID, petID string, from, to *time.Time) ([]models.CareLog, error) {
	query := r.db.WithContext(ctx).Where("user_id = ?", ownerID)
	if petID != "" {
		query = query.Where("pet_id = ?", petID)
	}
	if from != nil {
		query = query.Where("scheduled_date >= ?", *from)
	}
	if to != nil {
		query = query.Where("scheduled_date <= ?", *to)
	}
	var logs []models.CareLog
	if err := query.Order("scheduled_date DESC, scheduled_time DESC, created_at DESC").Limit(100).Find(&logs).Error; err != nil {
		return nil, fmt.Errorf("care.ListLogs: %w", err)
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

func (r *gormRepo) CreateLog(ctx context.Context, ownerID string, payload LogPayload, now time.Time) (models.CareLog, error) {
	var task models.CareTask
	result := r.db.WithContext(ctx).Where("id = ? AND user_id = ?", payload.TaskID, ownerID).First(&task)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return models.CareLog{}, ErrNotFound
	}
	if result.Error != nil {
		return models.CareLog{}, fmt.Errorf("care.CreateLog task: %w", result.Error)
	}
	if !task.Active {
		return models.CareLog{}, fmt.Errorf("%w: la tarea está inactiva", ErrInvalid)
	}
	scheduledDate, err := parseDate(payload.ScheduledDate)
	if err != nil {
		return models.CareLog{}, fmt.Errorf("%w: fecha inválida", ErrInvalid)
	}
	times, err := NormalizeTimes([]string{payload.ScheduledTime})
	if err != nil || len(times) == 0 {
		return models.CareLog{}, fmt.Errorf("%w: horario inválido", ErrInvalid)
	}
	timeStr := times[0]
	if !IsTaskDueOnDate(task.FrequencyType, task.IntervalValue, intArrayToSlice(task.Weekdays), task.CreatedAt, scheduledDate) {
		return models.CareLog{}, fmt.Errorf("%w: la fecha no corresponde a la tarea", ErrInvalid)
	}
	found := false
	for _, t := range task.Times {
		if t == timeStr {
			found = true
			break
		}
	}
	if !found {
		return models.CareLog{}, fmt.Errorf("%w: el horario no está programado para esta tarea", ErrInvalid)
	}
	var existing models.CareLog
	check := r.db.WithContext(ctx).
		Where("task_id = ? AND scheduled_date = ? AND scheduled_time = ?", task.ID, scheduledDate, timeStr).
		First(&existing)
	if check.Error == nil {
		return models.CareLog{}, ErrAlreadyLogged
	}
	if !errors.Is(check.Error, gorm.ErrRecordNotFound) {
		return models.CareLog{}, fmt.Errorf("care.CreateLog verificar duplicado: %w", check.Error)
	}
	log := models.CareLog{
		TaskID:        task.ID,
		PetID:         task.PetID,
		UserID:        ownerID,
		ScheduledDate: scheduledDate,
		ScheduledTime: timeStr,
		Status:        payload.Status,
		CompletedAt:   now,
		Notes:         payload.Notes,
	}
	if err := r.db.WithContext(ctx).Create(&log).Error; err != nil {
		if isUniqueViolation(err) {
			return models.CareLog{}, ErrAlreadyLogged
		}
		return models.CareLog{}, fmt.Errorf("care.CreateLog: %w", err)
	}
	return log, nil
}

func (r *gormRepo) DeleteLog(ctx context.Context, logID, ownerID string) error {
	result := r.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", logID, ownerID).
		Delete(&models.CareLog{})
	if result.Error != nil {
		return fmt.Errorf("care.DeleteLog: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
