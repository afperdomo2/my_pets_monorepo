package medication

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func date(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func TestNormalizeTimes(t *testing.T) {
	t.Run("ordena y deduplica", func(t *testing.T) {
		got, err := NormalizeTimes([]string{"20:00", "8:00", "08:00", "  "})
		require.NoError(t, err)
		require.Equal(t, []string{"08:00", "20:00"}, got)
	})

	t.Run("formato inválido", func(t *testing.T) {
		_, err := NormalizeTimes([]string{"25:99"})
		require.Error(t, err)
	})

	t.Run("vacío devuelve slice vacío", func(t *testing.T) {
		got, err := NormalizeTimes(nil)
		require.NoError(t, err)
		require.NotNil(t, got)
		require.Empty(t, got)
	})
}

func TestValidateSchedule(t *testing.T) {
	interval := 3
	require.NoError(t, ValidateSchedule("daily", nil, []string{"08:00"}))
	require.Error(t, ValidateSchedule("daily", nil, nil))
	require.NoError(t, ValidateSchedule("every_days", &interval, []string{"08:00"}))
	require.Error(t, ValidateSchedule("every_days", nil, []string{"08:00"}))
	require.Error(t, ValidateSchedule("every_days", &interval, nil))
	require.NoError(t, ValidateSchedule("as_needed", nil, nil))
	require.Error(t, ValidateSchedule("weekly", nil, nil))
}

func TestIsDueOnDate(t *testing.T) {
	interval := 3
	end := date(2026, 2, 10)

	require.True(t, IsDueOnDate("daily", nil, date(2026, 2, 1), time.Time{}, false, date(2026, 2, 5)))
	require.False(t, IsDueOnDate("daily", nil, date(2026, 2, 1), time.Time{}, false, date(2026, 1, 31)))
	require.True(t, IsDueOnDate("daily", nil, date(2026, 2, 1), end, true, date(2026, 2, 10)))
	require.False(t, IsDueOnDate("daily", nil, date(2026, 2, 1), end, true, date(2026, 2, 11)))

	// Cada 3 días desde el 1 de febrero: días 1, 4, 7, 10
	require.True(t, IsDueOnDate("every_days", &interval, date(2026, 2, 1), time.Time{}, false, date(2026, 2, 4)))
	require.False(t, IsDueOnDate("every_days", &interval, date(2026, 2, 1), time.Time{}, false, date(2026, 2, 5)))
	require.False(t, IsDueOnDate("as_needed", nil, date(2026, 2, 1), time.Time{}, false, date(2026, 2, 5)))
}

func TestScheduledStatusHelpers(t *testing.T) {
	day := date(2026, 2, 10)
	now := time.Date(2026, 2, 10, 12, 0, 0, 0, time.UTC)

	require.Equal(t, "missed", ScheduledDoseStatus(date(2026, 2, 9), "08:00", now))
	require.Equal(t, "pending", ScheduledDoseStatus(day, "08:00", now))
	require.True(t, IsPastScheduledTime(day, "08:00", now))
	require.False(t, IsPastScheduledTime(day, "20:00", now))
	require.True(t, IsPastScheduledTime(date(2026, 2, 9), "20:00", now))
	require.False(t, IsPastScheduledTime(date(2026, 2, 11), "08:00", now))
}
