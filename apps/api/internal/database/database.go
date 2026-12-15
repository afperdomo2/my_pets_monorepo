package database

import (
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/my-pets/api/internal/models"
)

// Connect opens a GORM connection to PostgreSQL using the given DSN.
func Connect(dsn string, ginMode string) (*gorm.DB, error) {
	logLevel := logger.Silent
	if ginMode != "release" {
		logLevel = logger.Info
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})
	if err != nil {
		return nil, fmt.Errorf("database.Connect: %w", err)
	}

	return db, nil
}

// Migrate runs AutoMigrate for all registered models.
// It is idempotent: safe to call on every application start.
func Migrate(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&models.User{},
		&models.Pet{},
		&models.HealthCatalog{},
		&models.HealthRecord{},
		&models.VaccineApplication{},
		&models.Exam{},
		&models.ExamResult{},
		&models.WeightEntry{},
		&models.Medication{},
		&models.MedicationLog{},
		&models.CareTask{},
		&models.CareLog{},
		&models.Expense{},
		&models.Appointment{},
		&models.RefreshToken{},
	); err != nil {
		return fmt.Errorf("database.Migrate: %w", err)
	}

	// Backfill idempotente: quienes ya tenían peso registrado en pets sin historial
	// reciben una primera medición con la fecha de creación de la mascota.
	if err := db.Exec(`
		INSERT INTO weight_entries (id, pet_id, user_id, weight_grams, measured_at, created_at, updated_at)
		SELECT gen_random_uuid(), p.id, p.user_id, p.weight_grams,
		       (p.created_at AT TIME ZONE 'UTC')::date, NOW(), NOW()
		FROM pets p
		WHERE p.weight_grams IS NOT NULL
		  AND NOT EXISTS (SELECT 1 FROM weight_entries w WHERE w.pet_id = p.id)
	`).Error; err != nil {
		return fmt.Errorf("database.Migrate backfill weight_entries: %w", err)
	}
	return nil
}
