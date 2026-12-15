package activity

import "context"

// Repository calcula el feed de actividad a partir de los datos existentes.
type Repository interface {
	List(ctx context.Context, ownerID, petID, activityType string, page, perPage int) (ActivityReport, error)
}
