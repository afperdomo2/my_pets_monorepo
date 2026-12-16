package weight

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

func (m *mockRepo) ListByPet(ctx context.Context, petID, ownerID string) ([]models.WeightEntry, error) {
	args := m.Called(ctx, petID, ownerID)
	return args.Get(0).([]models.WeightEntry), args.Error(1)
}

func (m *mockRepo) Create(ctx context.Context, petID, ownerID string, payload CreatePayload) (models.WeightEntry, error) {
	args := m.Called(ctx, petID, ownerID, payload)
	return args.Get(0).(models.WeightEntry), args.Error(1)
}

func (m *mockRepo) Update(ctx context.Context, id, ownerID string, payload UpdatePayload) (models.WeightEntry, error) {
	args := m.Called(ctx, id, ownerID, payload)
	return args.Get(0).(models.WeightEntry), args.Error(1)
}

func (m *mockRepo) Delete(ctx context.Context, id, ownerID string) error {
	args := m.Called(ctx, id, ownerID)
	return args.Error(0)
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

func TestListByPet(t *testing.T) {
	entry := models.WeightEntry{
		ID: "w-1", PetID: "pet-1", UserID: "user-1", WeightGrams: 4500,
		MeasuredAt: time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC),
	}

	t.Run("success", func(t *testing.T) {
		m := new(mockRepo)
		m.On("ListByPet", mock.Anything, "pet-1", "user-1").Return([]models.WeightEntry{entry}, nil)
		h := NewHandler(m)
		c, w := setupContext(http.MethodGet, "/pets/pet-1/weights", "", gin.Params{{Key: "id", Value: "pet-1"}})

		h.ListByPet(c)

		require.Equal(t, http.StatusOK, w.Code)
		var resp map[string][]models.WeightEntry
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		require.Len(t, resp["data"], 1)
		m.AssertExpectations(t)
	})

	t.Run("not found", func(t *testing.T) {
		m := new(mockRepo)
		m.On("ListByPet", mock.Anything, "pet-1", "user-1").Return([]models.WeightEntry{}, ErrNotFound)
		h := NewHandler(m)
		c, w := setupContext(http.MethodGet, "/pets/pet-1/weights", "", gin.Params{{Key: "id", Value: "pet-1"}})

		h.ListByPet(c)

		require.Equal(t, http.StatusNotFound, w.Code)
		m.AssertExpectations(t)
	})
}

func TestCreate(t *testing.T) {
	payload := CreatePayload{WeightGrams: 5000, MeasuredAt: "2026-02-01"}
	entry := models.WeightEntry{ID: "w-2", PetID: "pet-1", WeightGrams: 5000}

	t.Run("success", func(t *testing.T) {
		m := new(mockRepo)
		m.On("Create", mock.Anything, "pet-1", "user-1", payload).Return(entry, nil)
		h := NewHandler(m)
		c, w := setupContext(http.MethodPost, "/pets/pet-1/weights", `{"weight_grams":5000,"measured_at":"2026-02-01"}`, gin.Params{{Key: "id", Value: "pet-1"}})

		h.Create(c)

		require.Equal(t, http.StatusCreated, w.Code)
		m.AssertExpectations(t)
	})

	t.Run("validation error", func(t *testing.T) {
		m := new(mockRepo)
		h := NewHandler(m)
		c, w := setupContext(http.MethodPost, "/pets/pet-1/weights", `{"weight_grams":0,"measured_at":"mal"}`, gin.Params{{Key: "id", Value: "pet-1"}})

		h.Create(c)

		require.Equal(t, http.StatusBadRequest, w.Code)
		m.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("pet not found", func(t *testing.T) {
		m := new(mockRepo)
		m.On("Create", mock.Anything, "pet-1", "user-1", payload).Return(models.WeightEntry{}, ErrNotFound)
		h := NewHandler(m)
		c, w := setupContext(http.MethodPost, "/pets/pet-1/weights", `{"weight_grams":5000,"measured_at":"2026-02-01"}`, gin.Params{{Key: "id", Value: "pet-1"}})

		h.Create(c)

		require.Equal(t, http.StatusNotFound, w.Code)
		m.AssertExpectations(t)
	})
}

func TestUpdate(t *testing.T) {
	payload := UpdatePayload{WeightGrams: 5200, MeasuredAt: "2026-02-02"}
	entry := models.WeightEntry{ID: "w-2", WeightGrams: 5200}

	t.Run("success", func(t *testing.T) {
		m := new(mockRepo)
		m.On("Update", mock.Anything, "w-2", "user-1", payload).Return(entry, nil)
		h := NewHandler(m)
		c, w := setupContext(http.MethodPut, "/weights/w-2", `{"weight_grams":5200,"measured_at":"2026-02-02"}`, gin.Params{{Key: "id", Value: "w-2"}})

		h.Update(c)

		require.Equal(t, http.StatusOK, w.Code)
		m.AssertExpectations(t)
	})

	t.Run("not found", func(t *testing.T) {
		m := new(mockRepo)
		m.On("Update", mock.Anything, "w-2", "user-1", payload).Return(models.WeightEntry{}, ErrNotFound)
		h := NewHandler(m)
		c, w := setupContext(http.MethodPut, "/weights/w-2", `{"weight_grams":5200,"measured_at":"2026-02-02"}`, gin.Params{{Key: "id", Value: "w-2"}})

		h.Update(c)

		require.Equal(t, http.StatusNotFound, w.Code)
		m.AssertExpectations(t)
	})
}

func TestDelete(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		m := new(mockRepo)
		m.On("Delete", mock.Anything, "w-2", "user-1").Return(nil)
		h := NewHandler(m)
		c, w := setupContext(http.MethodDelete, "/weights/w-2", "", gin.Params{{Key: "id", Value: "w-2"}})

		h.Delete(c)

		require.Equal(t, http.StatusOK, w.Code)
		m.AssertExpectations(t)
	})

	t.Run("repo error", func(t *testing.T) {
		m := new(mockRepo)
		m.On("Delete", mock.Anything, "w-2", "user-1").Return(errTest)
		h := NewHandler(m)
		c, w := setupContext(http.MethodDelete, "/weights/w-2", "", gin.Params{{Key: "id", Value: "w-2"}})

		h.Delete(c)

		require.Equal(t, http.StatusInternalServerError, w.Code)
		m.AssertExpectations(t)
	})
}
