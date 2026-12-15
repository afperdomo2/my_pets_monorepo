package care

import (
	"context"
	"errors"
	"time"

	"github.com/my-pets/api/internal/models"
)

var (
	ErrNotFound      = errors.New("care: not found")
	ErrAlreadyLogged = errors.New("care: task already logged")
	ErrInvalid       = errors.New("care: invalid task slot")
)

// Repository define la persistencia de rutina diaria.
type Repository interface {
	ListTasks(ctx context.Context, ownerID, petID string, active *bool) ([]models.CareTask, error)
	CreateTask(ctx context.Context, ownerID string, payload CreateTaskPayload, times []string, weekdays []int) (models.CareTask, error)
	UpdateTask(ctx context.Context, id, ownerID string, payload UpdateTaskPayload, times []string, weekdays []int) (models.CareTask, error)
	DeleteTask(ctx context.Context, id, ownerID string) error
	Today(ctx context.Context, ownerID string, date, now time.Time) (TodayResponse, error)
	ListLogs(ctx context.Context, ownerID, petID string, from, to *time.Time) ([]models.CareLog, error)
	CreateLog(ctx context.Context, ownerID string, payload LogPayload, now time.Time) (models.CareLog, error)
	DeleteLog(ctx context.Context, logID, ownerID string) error
}
