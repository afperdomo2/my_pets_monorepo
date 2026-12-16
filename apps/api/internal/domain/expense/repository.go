package expense

import (
	"context"
	"errors"
	"time"

	"github.com/my-pets/api/internal/models"
)

var ErrNotFound = errors.New("expense: not found")

type ListFilters struct {
	PetID    string
	Category string
	From     *time.Time
	To       *time.Time
}

type Repository interface {
	List(ctx context.Context, ownerID string, filters ListFilters, page, perPage int) ([]models.Expense, int64, error)
	Create(ctx context.Context, ownerID string, payload CreatePayload) (models.Expense, error)
	Update(ctx context.Context, id, ownerID string, payload UpdatePayload) (models.Expense, error)
	Delete(ctx context.Context, id, ownerID string) error
	Summary(ctx context.Context, ownerID string, filters SummaryFilters) (SummaryReport, error)
}
