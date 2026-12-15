package care

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func day(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func TestNormalizeTimesAndWeekdays(t *testing.T) {
	times, err := NormalizeTimes([]string{"20:00", "8:00", "08:00"})
	require.NoError(t, err)
	require.Equal(t, []string{"08:00", "20:00"}, times)

	_, err = NormalizeTimes([]string{"99:99"})
	require.Error(t, err)

	weekdays, err := NormalizeWeekdays([]int{5, 1, 5, 0})
	require.NoError(t, err)
	require.Equal(t, []int{0, 1, 5}, weekdays)

	_, err = NormalizeWeekdays([]int{7})
	require.Error(t, err)
}

func TestValidateSchedule(t *testing.T) {
	interval := 2
	require.NoError(t, ValidateSchedule("daily", nil, nil, []string{"08:00"}))
	require.Error(t, ValidateSchedule("daily", nil, nil, nil))
	require.NoError(t, ValidateSchedule("every_days", &interval, nil, []string{"08:00"}))
	require.Error(t, ValidateSchedule("every_days", nil, nil, []string{"08:00"}))
	require.NoError(t, ValidateSchedule("weekly", nil, []int{1}, []string{"08:00"}))
	require.Error(t, ValidateSchedule("weekly", nil, nil, []string{"08:00"}))
}

func TestIsTaskDueOnDate(t *testing.T) {
	interval := 2
	created := day(2026, 2, 1)
	// 1 feb 2026 es domingo
	require.True(t, IsTaskDueOnDate("daily", nil, nil, created, day(2026, 2, 10)))
	require.True(t, IsTaskDueOnDate("every_days", &interval, nil, created, day(2026, 2, 5)))
	require.False(t, IsTaskDueOnDate("every_days", &interval, nil, created, day(2026, 2, 4)))
	require.True(t, IsTaskDueOnDate("weekly", nil, []int{0, 3}, created, day(2026, 2, 4)))
	require.False(t, IsTaskDueOnDate("weekly", nil, []int{0, 3}, created, day(2026, 2, 5)))
}

func TestIsPastScheduledTime(t *testing.T) {
	now := time.Date(2026, 2, 10, 12, 0, 0, 0, time.UTC)
	require.True(t, IsPastScheduledTime(day(2026, 2, 10), "08:00", now))
	require.False(t, IsPastScheduledTime(day(2026, 2, 10), "20:00", now))
	require.True(t, IsPastScheduledTime(day(2026, 2, 9), "20:00", now))
}
