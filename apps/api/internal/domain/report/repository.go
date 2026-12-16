package report

import (
	"context"
	"errors"
	"time"
)

// ErrNotFound indica que la mascota no existe o no pertenece al usuario.
var ErrNotFound = errors.New("report: not found")

// Repository define el contrato de persistencia para el dominio report.
// Todas las operaciones están delimitadas por ownerID (el usuario autenticado).
type Repository interface {
	// GetCoverage calcula la cobertura preventiva de todas las mascotas del usuario.
	GetCoverage(ctx context.Context, ownerID string, now time.Time) (CoverageReport, error)

	// GetPetHealthReport arma el informe de salud completo de una mascota del usuario.
	GetPetHealthReport(ctx context.Context, petID, ownerID string, now time.Time) (PetHealthReport, error)
}
