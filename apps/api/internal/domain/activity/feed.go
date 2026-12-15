package activity

import (
	"math"
	"sort"
	"strings"
)

// FilterAndPaginate filtra por mascota y tipo, ordena por fecha descendente y pagina.
func FilterAndPaginate(items []ActivityItem, petID, activityType string, page, perPage int) ActivityReport {
	filtered := make([]ActivityItem, 0, len(items))
	for _, item := range items {
		if activityType != "" && item.Type != activityType {
			continue
		}
		if petID != "" && (item.PetID == nil || *item.PetID != petID) {
			continue
		}
		filtered = append(filtered, item)
	}
	sort.SliceStable(filtered, func(i, j int) bool {
		if !filtered[i].OccurredAt.Equal(filtered[j].OccurredAt) {
			return filtered[i].OccurredAt.After(filtered[j].OccurredAt)
		}
		return filtered[i].ID < filtered[j].ID
	})
	total := len(filtered)
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 10
	}
	start := (page - 1) * perPage
	if start > total {
		start = total
	}
	end := start + perPage
	if end > total {
		end = total
	}
	data := make([]ActivityItem, 0, end-start)
	data = append(data, filtered[start:end]...)
	totalPages := 0
	if total > 0 {
		totalPages = int(math.Ceil(float64(total) / float64(perPage)))
	}
	return ActivityReport{
		Data:       data,
		Total:      total,
		Page:       page,
		PerPage:    perPage,
		TotalPages: totalPages,
	}
}

func ptrString(value string) *string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return &value
}
