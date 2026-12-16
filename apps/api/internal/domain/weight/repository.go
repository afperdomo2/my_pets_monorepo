package weight

import (
	"context"
	"errors"

	"github.com/my-pets/api/internal/models"
)

// ErrNotFound indica que la mascota o la medición no existen o no pertenecen al usuario.
var ErrNotFound = errors.New("weight: not found")

// Repository define la persistencia del historial de peso.
type Repository interface {
	// ListByPet retorna las mediciones de una mascota ordenadas de más antigua a más reciente.
	ListByPet(ctx context.Context, petID, ownerID string) ([]models.WeightEntry, error)
	// Create registra una medición y sincroniza el peso actual de la mascota.
	Create(ctx context.Context, petID, ownerID string, payload CreatePayload) (models.WeightEntry, error)
	// Update actualiza una medición existente y sincroniza el peso actual.
	Update(ctx context.Context, id, ownerID string, payload UpdatePayload) (models.WeightEntry, error)
	// Delete elimina una medición y recalcula el peso actual de la mascota.
	Delete(ctx context.Context, id, ownerID string) error
}
