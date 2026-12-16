package expense

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/my-pets/api/internal/models"
)

type gormRepo struct {
	db *gorm.DB
}

// NewGormRepo crea el repositorio GORM de gastos.
func NewGormRepo(db *gorm.DB) Repository {
	return &gormRepo{db: db}
}

func parseDate(value string) (time.Time, error) {
	return time.Parse("2006-01-02", value)
}

func petBelongsToOwner(tx *gorm.DB, petID, ownerID string) error {
	if petID == "" {
		return nil
	}
	var count int64
	if err := tx.Model(&models.Pet{}).
		Where("id = ? AND user_id = ?", petID, ownerID).
		Count(&count).Error; err != nil {
		return fmt.Errorf("expense: verificar mascota: %w", err)
	}
	if count == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *gormRepo) List(ctx context.Context, ownerID string, filters ListFilters, page, perPage int) ([]models.Expense, int64, error) {
	var items []models.Expense
	var total int64
	base := r.db.WithContext(ctx).Model(&models.Expense{}).Where("user_id = ?", ownerID)
	if filters.PetID != "" {
		base = base.Where("pet_id = ?", filters.PetID)
	}
	if filters.Category != "" {
		base = base.Where("category = ?", filters.Category)
	}
	if filters.From != nil {
		base = base.Where("date >= ?", *filters.From)
	}
	if filters.To != nil {
		base = base.Where("date <= ?", *filters.To)
	}
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("expense.List count: %w", err)
	}
	offset := (page - 1) * perPage
	if err := base.Order("date DESC, created_at DESC").Limit(perPage).Offset(offset).Find(&items).Error; err != nil {
		return nil, 0, fmt.Errorf("expense.List: %w", err)
	}
	return items, total, nil
}

func (r *gormRepo) Create(ctx context.Context, ownerID string, payload CreatePayload) (models.Expense, error) {
	date, err := parseDate(payload.Date)
	if err != nil {
		return models.Expense{}, fmt.Errorf("expense.Create: fecha inválida: %w", err)
	}
	petID := ""
	if payload.PetID != nil {
		petID = *payload.PetID
	}
	if err := petBelongsToOwner(r.db.WithContext(ctx), petID, ownerID); err != nil {
		return models.Expense{}, err
	}
	item := models.Expense{
		UserID:      ownerID,
		PetID:       payload.PetID,
		Category:    payload.Category,
		AmountCents: payload.AmountCents,
		Currency:    NormalizeCurrency(payload.Currency),
		Date:        date,
		Description: payload.Description,
	}
	if err := r.db.WithContext(ctx).Create(&item).Error; err != nil {
		return models.Expense{}, fmt.Errorf("expense.Create: %w", err)
	}
	return item, nil
}

func (r *gormRepo) Update(ctx context.Context, id, ownerID string, payload UpdatePayload) (models.Expense, error) {
	date, err := parseDate(payload.Date)
	if err != nil {
		return models.Expense{}, fmt.Errorf("expense.Update: fecha inválida: %w", err)
	}
	var item models.Expense
	result := r.db.WithContext(ctx).Where("id = ? AND user_id = ?", id, ownerID).First(&item)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return models.Expense{}, ErrNotFound
	}
	if result.Error != nil {
		return models.Expense{}, fmt.Errorf("expense.Update: %w", result.Error)
	}
	petID := ""
	if payload.PetID != nil {
		petID = *payload.PetID
	}
	if err := petBelongsToOwner(r.db.WithContext(ctx), petID, ownerID); err != nil {
		return models.Expense{}, err
	}
	item.PetID = payload.PetID
	item.Category = payload.Category
	item.AmountCents = payload.AmountCents
	item.Currency = NormalizeCurrency(payload.Currency)
	item.Date = date
	item.Description = payload.Description
	if err := r.db.WithContext(ctx).Save(&item).Error; err != nil {
		return models.Expense{}, fmt.Errorf("expense.Update: %w", err)
	}
	return item, nil
}

func (r *gormRepo) Delete(ctx context.Context, id, ownerID string) error {
	result := r.db.WithContext(ctx).Where("id = ? AND user_id = ?", id, ownerID).Delete(&models.Expense{})
	if result.Error != nil {
		return fmt.Errorf("expense.Delete: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *gormRepo) Summary(ctx context.Context, ownerID string, filters SummaryFilters) (SummaryReport, error) {
	query := r.db.WithContext(ctx).Model(&models.Expense{}).Where("user_id = ?", ownerID)
	if filters.PetID != "" {
		query = query.Where("pet_id = ?", filters.PetID)
	}
	if filters.From != nil {
		query = query.Where("date >= ?", *filters.From)
	}
	if filters.To != nil {
		query = query.Where("date <= ?", *filters.To)
	}
	type row struct {
		Currency   string
		Category   string
		TotalCents int64
	}
	var rows []row
	if err := query.Select("currency, category, COALESCE(SUM(amount_cents), 0) AS total_cents").
		Group("currency, category").
		Order("currency ASC, total_cents DESC").
		Scan(&rows).Error; err != nil {
		return SummaryReport{}, fmt.Errorf("expense.Summary: %w", err)
	}
	byCurrency := make(map[string]*CurrencySummary)
	order := make([]string, 0)
	for _, row := range rows {
		summary, ok := byCurrency[row.Currency]
		if !ok {
			summary = &CurrencySummary{Currency: row.Currency, ByCategory: make([]CategoryTotal, 0)}
			byCurrency[row.Currency] = summary
			order = append(order, row.Currency)
		}
		summary.TotalCents += row.TotalCents
		summary.ByCategory = append(summary.ByCategory, CategoryTotal{
			Category: row.Category, TotalCents: row.TotalCents,
		})
	}
	currencies := make([]CurrencySummary, 0, len(order))
	for _, currency := range order {
		currencies = append(currencies, *byCurrency[currency])
	}
	report := SummaryReport{Currencies: currencies}
	if filters.From != nil {
		report.From = filters.From.Format("2006-01-02")
	}
	if filters.To != nil {
		report.To = filters.To.Format("2006-01-02")
	}
	return report, nil
}
