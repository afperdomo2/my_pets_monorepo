package report

import (
	"testing"
	"time"

	"github.com/lib/pq"
	"github.com/my-pets/api/internal/models"
	"github.com/stretchr/testify/require"
)

func timePtr(t time.Time) *time.Time { return &t }
func intPtr(n int) *int              { return &n }
func strPtr(s string) *string        { return &s }

func TestBuildCoverage_ItemStatuses(t *testing.T) {
	today := time.Date(2026, 1, 10, 15, 0, 0, 0, time.UTC)
	past := time.Date(2026, 1, 9, 0, 0, 0, 0, time.UTC)
	tomorrow := time.Date(2026, 1, 11, 0, 0, 0, 0, time.UTC)

	catalog := []models.HealthCatalog{
		{
			ID:              "cat-1",
			Name:            "Rabia",
			Category:        "vaccine",
			Species:         pq.StringArray{"dog"},
			FrequencyMonths: intPtr(12),
			IsMandatory:     true,
		},
	}
	pet := models.Pet{ID: "pet-1", Name: "Nala", Species: "dog"}

	tests := []struct {
		name       string
		records    []models.HealthRecord
		wantStatus string
		wantPet    string
		wantCounts [3]int // up_to_date, overdue, missing
	}{
		{
			name:       "missing when no record exists",
			records:    nil,
			wantStatus: ItemStatusMissing,
			wantPet:    PetStatusIncomplete,
			wantCounts: [3]int{0, 0, 1},
		},
		{
			name: "overdue when next dose is in the past and doses remain",
			records: []models.HealthRecord{{
				ID: "rec-1", PetID: "pet-1", HealthCatalogID: strPtr("cat-1"),
				ApplicationDate: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
				LastDoseDate:    timePtr(time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC)),
				NextDoseDate:    timePtr(past), TotalDoses: intPtr(2), AppliedDosesCount: 1,
			}},
			wantStatus: ItemStatusOverdue,
			wantPet:    PetStatusOverdue,
			wantCounts: [3]int{0, 1, 0},
		},
		{
			name: "up_to_date when next dose is in the future",
			records: []models.HealthRecord{{
				ID: "rec-2", PetID: "pet-1", HealthCatalogID: strPtr("cat-1"),
				ApplicationDate: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
				NextDoseDate:    timePtr(tomorrow), TotalDoses: intPtr(2), AppliedDosesCount: 1,
			}},
			wantStatus: ItemStatusUpToDate,
			wantPet:    PetStatusUpToDate,
			wantCounts: [3]int{1, 0, 0},
		},
		{
			name: "up_to_date when next dose is today (boundary)",
			records: []models.HealthRecord{{
				ID: "rec-3", PetID: "pet-1", HealthCatalogID: strPtr("cat-1"),
				ApplicationDate: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
				NextDoseDate:    timePtr(today), TotalDoses: intPtr(2), AppliedDosesCount: 1,
			}},
			wantStatus: ItemStatusUpToDate,
			wantPet:    PetStatusUpToDate,
			wantCounts: [3]int{1, 0, 0},
		},
		{
			name: "up_to_date when all doses are applied even with past next dose",
			records: []models.HealthRecord{{
				ID: "rec-4", PetID: "pet-1", HealthCatalogID: strPtr("cat-1"),
				ApplicationDate: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
				NextDoseDate:    timePtr(past), TotalDoses: intPtr(2), AppliedDosesCount: 2,
			}},
			wantStatus: ItemStatusUpToDate,
			wantPet:    PetStatusUpToDate,
			wantCounts: [3]int{1, 0, 0},
		},
		{
			name: "up_to_date when there is no next dose",
			records: []models.HealthRecord{{
				ID: "rec-5", PetID: "pet-1", HealthCatalogID: strPtr("cat-1"),
				ApplicationDate: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
				TotalDoses:      intPtr(1), AppliedDosesCount: 1,
			}},
			wantStatus: ItemStatusUpToDate,
			wantPet:    PetStatusUpToDate,
			wantCounts: [3]int{1, 0, 0},
		},
		{
			name: "overdue when total doses is null and next dose is past",
			records: []models.HealthRecord{{
				ID: "rec-6", PetID: "pet-1", HealthCatalogID: strPtr("cat-1"),
				ApplicationDate: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
				NextDoseDate:    timePtr(past), TotalDoses: nil, AppliedDosesCount: 1,
			}},
			wantStatus: ItemStatusOverdue,
			wantPet:    PetStatusOverdue,
			wantCounts: [3]int{0, 1, 0},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			report := BuildCoverage([]models.Pet{pet}, catalog, tt.records, today)

			require.Len(t, report.Pets, 1)
			pc := report.Pets[0]
			require.Len(t, pc.Items, 1)
			require.Equal(t, tt.wantStatus, pc.Items[0].Status)
			require.Equal(t, tt.wantPet, pc.Status)
			require.Equal(t, tt.wantCounts[0], pc.UpToDateCount)
			require.Equal(t, tt.wantCounts[1], pc.OverdueCount)
			require.Equal(t, tt.wantCounts[2], pc.MissingCount)

			if tt.wantStatus == ItemStatusMissing {
				require.Nil(t, pc.Items[0].RecordID)
				require.Nil(t, pc.Items[0].LastAppliedDate)
				require.Nil(t, pc.Items[0].NextDueDate)
			} else {
				require.NotNil(t, pc.Items[0].RecordID)
				require.NotNil(t, pc.Items[0].LastAppliedDate)
			}
		})
	}
}

func TestBuildCoverage_SummaryAndAggregation(t *testing.T) {
	now := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
	past := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	future := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)

	dog := models.Pet{ID: "pet-dog", Name: "Nala", Species: "dog", Breed: "Labrador"}
	cat := models.Pet{ID: "pet-cat", Name: "Michi", Species: "cat", Breed: "Siamés"}
	fish := models.Pet{ID: "pet-fish", Name: "Burbuja", Species: "fish"}

	catalog := []models.HealthCatalog{
		{ID: "cat-rabies", Name: "Rabia", Category: "vaccine", Species: pq.StringArray{"dog"}, IsMandatory: true},
		{ID: "cat-dewormer", Name: "Desparasitante", Category: "deworming", Species: pq.StringArray{"dog", "cat"}, IsMandatory: true},
		{ID: "cat-optional", Name: "Opcional", Category: "vaccine", Species: pq.StringArray{"dog"}, IsMandatory: false},
		{ID: "cat-exam", Name: "Examen de catálogo", Category: "exam", Species: pq.StringArray{"dog"}, IsMandatory: true},
	}

	records := []models.HealthRecord{
		{
			ID: "rec-rabies", PetID: "pet-dog", HealthCatalogID: strPtr("cat-rabies"),
			Category: "vaccine", Name: "Rabia",
			ApplicationDate: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
			NextDoseDate:    timePtr(past), TotalDoses: intPtr(2), AppliedDosesCount: 1,
		},
		{
			ID: "rec-dewormer-cat", PetID: "pet-cat", HealthCatalogID: strPtr("cat-dewormer"),
			Category: "deworming", Name: "Desparasitante",
			ApplicationDate: time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC),
			NextDoseDate:    timePtr(future), TotalDoses: nil, AppliedDosesCount: 1,
		},
	}

	report := BuildCoverage([]models.Pet{dog, cat, fish}, catalog, records, now)

	require.Len(t, report.Pets, 3)
	byID := map[string]PetCoverage{}
	for _, pc := range report.Pets {
		byID[pc.PetID] = pc
	}

	dogCoverage := byID["pet-dog"]
	require.Equal(t, PetStatusOverdue, dogCoverage.Status)
	require.Equal(t, 2, dogCoverage.TotalRequired)
	require.Equal(t, 1, dogCoverage.OverdueCount)
	require.Equal(t, 1, dogCoverage.MissingCount)
	require.Equal(t, 0, dogCoverage.UpToDateCount)
	require.Len(t, dogCoverage.Items, 2)
	require.Equal(t, "cat-dewormer", dogCoverage.Items[0].HealthCatalogID)
	require.Equal(t, "cat-rabies", dogCoverage.Items[1].HealthCatalogID)

	catCoverage := byID["pet-cat"]
	require.Equal(t, PetStatusUpToDate, catCoverage.Status)
	require.Equal(t, 1, catCoverage.TotalRequired)
	require.Equal(t, 1, catCoverage.UpToDateCount)

	fishCoverage := byID["pet-fish"]
	require.Equal(t, PetStatusNoRequirements, fishCoverage.Status)
	require.Equal(t, 0, fishCoverage.TotalRequired)
	require.NotNil(t, fishCoverage.Items)
	require.Empty(t, fishCoverage.Items)

	require.Equal(t, CoverageSummary{
		TotalPets:          3,
		UpToDatePets:       1,
		PetsWithOverdue:    1,
		PetsWithMissing:    1,
		TotalRequiredItems: 3,
		UpToDateItems:      1,
		OverdueItems:       1,
		MissingItems:       1,
	}, report.Summary)
}

func TestBuildCoverage_LatestRecordWins(t *testing.T) {
	now := time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC)
	pet := models.Pet{ID: "pet-1", Name: "Nala", Species: "dog"}
	catalog := []models.HealthCatalog{
		{ID: "cat-1", Name: "Rabia", Category: "vaccine", Species: pq.StringArray{"dog"}, IsMandatory: true},
	}

	older := models.HealthRecord{
		ID: "rec-old", PetID: "pet-1", HealthCatalogID: strPtr("cat-1"),
		ApplicationDate: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
		LastDoseDate:    timePtr(time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)),
		NextDoseDate:    timePtr(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)),
		TotalDoses:      nil, AppliedDosesCount: 1,
	}
	newer := models.HealthRecord{
		ID: "rec-new", PetID: "pet-1", HealthCatalogID: strPtr("cat-1"),
		ApplicationDate: time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC),
		LastDoseDate:    timePtr(time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC)),
		NextDoseDate:    timePtr(time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)),
		TotalDoses:      nil, AppliedDosesCount: 1,
	}

	// El orden en la entrada no debe importar: gana el de fecha más reciente.
	report := BuildCoverage([]models.Pet{pet}, catalog, []models.HealthRecord{newer, older}, now)

	require.Len(t, report.Pets[0].Items, 1)
	item := report.Pets[0].Items[0]
	require.Equal(t, ItemStatusUpToDate, item.Status)
	require.NotNil(t, item.RecordID)
	require.Equal(t, "rec-new", *item.RecordID)
	require.NotNil(t, item.LastAppliedDate)
	require.True(t, item.LastAppliedDate.Equal(time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC)))
	require.NotNil(t, item.NextDueDate)
	require.True(t, item.NextDueDate.Equal(time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)))
}

func TestBuildCoverage_IgnoresManualRecords(t *testing.T) {
	now := time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC)
	pet := models.Pet{ID: "pet-1", Name: "Nala", Species: "dog"}
	catalog := []models.HealthCatalog{
		{ID: "cat-1", Name: "Rabia", Category: "vaccine", Species: pq.StringArray{"dog"}, IsMandatory: true},
	}
	manual := models.HealthRecord{
		ID: "rec-manual", PetID: "pet-1", HealthCatalogID: nil,
		Category: "vaccine", Name: "Rabia",
		ApplicationDate: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
	}

	report := BuildCoverage([]models.Pet{pet}, catalog, []models.HealthRecord{manual}, now)

	require.Equal(t, ItemStatusMissing, report.Pets[0].Items[0].Status)
	require.Equal(t, PetStatusIncomplete, report.Pets[0].Status)
}

func TestBuildCoverage_EmptyInputs(t *testing.T) {
	report := BuildCoverage(nil, nil, nil, time.Now())

	require.NotNil(t, report.Pets)
	require.Empty(t, report.Pets)
	require.Equal(t, CoverageSummary{}, report.Summary)
}
