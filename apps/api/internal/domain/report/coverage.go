package report

import (
	"sort"
	"time"

	"github.com/my-pets/api/internal/models"
)

// BuildCoverage calcula la cobertura preventiva de las mascotas a partir del
// catálogo obligatorio y de los registros de salud vinculados al catálogo.
// Solo se consideran ítems obligatorios de categorías vaccine y deworming
// aplicables a la especie de cada mascota.
// now se usa para comparar fechas por día en UTC.
func BuildCoverage(
	pets []models.Pet,
	catalog []models.HealthCatalog,
	records []models.HealthRecord,
	now time.Time,
) CoverageReport {
	today := dateOnlyUTC(now)
	latestByPetAndCatalog := indexLatestRecords(records)

	report := CoverageReport{
		Pets: make([]PetCoverage, 0, len(pets)),
	}

	for _, pet := range pets {
		petCoverage := PetCoverage{
			PetID:   pet.ID,
			PetName: pet.Name,
			Species: pet.Species,
			Breed:   pet.Breed,
			Items:   make([]CoverageItem, 0),
		}

		applicable := applicableCatalogEntries(catalog, pet.Species)
		petRecords := latestByPetAndCatalog[pet.ID]

		for _, entry := range applicable {
			item := CoverageItem{
				HealthCatalogID: entry.ID,
				Name:            entry.Name,
				Category:        entry.Category,
				FrequencyMonths: entry.FrequencyMonths,
			}

			latest, hasRecord := petRecords[entry.ID]
			if !hasRecord {
				item.Status = ItemStatusMissing
				petCoverage.MissingCount++
			} else {
				item.Status = coverageItemStatus(latest, today)
				recordID := latest.ID
				item.RecordID = &recordID
				item.LastAppliedDate = lastAppliedDate(latest)
				item.NextDueDate = copyTimePtr(latest.NextDoseDate)

				if item.Status == ItemStatusOverdue {
					petCoverage.OverdueCount++
				} else {
					petCoverage.UpToDateCount++
				}
			}

			petCoverage.TotalRequired++
			petCoverage.Items = append(petCoverage.Items, item)
		}

		petCoverage.Status = petCoverageStatus(petCoverage)

		report.Pets = append(report.Pets, petCoverage)
		report.Summary.TotalPets++
		if petCoverage.Status == PetStatusUpToDate {
			report.Summary.UpToDatePets++
		}
		if petCoverage.OverdueCount > 0 {
			report.Summary.PetsWithOverdue++
		}
		if petCoverage.MissingCount > 0 {
			report.Summary.PetsWithMissing++
		}
		report.Summary.TotalRequiredItems += petCoverage.TotalRequired
		report.Summary.UpToDateItems += petCoverage.UpToDateCount
		report.Summary.OverdueItems += petCoverage.OverdueCount
		report.Summary.MissingItems += petCoverage.MissingCount
	}

	return report
}

// applicableCatalogEntries filtra el catálogo a los ítems obligatorios de
// vacuna/desparasitación que aplican a la especie indicada.
func applicableCatalogEntries(catalog []models.HealthCatalog, species string) []models.HealthCatalog {
	result := make([]models.HealthCatalog, 0)
	for _, entry := range catalog {
		if !entry.IsMandatory {
			continue
		}
		if entry.Category != "vaccine" && entry.Category != "deworming" {
			continue
		}
		if !containsString(entry.Species, species) {
			continue
		}
		result = append(result, entry)
	}

	sort.SliceStable(result, func(i, j int) bool {
		if result[i].Category != result[j].Category {
			return result[i].Category < result[j].Category
		}
		return result[i].Name < result[j].Name
	})

	return result
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

// indexLatestRecords agrupa los registros por mascota y catálogo, quedándose
// con el más reciente según la fecha de última dosis/aplicación.
func indexLatestRecords(records []models.HealthRecord) map[string]map[string]models.HealthRecord {
	latest := make(map[string]map[string]models.HealthRecord)
	for _, record := range records {
		if record.HealthCatalogID == nil {
			continue
		}
		catalogID := *record.HealthCatalogID
		if latest[record.PetID] == nil {
			latest[record.PetID] = make(map[string]models.HealthRecord)
		}
		current, exists := latest[record.PetID][catalogID]
		if !exists || isNewerRecord(record, current) {
			latest[record.PetID][catalogID] = record
		}
	}
	return latest
}

func isNewerRecord(candidate, current models.HealthRecord) bool {
	candidateDate := recordReferenceDate(candidate)
	currentDate := recordReferenceDate(current)
	if !candidateDate.Equal(currentDate) {
		return candidateDate.After(currentDate)
	}
	if !candidate.CreatedAt.Equal(current.CreatedAt) {
		return candidate.CreatedAt.After(current.CreatedAt)
	}
	return candidate.ID > current.ID
}

func recordReferenceDate(record models.HealthRecord) time.Time {
	if record.LastDoseDate != nil {
		return dateOnlyUTC(*record.LastDoseDate)
	}
	return dateOnlyUTC(record.ApplicationDate)
}

func coverageItemStatus(record models.HealthRecord, today time.Time) string {
	if hasPendingDose(record) && record.NextDoseDate != nil {
		if dateOnlyUTC(*record.NextDoseDate).Before(today) {
			return ItemStatusOverdue
		}
	}
	return ItemStatusUpToDate
}

func hasPendingDose(record models.HealthRecord) bool {
	if record.NextDoseDate == nil {
		return false
	}
	if record.TotalDoses == nil {
		return true
	}
	return record.AppliedDosesCount < *record.TotalDoses
}

func petCoverageStatus(petCoverage PetCoverage) string {
	if petCoverage.TotalRequired == 0 {
		return PetStatusNoRequirements
	}
	if petCoverage.OverdueCount > 0 {
		return PetStatusOverdue
	}
	if petCoverage.MissingCount > 0 {
		return PetStatusIncomplete
	}
	return PetStatusUpToDate
}

func lastAppliedDate(record models.HealthRecord) *time.Time {
	if record.LastDoseDate != nil {
		t := *record.LastDoseDate
		return &t
	}
	t := record.ApplicationDate
	return &t
}

func copyTimePtr(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	t := *value
	return &t
}

func dateOnlyUTC(value time.Time) time.Time {
	utc := value.UTC()
	return time.Date(utc.Year(), utc.Month(), utc.Day(), 0, 0, 0, 0, time.UTC)
}
