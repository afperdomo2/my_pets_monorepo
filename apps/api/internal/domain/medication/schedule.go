package medication

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// NormalizeTimes valida formato HH:MM, elimina duplicados y ordena los horarios.
// Devuelve un slice vacío (no nil) cuando no hay horarios.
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

// ValidateSchedule valida la coherencia entre frecuencia, intervalo y horarios.
func ValidateSchedule(frequencyType string, intervalValue *int, times []string) error {
	switch frequencyType {
	case "daily":
		if len(times) == 0 {
			return fmt.Errorf("para frecuencia diaria debés indicar al menos un horario")
		}
	case "every_days":
		if intervalValue == nil || *intervalValue < 1 {
			return fmt.Errorf("para frecuencia cada N días debés indicar el intervalo")
		}
		if len(times) == 0 {
			return fmt.Errorf("para frecuencia cada N días debés indicar al menos un horario")
		}
	case "as_needed":
		// Sin horarios fijos: no requiere validación adicional.
	default:
		return fmt.Errorf("frecuencia inválida")
	}
	return nil
}

func dateOnly(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// IsDueOnDate indica si un medicamento tiene tomas programadas en la fecha dada.
func IsDueOnDate(frequencyType string, intervalValue *int, startDate, endDate time.Time, hasEnd bool, date time.Time) bool {
	d := dateOnly(date)
	start := dateOnly(startDate)
	if d.Before(start) {
		return false
	}
	if hasEnd && d.After(dateOnly(endDate)) {
		return false
	}
	switch frequencyType {
	case "daily":
		return true
	case "every_days":
		if intervalValue == nil || *intervalValue < 1 {
			return false
		}
		days := int(d.Sub(start).Hours() / 24)
		return days >= 0 && days%*intervalValue == 0
	default:
		return false
	}
}

// ScheduledDoseStatus calcula el estado de una toma programada sin log asociado.
func ScheduledDoseStatus(date time.Time, scheduledTime string, now time.Time) string {
	d := dateOnly(date)
	n := dateOnly(now)
	if d.Before(n) {
		return "missed"
	}
	if d.After(n) {
		return "pending"
	}
	return "pending"
}

// IsPastScheduledTime indica si la hora programada de hoy ya pasó.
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
