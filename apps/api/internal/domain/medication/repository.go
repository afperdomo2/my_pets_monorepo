package medication

import (
	"context"
	"errors"
	"time"

	"github.com/my-pets/api/internal/models"
)

var (
	// ErrNotFound indica que el medicamento, mascota o log no existe o no pertenece al usuario.
	ErrNotFound = errors.New("medication: not found")
	// ErrAlreadyLogged indica que ya existe un registro para esa toma programada.
	ErrAlreadyLogged = errors.New("medication: dose already logged")
	// ErrInvalid indica que la toma no corresponde a un horario o fecha programada.
	ErrInvalid = errors.New("medication: invalid dose slot")
)

// Repository define la persistencia del dominio de medicamentos.
type Repository interface {
	List(ctx context.Context, ownerID, petID, status string) ([]models.Medication, error)
	GetByID(ctx context.Context, id, ownerID string) (models.Medication, error)
	Create(ctx context.Context, ownerID string, payload CreatePayload, times []string) (models.Medication, error)
	Update(ctx context.Context, id, ownerID string, payload UpdatePayload, times []string) (models.Medication, error)
	UpdateStatus(ctx context.Context, id, ownerID, status string) (models.Medication, error)
	Delete(ctx context.Context, id, ownerID string) error
	Today(ctx context.Context, ownerID string, date, now time.Time) (TodayResponse, error)
	ListLogs(ctx context.Context, medicationID, ownerID string) ([]models.MedicationLog, error)
	CreateLog(ctx context.Context, medicationID, ownerID string, payload LogPayload, now time.Time) (models.MedicationLog, error)
	DeleteLog(ctx context.Context, logID, ownerID string) error
}
