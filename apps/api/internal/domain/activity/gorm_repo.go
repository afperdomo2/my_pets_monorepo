package activity

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type gormRepo struct {
	db *gorm.DB
}

// NewGormRepo crea el repositorio GORM del feed de actividad.
func NewGormRepo(db *gorm.DB) Repository {
	return &gormRepo{db: db}
}

func formatWeight(grams int) string {
	if grams < 1000 {
		return fmt.Sprintf("%d g", grams)
	}
	kg := float64(grams) / 1000
	return fmt.Sprintf("%.2f kg", kg)
}

func categoryLabel(category string) string {
	switch category {
	case "vaccine":
		return "vacuna"
	case "deworming":
		return "desparasitación"
	default:
		return category
	}
}

func (r *gormRepo) List(ctx context.Context, ownerID, petID, activityType string, page, perPage int) (ActivityReport, error) {
	db := r.db.WithContext(ctx)
	items := make([]ActivityItem, 0)

	// Mascotas registradas
	if activityType == "" || activityType == "pet" {
		type petRow struct {
			ID        string
			Name      string
			Species   string
			CreatedAt time.Time
		}
		var rows []petRow
		if err := db.Table("pets").
			Select("id, name, species, created_at").
			Where("user_id = ?", ownerID).
			Scan(&rows).Error; err != nil {
			return ActivityReport{}, fmt.Errorf("activity pets: %w", err)
		}
		for _, row := range rows {
			pid, pname := row.ID, row.Name
			desc := fmt.Sprintf("Especie: %s", row.Species)
			items = append(items, ActivityItem{
				ID: "pet:" + row.ID, Type: "pet", Action: "created",
				Title: fmt.Sprintf("Registró a %s", row.Name), Description: &desc,
				PetID: &pid, PetName: &pname, OccurredAt: row.CreatedAt,
			})
		}
	}

	// Peso
	if activityType == "" || activityType == "weight" {
		type weightRow struct {
			ID          string
			PetID       string
			PetName     string
			WeightGrams int
			Notes       *string
			CreatedAt   time.Time
		}
		var rows []weightRow
		if err := db.Table("weight_entries AS w").
			Select("w.id, w.pet_id, p.name AS pet_name, w.weight_grams, w.notes, w.created_at").
			Joins("JOIN pets p ON p.id = w.pet_id").
			Where("w.user_id = ?", ownerID).
			Scan(&rows).Error; err != nil {
			return ActivityReport{}, fmt.Errorf("activity weights: %w", err)
		}
		for _, row := range rows {
			pid, pname := row.PetID, row.PetName
			items = append(items, ActivityItem{
				ID: "weight:" + row.ID, Type: "weight", Action: "created",
				Title:       fmt.Sprintf("Registró peso de %s: %s", row.PetName, formatWeight(row.WeightGrams)),
				Description: row.Notes, PetID: &pid, PetName: &pname, OccurredAt: row.CreatedAt,
			})
		}
	}

	// Registros de salud (vacunas / desparasitaciones)
	if activityType == "" || activityType == "health_record" {
		type recordRow struct {
			ID        string
			PetID     string
			PetName   string
			Name      string
			Category  string
			CreatedAt time.Time
		}
		var rows []recordRow
		if err := db.Table("health_records AS hr").
			Select("hr.id, hr.pet_id, p.name AS pet_name, hr.name, hr.category, hr.created_at").
			Joins("JOIN pets p ON p.id = hr.pet_id").
			Where("hr.user_id = ?", ownerID).
			Scan(&rows).Error; err != nil {
			return ActivityReport{}, fmt.Errorf("activity health_records: %w", err)
		}
		for _, row := range rows {
			pid, pname := row.PetID, row.PetName
			items = append(items, ActivityItem{
				ID: "health_record:" + row.ID, Type: "health_record", Action: "created",
				Title: fmt.Sprintf("Registró %s %s para %s", categoryLabel(row.Category), row.Name, row.PetName),
				PetID: &pid, PetName: &pname, OccurredAt: row.CreatedAt,
			})
		}
	}

	// Aplicaciones de dosis
	if activityType == "" || activityType == "vaccine_application" {
		type appRow struct {
			ID            string
			PetID         string
			PetName       string
			RecordName    string
			Category      string
			ApplicationAt time.Time
			CreatedAt     time.Time
		}
		var rows []appRow
		if err := db.Table("vaccine_applications AS va").
			Select("va.id, hr.pet_id, p.name AS pet_name, hr.name AS record_name, hr.category, va.application_date AS application_at, va.created_at").
			Joins("JOIN health_records hr ON hr.id = va.health_record_id").
			Joins("JOIN pets p ON p.id = hr.pet_id").
			Where("hr.user_id = ?", ownerID).
			Scan(&rows).Error; err != nil {
			return ActivityReport{}, fmt.Errorf("activity vaccine_applications: %w", err)
		}
		for _, row := range rows {
			pid, pname := row.PetID, row.PetName
			items = append(items, ActivityItem{
				ID: "vaccine_application:" + row.ID, Type: "vaccine_application", Action: "created",
				Title: fmt.Sprintf("Aplicó %s %s a %s", categoryLabel(row.Category), row.RecordName, row.PetName),
				PetID: &pid, PetName: &pname, OccurredAt: row.CreatedAt,
			})
		}
	}

	// Exámenes
	if activityType == "" || activityType == "exam" {
		type examRow struct {
			ID        string
			PetID     string
			PetName   string
			Name      string
			Status    string
			Reason    *string
			CreatedAt time.Time
			UpdatedAt time.Time
		}
		var rows []examRow
		if err := db.Table("exams AS e").
			Select("e.id, e.pet_id, p.name AS pet_name, e.name, e.status, e.reason, e.created_at, e.updated_at").
			Joins("JOIN pets p ON p.id = e.pet_id").
			Where("e.user_id = ?", ownerID).
			Scan(&rows).Error; err != nil {
			return ActivityReport{}, fmt.Errorf("activity exams: %w", err)
		}
		for _, row := range rows {
			pid, pname := row.PetID, row.PetName
			item := ActivityItem{
				ID: "exam:" + row.ID, Type: "exam", Title: fmt.Sprintf("Programó examen %s de %s", row.Name, row.PetName),
				Description: row.Reason, PetID: &pid, PetName: &pname, OccurredAt: row.CreatedAt,
			}
			item.Action = "scheduled"
			if row.Status == "completed" {
				item.Action = "completed"
				item.Title = fmt.Sprintf("Completó examen %s de %s", row.Name, row.PetName)
				item.OccurredAt = row.UpdatedAt
			}
			items = append(items, item)
		}
	}

	// Tomas de medicamentos
	if activityType == "" || activityType == "medication_log" {
		type medLogRow struct {
			ID             string
			PetID          string
			PetName        string
			MedName        string
			Dose           string
			Status         string
			AdministeredAt time.Time
			Notes          *string
		}
		var rows []medLogRow
		if err := db.Table("medication_logs AS ml").
			Select("ml.id, ml.pet_id, p.name AS pet_name, m.name AS med_name, m.dose, ml.status, ml.administered_at, ml.notes").
			Joins("JOIN medications m ON m.id = ml.medication_id").
			Joins("JOIN pets p ON p.id = ml.pet_id").
			Where("ml.user_id = ?", ownerID).
			Scan(&rows).Error; err != nil {
			return ActivityReport{}, fmt.Errorf("activity medication_logs: %w", err)
		}
		for _, row := range rows {
			pid, pname := row.PetID, row.PetName
			title := fmt.Sprintf("Administró %s (%s) a %s", row.MedName, row.Dose, row.PetName)
			action := "given"
			if row.Status == "skipped" {
				title = fmt.Sprintf("Omitió %s (%s) de %s", row.MedName, row.Dose, row.PetName)
				action = "skipped"
			}
			items = append(items, ActivityItem{
				ID: "medication_log:" + row.ID, Type: "medication_log", Action: action,
				Title: title, Description: row.Notes, PetID: &pid, PetName: &pname, OccurredAt: row.AdministeredAt,
			})
		}
	}

	// Registros de rutina diaria
	if activityType == "" || activityType == "care_log" {
		type careLogRow struct {
			ID          string
			PetID       string
			PetName     string
			TaskTitle   string
			Status      string
			CompletedAt time.Time
			Notes       *string
		}
		var rows []careLogRow
		if err := db.Table("care_logs AS cl").
			Select("cl.id, cl.pet_id, p.name AS pet_name, t.title AS task_title, cl.status, cl.completed_at, cl.notes").
			Joins("JOIN care_tasks t ON t.id = cl.task_id").
			Joins("JOIN pets p ON p.id = cl.pet_id").
			Where("cl.user_id = ?", ownerID).
			Scan(&rows).Error; err != nil {
			return ActivityReport{}, fmt.Errorf("activity care_logs: %w", err)
		}
		for _, row := range rows {
			pid, pname := row.PetID, row.PetName
			title := fmt.Sprintf("Completó %s de %s", row.TaskTitle, row.PetName)
			action := "done"
			if row.Status == "skipped" {
				title = fmt.Sprintf("Omitió %s de %s", row.TaskTitle, row.PetName)
				action = "skipped"
			}
			items = append(items, ActivityItem{
				ID: "care_log:" + row.ID, Type: "care_log", Action: action,
				Title: title, Description: row.Notes, PetID: &pid, PetName: &pname, OccurredAt: row.CompletedAt,
			})
		}
	}

	// Gastos
	if activityType == "" || activityType == "expense" {
		type expenseRow struct {
			ID          string
			PetID       *string
			PetName     *string
			Category    string
			AmountCents int64
			Currency    string
			Description string
			CreatedAt   time.Time
		}
		var rows []expenseRow
		if err := db.Table("expenses AS e").
			Select("e.id, e.pet_id, p.name AS pet_name, e.category, e.amount_cents, e.currency, e.description, e.created_at").
			Joins("LEFT JOIN pets p ON p.id = e.pet_id").
			Where("e.user_id = ?", ownerID).
			Scan(&rows).Error; err != nil {
			return ActivityReport{}, fmt.Errorf("activity expenses: %w", err)
		}
		for _, row := range rows {
			amount := float64(row.AmountCents) / 100
			title := fmt.Sprintf("Registró gasto en %s: %.2f %s", row.Category, amount, row.Currency)
			if row.Description != "" {
				title = fmt.Sprintf("Registró gasto: %s (%.2f %s)", row.Description, amount, row.Currency)
			}
			var desc *string
			if row.PetName != nil {
				d := "Mascota: " + *row.PetName
				desc = &d
			}
			items = append(items, ActivityItem{
				ID: "expense:" + row.ID, Type: "expense", Action: "created",
				Title: title, Description: desc, PetID: row.PetID, PetName: row.PetName, OccurredAt: row.CreatedAt,
			})
		}
	}

	// Citas veterinarias
	if activityType == "" || activityType == "appointment" {
		type appointmentRow struct {
			ID        string
			PetID     string
			PetName   string
			Title     string
			Status    string
			StartsAt  time.Time
			CreatedAt time.Time
			UpdatedAt time.Time
		}
		var rows []appointmentRow
		if err := db.Table("appointments AS a").
			Select("a.id, a.pet_id, p.name AS pet_name, a.title, a.status, a.starts_at, a.created_at, a.updated_at").
			Joins("JOIN pets p ON p.id = a.pet_id").
			Where("a.user_id = ?", ownerID).
			Scan(&rows).Error; err != nil {
			return ActivityReport{}, fmt.Errorf("activity appointments: %w", err)
		}
		for _, row := range rows {
			pid, pname := row.PetID, row.PetName
			item := ActivityItem{
				ID: "appointment:" + row.ID, Type: "appointment", Action: "created",
				Title: fmt.Sprintf("Agendó cita %s para %s", row.Title, row.PetName),
				PetID: &pid, PetName: &pname, OccurredAt: row.CreatedAt,
			}
			if row.Status == "completed" {
				item.Action = "completed"
				item.Title = fmt.Sprintf("Completó cita %s de %s", row.Title, row.PetName)
				item.OccurredAt = row.UpdatedAt
			}
			items = append(items, item)
		}
	}

	return FilterAndPaginate(items, petID, activityType, page, perPage), nil
}
