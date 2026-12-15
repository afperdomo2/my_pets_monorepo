package care

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// NormalizeTimes valida formato HH:MM, elimina duplicados y ordena los horarios.
func NormalizeTimes(times []string) ([]string, error) {
	result := make([]string, 0, len(times))
	seen := make(map[string]bool)
	for _, raw := range times {
		t := strings.TrimSpace(raw)
		if t == "" {
			continue
		}
		parsed, err := time.Parse("15:04", t)
		if err != nil {
			return nil, fmt.Errorf("horario inválido %q: debe tener formato HH:MM", raw)
		}
		normalized := parsed.Format("15:04")
		if !seen[normalized] {
			seen[normalized] = true
			result = append(result, normalized)
		}
	}
	sort.Strings(result)
	return result, nil
}

// NormalizeWeekdays ordena y elimina días repetidos validando rango 0..6.
func NormalizeWeekdays(days []int) ([]int, error) {
	seen := make(map[int]bool)
	result := make([]int, 0, len(days))
	for _, day := range days {
		if day < 0 || day > 6 {
			return nil, fmt.Errorf("día de la semana inválido: %d", day)
		}
		if !seen[day] {
			seen[day] = true
			result = append(result, day)
		}
	}
	sort.Ints(result)
	return result, nil
}

// ValidateSchedule valida frecuencia, intervalo, días y horarios.
func ValidateSchedule(frequencyType string, intervalValue *int, weekdays []int, times []string) error {
	if len(times) == 0 {
		return fmt.Errorf("debés indicar al menos un horario")
	}
	switch frequencyType {
	case "daily":
		return nil
	case "every_days":
		if intervalValue == nil || *intervalValue < 1 {
			return fmt.Errorf("para frecuencia cada N días debés indicar el intervalo")
		}
		return nil
	case "weekly":
		if len(weekdays) == 0 {
			return fmt.Errorf("para frecuencia semanal debés indicar al menos un día")
		}
		return nil
	default:
		return fmt.Errorf("frecuencia inválida")
	}
}

func dateOnly(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// IsTaskDueOnDate indica si la tarea se repite en la fecha dada.
// Para "every_days" se toma como referencia la fecha de creación de la tarea.
func IsTaskDueOnDate(frequencyType string, intervalValue *int, weekdays []int, createdAt, date time.Time) bool {
	d := dateOnly(date)
	ref := dateOnly(createdAt)
	switch frequencyType {
	case "daily":
		return true
	case "every_days":
		if intervalValue == nil || *intervalValue < 1 {
			return false
		}
		days := int(d.Sub(ref).Hours() / 24)
		if days < 0 {
			return false
		}
		return days%*intervalValue == 0
	case "weekly":
		weekday := int(d.Weekday()) // 0=domingo..6=sábado
		for _, w := range weekdays {
			if w == weekday {
				return true
			}
		}
		return false
	default:
		return false
	}
}

// IsPastScheduledTime indica si la hora programada ya pasó para la fecha dada.
func IsPastScheduledTime(date time.Time, scheduledTime string, now time.Time) bool {
	d := dateOnly(date)
	n := dateOnly(now)
	if d.Before(n) {
		return true
	}
	if d.After(n) {
		return false
	}
	return scheduledTime < now.Format("15:04")
}
