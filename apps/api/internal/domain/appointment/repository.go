package appointment

import (
	"context"
	"errors"
	"time"

	"github.com/my-pets/api/internal/models"
)

var ErrNotFound = errors.New("appointment: not found")

type Repository interface {
	List(ctx context.Context, ownerID, petID, scope string, page, perPage int) ([]models.Appointment, int64, error)
	Upcoming(ctx context.Context, ownerID string, now time.Time, limit int) ([]models.Appointment, error)
	Create(ctx context.Context, ownerID string, payload CreatePayload) (models.Appointment, error)
	Update(ctx context.Context, id, ownerID string, payload UpdatePayload) (models.Appointment, error)
	UpdateStatus(ctx context.Context, id, ownerID, status string) (models.Appointment, error)
	Delete(ctx context.Context, id, ownerID string) error
}
