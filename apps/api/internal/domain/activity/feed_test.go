package activity

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestFilterAndPaginate(t *testing.T) {
	pet1, pet2 := "pet-1", "pet-2"
	base := time.Date(2026, 2, 1, 10, 0, 0, 0, time.UTC)
	items := []ActivityItem{
		{ID: "w:1", Type: "weight", PetID: &pet1, OccurredAt: base},
		{ID: "w:2", Type: "weight", PetID: &pet1, OccurredAt: base.Add(2 * time.Hour)},
		{ID: "c:1", Type: "care_log", PetID: &pet2, OccurredAt: base.Add(1 * time.Hour)},
	}

	t.Run("ordena descendente y pagina", func(t *testing.T) {
		report := FilterAndPaginate(items, "", "", 1, 2)
		require.Equal(t, 3, report.Total)
		require.Equal(t, 2, report.TotalPages)
		require.Len(t, report.Data, 2)
		require.Equal(t, "w:2", report.Data[0].ID)
		require.Equal(t, "c:1", report.Data[1].ID)
	})

	t.Run("filtra por mascota y tipo", func(t *testing.T) {
		report := FilterAndPaginate(items, pet2, "care_log", 1, 10)
		require.Equal(t, 1, report.Total)
		require.Equal(t, "c:1", report.Data[0].ID)
	})

	t.Run("página fuera de rango devuelve lista vacía", func(t *testing.T) {
		report := FilterAndPaginate(items, "", "", 5, 10)
		require.Equal(t, 3, report.Total)
		require.Empty(t, report.Data)
	})
}
