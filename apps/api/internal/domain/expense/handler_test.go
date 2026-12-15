package expense

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/my-pets/api/internal/models"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

var errTest = errors.New("test error")

type mockRepo struct {
	mock.Mock
}

func (m *mockRepo) List(ctx context.Context, ownerID string, filters ListFilters, page, perPage int) ([]models.Expense, int64, error) {
	args := m.Called(ctx, ownerID, filters, page, perPage)
	return args.Get(0).([]models.Expense), args.Get(1).(int64), args.Error(2)
}
func (m *mockRepo) Create(ctx context.Context, ownerID string, payload CreatePayload) (models.Expense, error) {
	args := m.Called(ctx, ownerID, payload)
	return args.Get(0).(models.Expense), args.Error(1)
}
func (m *mockRepo) Update(ctx context.Context, id, ownerID string, payload UpdatePayload) (models.Expense, error) {
	args := m.Called(ctx, id, ownerID, payload)
	return args.Get(0).(models.Expense), args.Error(1)
}
func (m *mockRepo) Delete(ctx context.Context, id, ownerID string) error {
	args := m.Called(ctx, id, ownerID)
	return args.Error(0)
}
func (m *mockRepo) Summary(ctx context.Context, ownerID string, filters SummaryFilters) (SummaryReport, error) {
	args := m.Called(ctx, ownerID, filters)
	return args.Get(0).(SummaryReport), args.Error(1)
}

func setupContext(method, path, body string, params gin.Params) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(method, path, bytes.NewBufferString(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = params
	c.Set("userID", "user-1")
	return c, w
}

func TestExpenseListAndCreate(t *testing.T) {
	t.Run("list success", func(t *testing.T) {
		m := new(mockRepo)
		m.On("List", mock.Anything, "user-1", mock.MatchedBy(func(f ListFilters) bool {
			return f.PetID == "pet-1" && f.Category == "vet" && f.From != nil && f.To != nil
		}), 1, 10).Return([]models.Expense{{ID: "e-1"}}, int64(1), nil)
		h := NewHandler(m)
		c, w := setupContext(http.MethodGet, "/expenses?pet_id=pet-1&category=vet&from=2026-02-01&to=2026-02-28", "", nil)
		h.List(c)
		require.Equal(t, http.StatusOK, w.Code)
		m.AssertExpectations(t)
	})

	t.Run("list invalid date", func(t *testing.T) {
		m := new(mockRepo)
		h := NewHandler(m)
		c, w := setupContext(http.MethodGet, "/expenses?from=mal", "", nil)
		h.List(c)
		require.Equal(t, http.StatusBadRequest, w.Code)
	})

	body := `{"pet_id":"11111111-1111-1111-1111-111111111111","category":"vet","amount_cents":50000,"currency":"cop","date":"2026-02-10","description":"Consulta"}`
	t.Run("create success", func(t *testing.T) {
		m := new(mockRepo)
		m.On("Create", mock.Anything, "user-1", mock.MatchedBy(func(p CreatePayload) bool {
			return p.AmountCents == 50000 && p.Category == "vet" && p.Currency == "cop"
		})).Return(models.Expense{ID: "e-1"}, nil)
		h := NewHandler(m)
		c, w := setupContext(http.MethodPost, "/expenses", body, nil)
		h.Create(c)
		require.Equal(t, http.StatusCreated, w.Code)
		m.AssertExpectations(t)
	})

	t.Run("create invalid", func(t *testing.T) {
		m := new(mockRepo)
		h := NewHandler(m)
		c, w := setupContext(http.MethodPost, "/expenses", `{"category":"otra","amount_cents":0}`, nil)
		h.Create(c)
		require.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("create pet not found", func(t *testing.T) {
		m := new(mockRepo)
		m.On("Create", mock.Anything, "user-1", mock.Anything).Return(models.Expense{}, ErrNotFound)
		h := NewHandler(m)
		c, w := setupContext(http.MethodPost, "/expenses", body, nil)
		h.Create(c)
		require.Equal(t, http.StatusNotFound, w.Code)
	})
}

func TestExpenseUpdateDeleteSummary(t *testing.T) {
	t.Run("update success", func(t *testing.T) {
		m := new(mockRepo)
		m.On("Update", mock.Anything, "e-1", "user-1", mock.Anything).Return(models.Expense{ID: "e-1"}, nil)
		h := NewHandler(m)
		c, w := setupContext(http.MethodPut, "/expenses/e-1",
			`{"category":"food","amount_cents":10000,"date":"2026-02-10","description":"Alimento"}`, gin.Params{{Key: "id", Value: "e-1"}})
		h.Update(c)
		require.Equal(t, http.StatusOK, w.Code)
		m.AssertExpectations(t)
	})

	t.Run("delete not found", func(t *testing.T) {
		m := new(mockRepo)
		m.On("Delete", mock.Anything, "e-1", "user-1").Return(ErrNotFound)
		h := NewHandler(m)
		c, w := setupContext(http.MethodDelete, "/expenses/e-1", "", gin.Params{{Key: "id", Value: "e-1"}})
		h.Delete(c)
		require.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("summary success", func(t *testing.T) {
		m := new(mockRepo)
		report := SummaryReport{Currencies: []CurrencySummary{{Currency: "COP", TotalCents: 50000}}}
		m.On("Summary", mock.Anything, "user-1", mock.MatchedBy(func(f SummaryFilters) bool {
			return f.PetID == "pet-1" && f.From != nil && f.To != nil
		})).Return(report, nil)
		h := NewHandler(m)
		c, w := setupContext(http.MethodGet, "/expenses/summary?pet_id=pet-1&from=2026-02-01&to=2026-02-28", "", nil)
		h.Summary(c)
		require.Equal(t, http.StatusOK, w.Code)
		var out map[string]SummaryReport
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &out))
		require.Equal(t, int64(50000), out["data"].Currencies[0].TotalCents)
		m.AssertExpectations(t)
	})

	t.Run("summary repo error", func(t *testing.T) {
		m := new(mockRepo)
		m.On("Summary", mock.Anything, "user-1", mock.Anything).Return(SummaryReport{}, errTest)
		h := NewHandler(m)
		c, w := setupContext(http.MethodGet, "/expenses/summary", "", nil)
		h.Summary(c)
		require.Equal(t, http.StatusInternalServerError, w.Code)
	})
}

var _ = time.Now
