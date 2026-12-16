package vaccine_application

import (
	"context"
	"errors"

	"github.com/my-pets/api/internal/models"
)

// ErrNotFound se retorna cuando la aplicación de vacuna no existe o no pertenece al usuario.
var ErrNotFound = errors.New("vaccine application not found")

// Repository define el contrato de persistencia para vaccine_application.
// Todas las operaciones se filtran por ownerID usando la relación con health_records.
type Repository interface {
	// GetByHealthRecordID retorna todas las aplicaciones de un health_record del usuario.
	GetByHealthRecordID(ctx context.Context, healthRecordID, ownerID string) ([]models.VaccineApplication, error)

	// GetByID retorna una aplicación por su ID si pertenece al usuario.
	GetByID(ctx context.Context, id, ownerID string) (models.VaccineApplication, error)

	// Create crea una nueva aplicación verificando que el health_record pertenezca al usuario.
	Create(ctx context.Context, ownerID string, app models.VaccineApplication) (models.VaccineApplication, error)

	// Update actualiza una aplicación existente del usuario.
	Update(ctx context.Context, ownerID string, app models.VaccineApplication) (models.VaccineApplication, error)

	// Delete elimina una aplicación del usuario.
	Delete(ctx context.Context, id, ownerID string) error

	// UpdateHealthRecordAfterApplication actualiza last_dose_date, applied_doses_count y next_dose_date en el health_record del usuario.
	UpdateHealthRecordAfterApplication(ctx context.Context, healthRecordID, ownerID string, applicationDate string, nextDoseDate *string) error
}
