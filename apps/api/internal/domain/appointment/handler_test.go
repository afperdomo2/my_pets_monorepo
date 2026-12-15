package appointment

import (
	"bytes"
	"context"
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

func (m *mockRepo) List(ctx context.Context, ownerID, petID, scope string, page, perPage int) ([]models.Appointment, int64, error) {
	args := m.Called(ctx, ownerID, petID, scope, page, perPage)
	return args.Get(0).([]models.Appointment), args.Get(1).(int64), args.Error(2)
}
func (m *mockRepo) Upcoming(ctx context.Context, ownerID string, now time.Time, limit int) ([]models.Appointment, error) {
	args := m.Called(ctx, ownerID, now, limit)
	return args.Get(0).([]models.Appointment), args.Error(1)
}
func (m *mockRepo) Create(ctx context.Context, ownerID string, payload CreatePayload) (models.Appointment, error) {
	args := m.Called(ctx, ownerID, payload)
	return args.Get(0).(models.Appointment), args.Error(1)
}
func (m *mockRepo) Update(ctx context.Context, id, ownerID string, payload UpdatePayload) (models.Appointment, error) {
	args := m.Called(ctx, id, ownerID, payload)
	return args.Get(0).(models.Appointment), args.Error(1)
}
func (m *mockRepo) UpdateStatus(ctx context.Context, id, ownerID, status string) (models.Appointment, error) {
	args := m.Called(ctx, id, ownerID, status)
	return args.Get(0).(models.Appointment), args.Error(1)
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

func TestAppointmentListUpcoming(t *testing.T) {
	t.Run("list success", func(t *testing.T) {
		m := new(mockRepo)
		m.On("List", mock.Anything, "user-1", "pet-1", "upcoming", 1, 10).Return([]models.Appointment{{ID: "a-1"}}, int64(1), nil)
		h := NewHandler(m)
		c, w := setupContext(http.MethodGet, "/appointments?pet_id=pet-1&scope=upcoming", "", nil)
		h.List(c)
		require.Equal(t, http.StatusOK, w.Code)
		m.AssertExpectations(t)
	})

	t.Run("list invalid scope", func(t *testing.T) {
		m := new(mockRepo)
		h := NewHandler(m)
		c, w := setupContext(http.MethodGet, "/appointments?scope=future", "", nil)
		h.List(c)
		require.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("upcoming success", func(t *testing.T) {
		m := new(mockRepo)
		m.On("Upcoming", mock.Anything, "user-1", mock.AnythingOfType("time.Time"), 5).
			Return([]models.Appointment{{ID: "a-1"}}, nil)
		h := NewHandler(m)
		c, w := setupContext(http.MethodGet, "/appointments/upcoming?limit=5", "", nil)
		h.Upcoming(c)
		require.Equal(t, http.StatusOK, w.Code)
		m.AssertExpectations(t)
	})
}

func TestAppointmentCreateUpdateStatusDelete(t *testing.T) {
	body := `{"pet_id":"11111111-1111-1111-1111-111111111111","title":"Control","starts_at":"2026-03-01T15:00:00Z"}`
	t.Run("create success", func(t *testing.T) {
		m := new(mockRepo)
		m.On("Create", mock.Anything, "user-1", mock.MatchedBy(func(p CreatePayload) bool {
			return p.Title == "Control" && p.StartsAt.Equal(time.Date(2026, 3, 1, 15, 0, 0, 0, time.UTC))
		})).Return(models.Appointment{ID: "a-1"}, nil)
		h := NewHandler(m)
		c, w := setupContext(http.MethodPost, "/appointments", body, nil)
		h.Create(c)
		require.Equal(t, http.StatusCreated, w.Code)
		m.AssertExpectations(t)
	})

	t.Run("create validation", func(t *testing.T) {
		m := new(mockRepo)
		h := NewHandler(m)
		c, w := setupContext(http.MethodPost, "/appointments", `{"pet_id":"mal","title":"X"}`, nil)
		h.Create(c)
		require.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("create pet not found", func(t *testing.T) {
		m := new(mockRepo)
		m.On("Create", mock.Anything, "user-1", mock.Anything).Return(models.Appointment{}, ErrNotFound)
		h := NewHandler(m)
		c, w := setupContext(http.MethodPost, "/appointments", body, nil)
		h.Create(c)
		require.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("update success", func(t *testing.T) {
		m := new(mockRepo)
		m.On("Update", mock.Anything, "a-1", "user-1", mock.Anything).Return(models.Appointment{ID: "a-1"}, nil)
		h := NewHandler(m)
		c, w := setupContext(http.MethodPut, "/appointments/a-1",
			`{"pet_id":"11111111-1111-1111-1111-111111111111","title":"Control","starts_at":"2026-03-01T15:00:00Z","status":"scheduled"}`,
			gin.Params{{Key: "id", Value: "a-1"}})
		h.Update(c)
		require.Equal(t, http.StatusOK, w.Code)
		m.AssertExpectations(t)
	})

	t.Run("status success", func(t *testing.T) {
		m := new(mockRepo)
		m.On("UpdateStatus", mock.Anything, "a-1", "user-1", "completed").Return(models.Appointment{ID: "a-1", Status: "completed"}, nil)
		h := NewHandler(m)
		c, w := setupContext(http.MethodPatch, "/appointments/a-1/status", `{"status":"completed"}`, gin.Params{{Key: "id", Value: "a-1"}})
		h.UpdateStatus(c)
		require.Equal(t, http.StatusOK, w.Code)
		m.AssertExpectations(t)
	})

	t.Run("delete not found", func(t *testing.T) {
		m := new(mockRepo)
		m.On("Delete", mock.Anything, "a-1", "user-1").Return(ErrNotFound)
		h := NewHandler(m)
		c, w := setupContext(http.MethodDelete, "/appointments/a-1", "", gin.Params{{Key: "id", Value: "a-1"}})
		h.Delete(c)
		require.Equal(t, http.StatusNotFound, w.Code)
	})
}

var _ = errTest
