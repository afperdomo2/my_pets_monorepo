// Comando seed: carga datos falsos en la base de datos configurada por DATABASE_URL.
// Está pensado para desarrollo local con el Postgres de Docker. Es idempotente:
// busca cada registro por una clave natural antes de crearlo.
package main

import (
	"errors"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/my-pets/api/internal/database"
	"github.com/my-pets/api/internal/models"
)

func strPtr(s string) *string { return &s }
func intPtr(v int) *int       { return &v }

func dateOnly(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func main() {
	_ = godotenv.Load()
	_ = godotenv.Load("apps/api/.env")
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL no está definida (revisá apps/api/.env o pasala por entorno)")
	}

	db, err := database.Connect(dsn, "release")
	if err != nil {
		log.Fatalf("conectar a la base: %v", err)
	}
	if err := database.Migrate(db); err != nil {
		log.Fatalf("migrar esquema: %v", err)
	}

	user, err := ensureUser(db)
	if err != nil {
		log.Fatalf("usuario demo: %v", err)
	}
	pets, err := ensurePets(db, user.ID)
	if err != nil {
		log.Fatalf("mascotas demo: %v", err)
	}

	now := time.Now()
	today := dateOnly(now)

	if err := seedPetProfiles(db, pets); err != nil {
		log.Fatalf("perfiles: %v", err)
	}
	if err := seedWeights(db, pets, today); err != nil {
		log.Fatalf("historial de peso: %v", err)
	}
	if err := seedMedications(db, user.ID, pets, today); err != nil {
		log.Fatalf("medicamentos: %v", err)
	}
	if err := seedCare(db, user.ID, pets, today, int(now.Weekday())); err != nil {
		log.Fatalf("rutina: %v", err)
	}
	if err := seedExpenses(db, user.ID, pets, today); err != nil {
		log.Fatalf("gastos: %v", err)
	}
	if err := seedAppointments(db, user.ID, pets, now); err != nil {
		log.Fatalf("citas: %v", err)
	}

	log.Printf("Seed completado para %s (%s) con %d mascotas. Contraseña: Password123!", user.Name, user.Email, len(pets))
}

func ensureUser(db *gorm.DB) (models.User, error) {
	email := os.Getenv("SEED_EMAIL")
	if email == "" {
		email = "demo@mypets.local"
	}
	var user models.User
	err := db.Where("email = ?", email).First(&user).Error
	if err == nil {
		return user, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return models.User{}, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte("Password123!"), bcrypt.DefaultCost)
	if err != nil {
		return models.User{}, err
	}
	password := string(hash)
	user = models.User{
		Name:         "Demo My Pets",
		Email:        email,
		Password:     &password,
		IsSystemUser: false,
		AuthProvider: models.AuthProviderLocal,
		PetLimit:     10,
	}
	if err := db.Create(&user).Error; err != nil {
		return models.User{}, err
	}
	return user, nil
}

func ensurePets(db *gorm.DB, userID string) ([]models.Pet, error) {
	var pets []models.Pet
	if err := db.Where("user_id = ?", userID).Order("created_at ASC").Limit(4).Find(&pets).Error; err != nil {
		return nil, err
	}
	if len(pets) > 0 {
		return pets, nil
	}
	birth := time.Date(2022, 5, 10, 0, 0, 0, 0, time.UTC)
	dogSize := "medium"
	seedPets := []models.Pet{
		{UserID: userID, Name: "Nala", Species: "dog", Breed: "Mestiza", BirthDate: birth, BirthDateExact: true, Size: &dogSize},
		{UserID: userID, Name: "Luna", Species: "cat", Breed: "Criolla", BirthDate: birth.AddDate(1, 0, 0)},
	}
	for i := range seedPets {
		if err := db.Create(&seedPets[i]).Error; err != nil {
			return nil, err
		}
	}
	return seedPets, nil
}

func seedPetProfiles(db *gorm.DB, pets []models.Pet) error {
	profiles := []map[string]interface{}{
		{
			"sex": "female", "color": "Negro y blanco", "sterilized": true,
			"microchip_number": "900123000000001", "microchip_date": time.Date(2023, 3, 15, 0, 0, 0, 0, time.UTC),
			"allergies": "Penicilina", "chronic_conditions": "Sensibilidad digestiva",
			"notes":    "Muy sociable. Le temen los ruidos fuertes.",
			"vet_name": "Dra. Sofía Pérez", "vet_clinic": "Clínica Veterinaria Patitas", "vet_phone": "3005550101",
			"emergency_contact_name": "Andrés Felipe", "emergency_contact_phone": "3005550199",
			"insurance_provider": "Seguros Peludos", "insurance_policy": "SP-2026-001",
		},
		{
			"sex": "female", "color": "Gris atigrado", "sterilized": true,
			"microchip_number": "900123000000002", "microchip_date": time.Date(2024, 1, 20, 0, 0, 0, 0, time.UTC),
			"allergies": "", "chronic_conditions": "Control de peso",
			"notes":    "Tímida con extraños.",
			"vet_name": "Dr. Martín Rojas", "vet_clinic": "Clínica Veterinaria Patitas", "vet_phone": "3005550102",
			"emergency_contact_name": "Andrés Felipe", "emergency_contact_phone": "3005550199",
			"insurance_provider": "", "insurance_policy": "",
		},
		{
			"sex": "male", "color": "Marrón", "sterilized": false,
			"microchip_number": "", "microchip_date": nil,
			"allergies": "Heno", "chronic_conditions": "Desgaste dental leve",
			"notes":    "Come heno y verduras frescas.",
			"vet_name": "Dra. Sofía Pérez", "vet_clinic": "Clínica Veterinaria Patitas", "vet_phone": "3005550101",
			"emergency_contact_name": "Andrés Felipe", "emergency_contact_phone": "3005550199",
			"insurance_provider": "", "insurance_policy": "",
		},
		{
			"sex": "male", "color": "Verde", "sterilized": false,
			"microchip_number": "", "microchip_date": nil,
			"allergies": "", "chronic_conditions": "",
			"notes":    "Le encanta bañarse en la mañana.",
			"vet_name": "Dr. Martín Rojas", "vet_clinic": "Clínica Veterinaria Patitas", "vet_phone": "3005550102",
			"emergency_contact_name": "Andrés Felipe", "emergency_contact_phone": "3005550199",
			"insurance_provider": "", "insurance_policy": "",
		},
	}
	for i := range pets {
		if err := db.Model(&models.Pet{}).Where("id = ?", pets[i].ID).Updates(profiles[i%len(profiles)]).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedWeights(db *gorm.DB, pets []models.Pet, today time.Time) error {
	baseBySpecies := map[string]int{"dog": 12500, "cat": 4200, "rabbit": 1900, "bird": 85}
	offsets := []int{90, 60, 30, 0}
	for i := range pets {
		base, ok := baseBySpecies[pets[i].Species]
		if !ok {
			base = 5000
		}
		for j, delta := range offsets {
			measured := today.AddDate(0, 0, -delta)
			var count int64
			if err := db.Model(&models.WeightEntry{}).
				Where("pet_id = ? AND measured_at = ?", pets[i].ID, measured).
				Count(&count).Error; err != nil {
				return err
			}
			if count > 0 {
				continue
			}
			weight := base - (len(offsets)-1-j)*150
			if pets[i].Species == "bird" {
				weight = base - (len(offsets)-1-j)*2
			}
			entry := models.WeightEntry{
				PetID:       pets[i].ID,
				UserID:      pets[i].UserID,
				WeightGrams: weight,
				MeasuredAt:  measured,
				Notes:       strPtr("Control de rutina"),
			}
			if err := db.Create(&entry).Error; err != nil {
				return err
			}
		}
		var latest models.WeightEntry
		if err := db.Where("pet_id = ?", pets[i].ID).
			Order("measured_at DESC, created_at DESC").First(&latest).Error; err != nil {
			return err
		}
		if err := db.Model(&models.Pet{}).Where("id = ?", pets[i].ID).
			Update("weight_grams", latest.WeightGrams).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedMedications(db *gorm.DB, userID string, pets []models.Pet, today time.Time) error {
	pet := func(i int) models.Pet { return pets[i%len(pets)] }
	start := today.AddDate(0, 0, -5)
	end := today.AddDate(0, 0, 5)
	interval := 2
	defs := []models.Medication{
		{
			PetID: pet(0).ID, UserID: userID,
			Name: "Amoxicilina 500 mg", Dose: "1 tableta", Route: "oral",
			FrequencyType: "daily", Times: []string{"08:00", "20:00"},
			StartDate: start, EndDate: &end, Status: "active",
			Reason: strPtr("Infección respiratoria"), Prescriber: strPtr("Dra. Sofía Pérez"),
			Instructions: strPtr("Administrar con alimento durante 10 días"),
		},
		{
			PetID: pet(1).ID, UserID: userID,
			Name: "Meloxicam gotas", Dose: "2 gotas", Route: "oral",
			FrequencyType: "daily", Times: []string{"09:00", "21:00"},
			StartDate: today.AddDate(0, 0, -10), Status: "active",
			Reason: strPtr("Control de peso"), Prescriber: strPtr("Dr. Martín Rojas"),
			Instructions: strPtr("Administrar con el alimento"),
		},
		{
			PetID: pet(2).ID, UserID: userID,
			Name: "Simeticona", Dose: "0.5 ml", Route: "oral",
			FrequencyType: "as_needed", Status: "active",
			StartDate: today.AddDate(0, 0, -2),
			Reason:    strPtr("Gases ocasionales"), Instructions: strPtr("Solo si presenta molestias"),
		},
		{
			PetID: pet(3).ID, UserID: userID,
			Name: "Complejo vitamínico", Dose: "1 gota", Route: "oral",
			FrequencyType: "every_days", IntervalValue: &interval, Times: []string{"10:00"},
			StartDate: today, Status: "active",
			Reason: strPtr("Suplemento"), Prescriber: strPtr("Dr. Martín Rojas"),
		},
	}
	medIDs := make([]string, len(defs))
	for i := range defs {
		var med models.Medication
		err := db.Where("pet_id = ? AND name = ?", defs[i].PetID, defs[i].Name).First(&med).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if err := db.Create(&defs[i]).Error; err != nil {
				return err
			}
			med = defs[i]
		} else if err != nil {
			return err
		}
		medIDs[i] = med.ID
	}

	now := time.Now()
	logs := []models.MedicationLog{
		{MedicationID: medIDs[0], PetID: pet(0).ID, UserID: userID,
			ScheduledDate: today, ScheduledTime: "08:00", Status: "given", AdministeredAt: now},
		{MedicationID: medIDs[0], PetID: pet(0).ID, UserID: userID,
			ScheduledDate: today.AddDate(0, 0, -1), ScheduledTime: "08:00", Status: "given", AdministeredAt: now.Add(-24 * time.Hour)},
		{MedicationID: medIDs[0], PetID: pet(0).ID, UserID: userID,
			ScheduledDate: today.AddDate(0, 0, -1), ScheduledTime: "20:00", Status: "given", AdministeredAt: now.Add(-20 * time.Hour)},
		{MedicationID: medIDs[1], PetID: pet(1).ID, UserID: userID,
			ScheduledDate: today, ScheduledTime: "09:00", Status: "given", AdministeredAt: now},
	}
	for i := range logs {
		var count int64
		if err := db.Model(&models.MedicationLog{}).
			Where("medication_id = ? AND scheduled_date = ? AND scheduled_time = ?",
				logs[i].MedicationID, logs[i].ScheduledDate, logs[i].ScheduledTime).
			Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			continue
		}
		if err := db.Create(&logs[i]).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedCare(db *gorm.DB, userID string, pets []models.Pet, today time.Time, weekday int) error {
	pet := func(i int) models.Pet { return pets[i%len(pets)] }
	interval := 2
	taskDefs := []models.CareTask{
		{PetID: pet(0).ID, UserID: userID, Title: "Comida de Nala", Category: "feeding",
			FrequencyType: "daily", Times: []string{"08:00", "20:00"}, Notes: strPtr("200 g de alimento balanceado"), Active: true},
		{PetID: pet(0).ID, UserID: userID, Title: "Paseo", Category: "walk",
			FrequencyType: "daily", Times: []string{"07:00", "18:30"}, Notes: strPtr("30 minutos"), Active: true},
		{PetID: pet(1).ID, UserID: userID, Title: "Limpiar arenero", Category: "hygiene",
			FrequencyType: "daily", Times: []string{"09:00"}, Active: true},
		{PetID: pet(2).ID, UserID: userID, Title: "Cepillado", Category: "grooming",
			FrequencyType: "weekly", Weekdays: pq.Int64Array{int64(weekday), int64((weekday + 3) % 7)}, Times: []string{"18:00"}, Active: true},
		{PetID: pet(3).ID, UserID: userID, Title: "Limpiar jaula", Category: "hygiene",
			FrequencyType: "every_days", IntervalValue: &interval, Times: []string{"10:00"}, Active: true},
	}
	taskIDs := make([]string, len(taskDefs))
	for i := range taskDefs {
		var task models.CareTask
		err := db.Where("pet_id = ? AND title = ?", taskDefs[i].PetID, taskDefs[i].Title).First(&task).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if err := db.Create(&taskDefs[i]).Error; err != nil {
				return err
			}
			task = taskDefs[i]
		} else if err != nil {
			return err
		}
		taskIDs[i] = task.ID
	}
	now := time.Now()
	logs := []models.CareLog{
		{TaskID: taskIDs[0], PetID: pet(0).ID, UserID: userID,
			ScheduledDate: today, ScheduledTime: "08:00", Status: "done", CompletedAt: now},
		{TaskID: taskIDs[2], PetID: pet(1).ID, UserID: userID,
			ScheduledDate: today, ScheduledTime: "09:00", Status: "done", CompletedAt: now},
		{TaskID: taskIDs[0], PetID: pet(0).ID, UserID: userID,
			ScheduledDate: today.AddDate(0, 0, -1), ScheduledTime: "08:00", Status: "done", CompletedAt: now.Add(-24 * time.Hour)},
	}
	for i := range logs {
		var count int64
		if err := db.Model(&models.CareLog{}).
			Where("task_id = ? AND scheduled_date = ? AND scheduled_time = ?",
				logs[i].TaskID, logs[i].ScheduledDate, logs[i].ScheduledTime).
			Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			continue
		}
		if err := db.Create(&logs[i]).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedExpenses(db *gorm.DB, userID string, pets []models.Pet, today time.Time) error {
	pet := func(i int) models.Pet { return pets[i%len(pets)] }
	midMonth := time.Date(today.Year(), today.Month(), 10, 0, 0, 0, 0, time.UTC)
	prevMonth := midMonth.AddDate(0, -1, 0)
	expenses := []models.Expense{
		{UserID: userID, PetID: strPtr(pet(0).ID), Category: "vet", AmountCents: 12000000,
			Currency: "COP", Date: midMonth, Description: "Consulta veterinaria y control"},
		{UserID: userID, PetID: strPtr(pet(0).ID), Category: "food", AmountCents: 18500000,
			Currency: "COP", Date: midMonth, Description: "Alimento balanceado 10 kg"},
		{UserID: userID, PetID: strPtr(pet(1).ID), Category: "food", AmountCents: 9600000,
			Currency: "COP", Date: midMonth, Description: "Alimento para gato"},
		{UserID: userID, PetID: strPtr(pet(1).ID), Category: "medicine", AmountCents: 4200000,
			Currency: "COP", Date: midMonth, Description: "Meloxicam gotas"},
		{UserID: userID, PetID: strPtr(pet(2).ID), Category: "accessories", AmountCents: 6500000,
			Currency: "COP", Date: midMonth, Description: "Jaula nueva y bebederos"},
		{UserID: userID, PetID: nil, Category: "insurance", AmountCents: 35000000,
			Currency: "COP", Date: midMonth, Description: "Seguro anual mascotas"},
		{UserID: userID, PetID: strPtr(pet(0).ID), Category: "grooming", AmountCents: 4500000,
			Currency: "COP", Date: prevMonth, Description: "Baño y corte de uñas"},
		{UserID: userID, PetID: strPtr(pet(3).ID), Category: "food", AmountCents: 2800000,
			Currency: "COP", Date: prevMonth, Description: "Mezcla de semillas"},
	}
	for i := range expenses {
		var count int64
		if err := db.Model(&models.Expense{}).
			Where("user_id = ? AND description = ? AND date = ?", userID, expenses[i].Description, expenses[i].Date).
			Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			continue
		}
		if err := db.Create(&expenses[i]).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedAppointments(db *gorm.DB, userID string, pets []models.Pet, now time.Time) error {
	pet := func(i int) models.Pet { return pets[i%len(pets)] }
	at := func(days int, hour int) time.Time {
		d := now.AddDate(0, 0, days)
		return time.Date(d.Year(), d.Month(), d.Day(), hour, 0, 0, 0, now.Location())
	}
	appointments := []models.Appointment{
		{UserID: userID, PetID: pet(0).ID, Title: "Control anual",
			VetName: strPtr("Dra. Sofía Pérez"), Clinic: strPtr("Clínica Veterinaria Patitas"),
			Address: strPtr("Calle 45 # 12-30"), Phone: strPtr("3005550101"),
			StartsAt: at(7, 15), DurationMinutes: intPtr(30), Reason: strPtr("Chequeo general y revisión de vacunas"),
			Status: "scheduled"},
		{UserID: userID, PetID: pet(1).ID, Title: "Vacuna refuerzo",
			VetName: strPtr("Dr. Martín Rojas"), Clinic: strPtr("Clínica Veterinaria Patitas"),
			Phone: strPtr("3005550102"), StartsAt: at(20, 10), DurationMinutes: intPtr(20),
			Reason: strPtr("Refuerzo anual"), Status: "scheduled"},
		{UserID: userID, PetID: pet(0).ID, Title: "Revisión digestiva",
			VetName: strPtr("Dra. Sofía Pérez"), Clinic: strPtr("Clínica Veterinaria Patitas"),
			StartsAt: at(-10, 11), Status: "completed", Notes: strPtr("Evolución favorable, continuar dieta blanda")},
		{UserID: userID, PetID: pet(2).ID, Title: "Corte de dientes",
			Clinic: strPtr("Clínica Veterinaria Patitas"), StartsAt: at(-5, 16),
			Status: "cancelled", Reason: strPtr("Reprogramar por viaje")},
	}
	for i := range appointments {
		var count int64
		if err := db.Model(&models.Appointment{}).
			Where("user_id = ? AND pet_id = ? AND title = ? AND starts_at = ?",
				userID, appointments[i].PetID, appointments[i].Title, appointments[i].StartsAt).
			Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			continue
		}
		if err := db.Create(&appointments[i]).Error; err != nil {
			return err
		}
	}
	return nil
}
