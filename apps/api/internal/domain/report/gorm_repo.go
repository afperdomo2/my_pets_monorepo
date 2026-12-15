package report

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/my-pets/api/internal/models"
)

// gormRepo implementa Repository usando GORM.
type gormRepo struct {
	db *gorm.DB
}

// NewGormRepo crea una instancia de gormRepo con la conexión dada.
func NewGormRepo(db *gorm.DB) Repository {
	return &gormRepo{db: db}
}

// GetCoverage implementa Repository.GetCoverage.
func (r *gormRepo) GetCoverage(ctx context.Context, ownerID string, now time.Time) (CoverageReport, error) {
	var pets []models.Pet
	if err := r.db.WithContext(ctx).
		Where("user_id = ?", ownerID).
		Order("name ASC, id ASC").
		Find(&pets).Error; err != nil {
		return CoverageReport{}, fmt.Errorf("report.GetCoverage pets: %w", err)
	}

	var catalog []models.HealthCatalog
	if err := r.db.WithContext(ctx).
		Where("is_mandatory = ? AND category IN ?", true, []string{"vaccine", "deworming"}).
		Order("category ASC, name ASC").
		Find(&catalog).Error; err != nil {
		return CoverageReport{}, fmt.Errorf("report.GetCoverage catalog: %w", err)
	}

	var records []models.HealthRecord
	if err := r.db.WithContext(ctx).
		Where("user_id = ? AND health_catalog_id IS NOT NULL", ownerID).
		Find(&records).Error; err != nil {
		return CoverageReport{}, fmt.Errorf("report.GetCoverage records: %w", err)
	}

	return BuildCoverage(pets, catalog, records, now), nil
}

// GetPetHealthReport implementa Repository.GetPetHealthReport.
func (r *gormRepo) GetPetHealthReport(ctx context.Context, petID, ownerID string, now time.Time) (PetHealthReport, error) {
	var pet models.Pet
	result := r.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", petID, ownerID).
		First(&pet)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return PetHealthReport{}, ErrNotFound
	}
	if result.Error != nil {
		return PetHealthReport{}, fmt.Errorf("report.GetPetHealthReport pet: %w", result.Error)
	}

	var owner models.User
	if err := r.db.WithContext(ctx).
		Select("name").
		Where("id = ?", ownerID).
		First(&owner).Error; err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return PetHealthReport{}, fmt.Errorf("report.GetPetHealthReport owner: %w", err)
	}

	var weights []models.WeightEntry
	if err := r.db.WithContext(ctx).
		Where("pet_id = ? AND user_id = ?", petID, ownerID).
		Order("measured_at ASC, created_at ASC, id ASC").
		Find(&weights).Error; err != nil {
		return PetHealthReport{}, fmt.Errorf("report.GetPetHealthReport weights: %w", err)
	}

	var medications []models.Medication
	if err := r.db.WithContext(ctx).
		Where("pet_id = ? AND user_id = ?", petID, ownerID).
		Order("CASE status WHEN 'active' THEN 0 WHEN 'paused' THEN 1 ELSE 2 END, start_date DESC, created_at DESC").
		Find(&medications).Error; err != nil {
		return PetHealthReport{}, fmt.Errorf("report.GetPetHealthReport medications: %w", err)
	}

	var catalog []models.HealthCatalog
	if err := r.db.WithContext(ctx).
		Where("is_mandatory = ? AND category IN ?", true, []string{"vaccine", "deworming"}).
		Where("? = ANY(species)", pet.Species).
		Order("category ASC, name ASC").
		Find(&catalog).Error; err != nil {
		return PetHealthReport{}, fmt.Errorf("report.GetPetHealthReport catalog: %w", err)
	}

	var records []models.HealthRecord
	if err := r.db.WithContext(ctx).
		Preload("VaccineApplications", func(db *gorm.DB) *gorm.DB {
			return db.Order("application_date ASC, created_at ASC")
		}).
		Where("pet_id = ? AND user_id = ?", petID, ownerID).
		Order("COALESCE(last_dose_date, application_date) DESC, created_at DESC, id DESC").
		Find(&records).Error; err != nil {
		return PetHealthReport{}, fmt.Errorf("report.GetPetHealthReport records: %w", err)
	}

	coverageReport := BuildCoverage([]models.Pet{pet}, catalog, records, now)
	var coverage PetCoverage
	if len(coverageReport.Pets) > 0 {
		coverage = coverageReport.Pets[0]
	}

	var exams []models.Exam
	if err := r.db.WithContext(ctx).
		Where("pet_id = ? AND user_id = ?", petID, ownerID).
		Order("COALESCE(completed_date, scheduled_date, created_at) DESC, created_at DESC, id DESC").
		Find(&exams).Error; err != nil {
		return PetHealthReport{}, fmt.Errorf("report.GetPetHealthReport exams: %w", err)
	}

	examIDs := make([]string, 0, len(exams))
	for _, exam := range exams {
		examIDs = append(examIDs, exam.ID)
	}

	resultsByExam := make(map[string][]models.ExamResult)
	if len(examIDs) > 0 {
		var results []models.ExamResult
		if err := r.db.WithContext(ctx).
			Where("exam_id IN ?", examIDs).
			Order("created_at ASC, parameter_name ASC").
			Find(&results).Error; err != nil {
			return PetHealthReport{}, fmt.Errorf("report.GetPetHealthReport exam results: %w", err)
		}
		for _, examResult := range results {
			resultsByExam[examResult.ExamID] = append(resultsByExam[examResult.ExamID], examResult)
		}
	}

	return PetHealthReport{
		OwnerName:     owner.Name,
		Pet:           petInfoFromModel(pet),
		GeneratedAt:   now,
		Coverage:      coverage,
		HealthRecords: healthRecordReportsFromModels(records),
		Exams:         examReportsFromModels(exams, resultsByExam),
		Weights:       weightReportsFromModels(weights),
		Medications:   medicationReportsFromModels(medications),
	}, nil
}

func medicationReportsFromModels(meds []models.Medication) []MedicationReport {
	result := make([]MedicationReport, 0, len(meds))
	for _, med := range meds {
		times := []string(med.Times)
		if times == nil {
			times = []string{}
		}
		result = append(result, MedicationReport{
			ID:            med.ID,
			Name:          med.Name,
			Dose:          med.Dose,
			Route:         med.Route,
			FrequencyType: med.FrequencyType,
			IntervalValue: med.IntervalValue,
			Times:         times,
			StartDate:     med.StartDate,
			EndDate:       med.EndDate,
			Status:        med.Status,
			Reason:        med.Reason,
			Prescriber:    med.Prescriber,
			Instructions:  med.Instructions,
		})
	}
	return result
}

func weightReportsFromModels(weights []models.WeightEntry) []WeightReport {
	result := make([]WeightReport, 0, len(weights))
	for _, weight := range weights {
		result = append(result, WeightReport{
			ID:          weight.ID,
			WeightGrams: weight.WeightGrams,
			MeasuredAt:  weight.MeasuredAt,
			Notes:       weight.Notes,
		})
	}
	return result
}

func petInfoFromModel(pet models.Pet) PetInfo {
	return PetInfo{
		ID:                    pet.ID,
		Name:                  pet.Name,
		Species:               pet.Species,
		Breed:                 pet.Breed,
		BirthDate:             pet.BirthDate,
		BirthDateExact:        pet.BirthDateExact,
		WeightGrams:           pet.WeightGrams,
		LifeStage:             pet.LifeStage,
		Size:                  pet.Size,
		Sex:                   pet.Sex,
		Color:                 pet.Color,
		Sterilized:            pet.Sterilized,
		MicrochipNumber:       pet.MicrochipNumber,
		MicrochipDate:         pet.MicrochipDate,
		Allergies:             pet.Allergies,
		ChronicConditions:     pet.ChronicConditions,
		Notes:                 pet.Notes,
		VetName:               pet.VetName,
		VetClinic:             pet.VetClinic,
		VetPhone:              pet.VetPhone,
		EmergencyContactName:  pet.EmergencyContactName,
		EmergencyContactPhone: pet.EmergencyContactPhone,
		InsuranceProvider:     pet.InsuranceProvider,
		InsurancePolicy:       pet.InsurancePolicy,
		CreatedAt:             pet.CreatedAt,
		UpdatedAt:             pet.UpdatedAt,
	}
}

func healthRecordReportsFromModels(records []models.HealthRecord) []HealthRecordReport {
	result := make([]HealthRecordReport, 0, len(records))
	for _, record := range records {
		applications := make([]ApplicationReport, 0, len(record.VaccineApplications))
		for _, application := range record.VaccineApplications {
			applications = append(applications, ApplicationReport{
				ID:              application.ID,
				ApplicationDate: application.ApplicationDate,
				Notes:           application.Notes,
			})
		}

		result = append(result, HealthRecordReport{
			ID:                record.ID,
			Category:          record.Category,
			Name:              record.Name,
			ApplicationDate:   record.ApplicationDate,
			LastDoseDate:      record.LastDoseDate,
			NextDoseDate:      record.NextDoseDate,
			Notes:             record.Notes,
			TotalDoses:        record.TotalDoses,
			AppliedDosesCount: record.AppliedDosesCount,
			Applications:      applications,
		})
	}
	return result
}

func examReportsFromModels(exams []models.Exam, resultsByExam map[string][]models.ExamResult) []ExamReport {
	result := make([]ExamReport, 0, len(exams))
	for _, exam := range exams {
		examResults := resultsByExam[exam.ID]
		results := make([]ExamResultReport, 0, len(examResults))
		for _, examResult := range examResults {
			results = append(results, ExamResultReport{
				ID:            examResult.ID,
				ParameterName: examResult.ParameterName,
				Value:         examResult.Value,
				Unit:          examResult.Unit,
			})
		}

		result = append(result, ExamReport{
			ID:            exam.ID,
			Name:          exam.Name,
			Reason:        exam.Reason,
			Status:        exam.Status,
			ScheduledDate: exam.ScheduledDate,
			CompletedDate: exam.CompletedDate,
			Notes:         exam.Notes,
			Results:       results,
		})
	}
	return result
}
