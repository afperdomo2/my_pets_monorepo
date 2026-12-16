//go:build integration

package report

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/lib/pq"
	"github.com/my-pets/api/internal/database/testutil"
	"github.com/my-pets/api/internal/models"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func uid(s string) string {
	return "00000000-0000-0000-0000-" + s
}

func seedReportData(t *testing.T, db *gorm.DB) time.Time {
	t.Helper()

	userA := uid("000000000101")
	userB := uid("000000000102")
	petDog := uid("000000000201")
	petCat := uid("000000000202")
	petB := uid("000000000203")

	catalogRabies := uid("000000000301")
	catalogDewormer := uid("000000000302")
	catalogOptional := uid("000000000303")
	catalogExam := uid("000000000304")

	require.NoError(t, db.Create(&models.User{ID: userA, Name: "User A", Email: "report-a@test.com"}).Error)
	require.NoError(t, db.Create(&models.User{ID: userB, Name: "User B", Email: "report-b@test.com"}).Error)

	birth := time.Date(2022, 3, 1, 0, 0, 0, 0, time.UTC)
	for _, pet := range []models.Pet{
		{ID: petDog, UserID: userA, Name: "Nala", Species: "dog", Breed: "Labrador", BirthDate: birth},
		{ID: petCat, UserID: userA, Name: "Michi", Species: "cat", Breed: "Siamés", BirthDate: birth},
		{ID: petB, UserID: userB, Name: "Rex", Species: "dog", Breed: "Mestizo", BirthDate: birth},
	} {
		require.NoError(t, db.Create(&pet).Error)
	}

	for _, entry := range []models.HealthCatalog{
		{ID: catalogRabies, Name: "Rabia", Category: "vaccine", Species: pq.StringArray{"dog"}, FrequencyMonths: intPtr(12), IsMandatory: true},
		{ID: catalogDewormer, Name: "Desparasitante", Category: "deworming", Species: pq.StringArray{"dog", "cat"}, FrequencyMonths: intPtr(3), IsMandatory: true},
		{ID: catalogOptional, Name: "Opcional", Category: "vaccine", Species: pq.StringArray{"dog"}, IsMandatory: false},
		{ID: catalogExam, Name: "Examen de catálogo", Category: "exam", Species: pq.StringArray{"dog"}, IsMandatory: true},
	} {
		require.NoError(t, db.Create(&entry).Error)
	}

	// Rabia para Nala: registro viejo vencido y registro nuevo al día.
	require.NoError(t, db.Create(&models.HealthRecord{
		ID: uid("000000000401"), PetID: petDog, UserID: userA,
		HealthCatalogID: &catalogRabies, Category: "vaccine", Name: "Rabia",
		ApplicationDate: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		LastDoseDate:    timePtr(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)),
		NextDoseDate:    timePtr(time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)),
		TotalDoses:      intPtr(1), AppliedDosesCount: 1,
	}).Error)
	require.NoError(t, db.Create(&models.HealthRecord{
		ID: uid("000000000402"), PetID: petDog, UserID: userA,
		HealthCatalogID: &catalogRabies, Category: "vaccine", Name: "Rabia",
		ApplicationDate: time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
		LastDoseDate:    timePtr(time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)),
		NextDoseDate:    timePtr(time.Date(2027, 1, 5, 0, 0, 0, 0, time.UTC)),
		TotalDoses:      intPtr(2), AppliedDosesCount: 1,
	}).Error)
	require.NoError(t, db.Create(&models.VaccineApplication{
		ID: uid("000000000501"), HealthRecordID: uid("000000000402"),
		ApplicationDate: time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
		Notes:           strPtr("Primera dosis"),
	}).Error)
	require.NoError(t, db.Create(&models.VaccineApplication{
		ID: uid("000000000502"), HealthRecordID: uid("000000000402"),
		ApplicationDate: time.Date(2026, 1, 6, 0, 0, 0, 0, time.UTC),
		Notes:           strPtr("Refuerzo"),
	}).Error)

	// Registro manual de Nala (sin catálogo), se muestra en el informe pero no cuenta en cobertura.
	require.NoError(t, db.Create(&models.HealthRecord{
		ID: uid("000000000403"), PetID: petDog, UserID: userA,
		HealthCatalogID: nil, Category: "deworming", Name: "Manual",
		ApplicationDate: time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC),
	}).Error)

	// Michi (gata de A) con desparasitación al día.
	require.NoError(t, db.Create(&models.HealthRecord{
		ID: uid("000000000404"), PetID: petCat, UserID: userA,
		HealthCatalogID: &catalogDewormer, Category: "deworming", Name: "Desparasitante",
		ApplicationDate: time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC),
		LastDoseDate:    timePtr(time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC)),
		NextDoseDate:    timePtr(time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)),
	}).Error)

	// Rex (perro de B) con rabia al día; no debe aparecer en los reportes de A.
	require.NoError(t, db.Create(&models.HealthRecord{
		ID: uid("000000000405"), PetID: petB, UserID: userB,
		HealthCatalogID: &catalogRabies, Category: "vaccine", Name: "Rabia",
		ApplicationDate: time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC),
		LastDoseDate:    timePtr(time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC)),
		NextDoseDate:    timePtr(time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)),
	}).Error)

	// Exámenes de Nala: uno completado con resultados y uno programado.
	require.NoError(t, db.Create(&models.Exam{
		ID: uid("000000000601"), PetID: petDog, UserID: userA,
		Name: "Análisis de sangre", Status: "completed",
		ScheduledDate: timePtr(time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)),
		CompletedDate: timePtr(time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)),
	}).Error)
	require.NoError(t, db.Create(&models.Exam{
		ID: uid("000000000602"), PetID: petDog, UserID: userA,
		Name: "Control anual", Status: "scheduled",
		ScheduledDate: timePtr(time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)),
	}).Error)
	require.NoError(t, db.Create(&models.ExamResult{
		ID: uid("000000000701"), ExamID: uid("000000000601"),
		ParameterName: "Glucosa", Value: "90", Unit: strPtr("mg/dL"),
	}).Error)

	return time.Date(2026, 2, 15, 12, 0, 0, 0, time.UTC)
}

func findPetCoverage(t *testing.T, report CoverageReport, petID string) PetCoverage {
	t.Helper()
	for _, pc := range report.Pets {
		if pc.PetID == petID {
			return pc
		}
	}
	t.Fatalf("pet %s not found in coverage report", petID)
	return PetCoverage{}
}

func TestGormRepo_GetCoverage(t *testing.T) {
	db, cleanup := testutil.NewPostgres(t)
	defer cleanup()

	now := seedReportData(t, db)
	repo := NewGormRepo(db)

	report, err := repo.GetCoverage(context.Background(), uid("000000000101"), now)
	require.NoError(t, err)

	require.Len(t, report.Pets, 2)

	dog := findPetCoverage(t, report, uid("000000000201"))
	require.Equal(t, "Nala", dog.PetName)
	require.Equal(t, PetStatusIncomplete, dog.Status)
	require.Equal(t, 2, dog.TotalRequired)
	require.Equal(t, 1, dog.UpToDateCount)
	require.Equal(t, 1, dog.MissingCount)
	require.Len(t, dog.Items, 2)

	rabiesFound := false
	dewormerFound := false
	for _, item := range dog.Items {
		switch item.HealthCatalogID {
		case uid("000000000301"):
			rabiesFound = true
			require.Equal(t, ItemStatusUpToDate, item.Status)
			require.NotNil(t, item.RecordID)
			require.Equal(t, uid("000000000402"), *item.RecordID)
		case uid("000000000302"):
			dewormerFound = true
			require.Equal(t, ItemStatusMissing, item.Status)
			require.Nil(t, item.RecordID)
		case uid("000000000303"), uid("000000000304"):
			t.Fatalf("catalog entry %s should not appear in coverage", item.HealthCatalogID)
		}
	}
	require.True(t, rabiesFound)
	require.True(t, dewormerFound)

	cat := findPetCoverage(t, report, uid("000000000202"))
	require.Equal(t, PetStatusUpToDate, cat.Status)
	require.Equal(t, 1, cat.TotalRequired)
	require.Equal(t, 1, cat.UpToDateCount)
	require.Equal(t, 0, cat.MissingCount)

	require.Equal(t, CoverageSummary{
		TotalPets:          2,
		UpToDatePets:       1,
		PetsWithOverdue:    0,
		PetsWithMissing:    1,
		TotalRequiredItems: 3,
		UpToDateItems:      2,
		OverdueItems:       0,
		MissingItems:       1,
	}, report.Summary)

	// Aislamiento: el reporte de B solo contiene su mascota (Rex tiene rabia
	// al día pero le falta la desparasitación obligatoria).
	reportB, err := repo.GetCoverage(context.Background(), uid("000000000102"), now)
	require.NoError(t, err)
	require.Len(t, reportB.Pets, 1)
	require.Equal(t, uid("000000000203"), reportB.Pets[0].PetID)
	require.Equal(t, PetStatusIncomplete, reportB.Pets[0].Status)
	require.Equal(t, 1, reportB.Pets[0].UpToDateCount)
	require.Equal(t, 1, reportB.Pets[0].MissingCount)
}

func TestGormRepo_GetPetHealthReport(t *testing.T) {
	db, cleanup := testutil.NewPostgres(t)
	defer cleanup()

	now := seedReportData(t, db)
	repo := NewGormRepo(db)

	petReport, err := repo.GetPetHealthReport(
		context.Background(), uid("000000000201"), uid("000000000101"), now,
	)
	require.NoError(t, err)

	require.Equal(t, uid("000000000201"), petReport.Pet.ID)
	require.Equal(t, "Nala", petReport.Pet.Name)
	require.Equal(t, "dog", petReport.Pet.Species)
	require.Equal(t, "Labrador", petReport.Pet.Breed)
	require.True(t, petReport.GeneratedAt.Equal(now))

	require.Equal(t, PetStatusIncomplete, petReport.Coverage.Status)
	require.Equal(t, 2, petReport.Coverage.TotalRequired)

	// Registros ordenados por fecha descendente: rabia nueva, manual, rabia vieja.
	require.Len(t, petReport.HealthRecords, 3)
	require.Equal(t, uid("000000000402"), petReport.HealthRecords[0].ID)
	require.Len(t, petReport.HealthRecords[0].Applications, 2)
	require.Equal(t, uid("000000000501"), petReport.HealthRecords[0].Applications[0].ID)
	require.Equal(t, uid("000000000502"), petReport.HealthRecords[0].Applications[1].ID)
	require.Equal(t, uid("000000000403"), petReport.HealthRecords[1].ID)
	require.Equal(t, uid("000000000401"), petReport.HealthRecords[2].ID)

	// Exámenes ordenados por fecha del evento descendente: programado (marzo) y completado (febrero).
	require.Len(t, petReport.Exams, 2)
	require.Equal(t, uid("000000000602"), petReport.Exams[0].ID)
	require.Equal(t, uid("000000000601"), petReport.Exams[1].ID)
	require.Len(t, petReport.Exams[1].Results, 1)
	require.Equal(t, "Glucosa", petReport.Exams[1].Results[0].ParameterName)
	require.Equal(t, "90", petReport.Exams[1].Results[0].Value)
	require.NotNil(t, petReport.Exams[1].Results[0].Unit)
	require.Equal(t, "mg/dL", *petReport.Exams[1].Results[0].Unit)
}

func TestGormRepo_GetPetHealthReport_OtherUserIsolation(t *testing.T) {
	db, cleanup := testutil.NewPostgres(t)
	defer cleanup()

	now := seedReportData(t, db)
	repo := NewGormRepo(db)

	// Mascota de A consultada por B.
	_, err := repo.GetPetHealthReport(
		context.Background(), uid("000000000201"), uid("000000000102"), now,
	)
	require.True(t, errors.Is(err, ErrNotFound))

	// Mascota de B consultada por A.
	_, err = repo.GetPetHealthReport(
		context.Background(), uid("000000000203"), uid("000000000101"), now,
	)
	require.True(t, errors.Is(err, ErrNotFound))

	// Mascota inexistente.
	_, err = repo.GetPetHealthReport(
		context.Background(), uid("000000000999"), uid("000000000101"), now,
	)
	require.True(t, errors.Is(err, ErrNotFound))
}
