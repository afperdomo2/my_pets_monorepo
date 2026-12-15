package medication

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

func (m *mockRepo) List(ctx context.Context, ownerID, petID, status string) ([]models.Medication, error) {
	args := m.Called(ctx, ownerID, petID, status)
	return args.Get(0).([]models.Medication), args.Error(1)
}
func (m *mockRepo) GetByID(ctx context.Context, id, ownerID string) (models.Medication, error) {
	args := m.Called(ctx, id, ownerID)
	return args.Get(0).(models.Medication), args.Error(1)
}
func (m *mockRepo) Create(ctx context.Context, ownerID string, payload CreatePayload, times []string) (models.Medication, error) {
	args := m.Called(ctx, ownerID, payload, times)
	return args.Get(0).(models.Medication), args.Error(1)
}
func (m *mockRepo) Update(ctx context.Context, id, ownerID string, payload UpdatePayload, times []string) (models.Medication, error) {
	args := m.Called(ctx, id, ownerID, payload, times)
	return args.Get(0).(models.Medication), args.Error(1)
}
func (m *mockRepo) UpdateStatus(ctx context.Context, id, ownerID, status string) (models.Medication, error) {
	args := m.Called(ctx, id, ownerID, status)
	return args.Get(0).(models.Medication), args.Error(1)
}
func (m *mockRepo) Delete(ctx context.Context, id, ownerID string) error {
	args := m.Called(ctx, id, ownerID)
	return args.Error(0)
}
func (m *mockRepo) Today(ctx context.Context, ownerID string, date, now time.Time) (TodayResponse, error) {
	args := m.Called(ctx, ownerID, date, now)
	return args.Get(0).(TodayResponse), args.Error(1)
}
func (m *mockRepo) ListLogs(ctx context.Context, medicationID, ownerID string) ([]models.MedicationLog, error) {
	args := m.Called(ctx, medicationID, ownerID)
	return args.Get(0).([]models.MedicationLog), args.Error(1)
}
func (m *mockRepo) CreateLog(ctx context.Context, medicationID, ownerID string, payload LogPayload, now time.Time) (models.MedicationLog, error) {
	args := m.Called(ctx, medicationID, ownerID, payload, now)
	return args.Get(0).(models.MedicationLog), args.Error(1)
}
func (m *mockRepo) DeleteLog(ctx context.Context, logID, ownerID string) error {
	args := m.Called(ctx, logID, ownerID)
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

func TestList(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		m := new(mockRepo)
		meds := []models.Medication{{ID: "med-1", Name: "Amoxicilina"}}
		m.On("List", mock.Anything, "user-1", "pet-1", "active").Return(meds, nil)
		h := NewHandler(m)
		c, w := setupContext(http.MethodGet, "/medications?pet_id=pet-1&status=active", "", nil)

		h.List(c)

		require.Equal(t, http.StatusOK, w.Code)
		m.AssertExpectations(t)
	})

	t.Run("invalid status", func(t *testing.T) {
		m := new(mockRepo)
		h := NewHandler(m)
		c, w := setupContext(http.MethodGet, "/medications?status=foo", "", nil)
		h.List(c)
		require.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestCreate(t *testing.T) {
	body := `{"pet_id":"11111111-1111-1111-1111-111111111111","name":"Amoxicilina","dose":"1 tableta","route":"oral","frequency_type":"daily","times":["20:00","08:00"],"start_date":"2026-02-01"}`
	expectedPayload := CreatePayload{
		PetID: "11111111-1111-1111-1111-111111111111", Name: "Amoxicilina", Dose: "1 tableta",
		Route: "oral", FrequencyType: "daily", StartDate: "2026-02-01",
		Times: []string{"08:00", "20:00"},
	}

	t.Run("success", func(t *testing.T) {
		m := new(mockRepo)
		m.On("Create", mock.Anything, "user-1", expectedPayload, []string{"08:00", "20:00"}).
			Return(models.Medication{ID: "med-1"}, nil)
		h := NewHandler(m)
		c, w := setupContext(http.MethodPost, "/medications", body, nil)

		h.Create(c)

		require.Equal(t, http.StatusCreated, w.Code)
		m.AssertExpectations(t)
	})

	t.Run("daily without times", func(t *testing.T) {
		m := new(mockRepo)
		h := NewHandler(m)
		c, w := setupContext(http.MethodPost, "/medications",
			`{"pet_id":"11111111-1111-1111-1111-111111111111","name":"X","dose":"1","frequency_type":"daily","start_date":"2026-02-01"}`, nil)
		h.Create(c)
		require.Equal(t, http.StatusBadRequest, w.Code)
		m.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("end before start", func(t *testing.T) {
		m := new(mockRepo)
		h := NewHandler(m)
		c, w := setupContext(http.MethodPost, "/medications",
			`{"pet_id":"11111111-1111-1111-1111-111111111111","name":"X","dose":"1","frequency_type":"as_needed","start_date":"2026-02-10","end_date":"2026-02-01"}`, nil)
		h.Create(c)
		require.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("pet not found", func(t *testing.T) {
		m := new(mockRepo)
		m.On("Create", mock.Anything, "user-1", expectedPayload, []string{"08:00", "20:00"}).
			Return(models.Medication{}, ErrNotFound)
		h := NewHandler(m)
		c, w := setupContext(http.MethodPost, "/medications", body, nil)
		h.Create(c)
		require.Equal(t, http.StatusNotFound, w.Code)
		m.AssertExpectations(t)
	})
}

func TestUpdateAndStatusAndDelete(t *testing.T) {
	t.Run("update success", func(t *testing.T) {
		m := new(mockRepo)
		payload := UpdatePayload{Name: "Nuevo", Dose: "2", FrequencyType: "as_needed", StartDate: "2026-02-01", Times: []string{}}
		m.On("Update", mock.Anything, "med-1", "user-1", payload, []string{}).Return(models.Medication{ID: "med-1"}, nil)
		h := NewHandler(m)
		c, w := setupContext(http.MethodPut, "/medications/med-1",
			`{"name":"Nuevo","dose":"2","frequency_type":"as_needed","start_date":"2026-02-01"}`, gin.Params{{Key: "id", Value: "med-1"}})
		h.Update(c)
		require.Equal(t, http.StatusOK, w.Code)
		m.AssertExpectations(t)
	})

	t.Run("status invalid", func(t *testing.T) {
		m := new(mockRepo)
		h := NewHandler(m)
		c, w := setupContext(http.MethodPatch, "/medications/med-1/status", `{"status":"otro"}`, gin.Params{{Key: "id", Value: "med-1"}})
		h.UpdateStatus(c)
		require.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("status success", func(t *testing.T) {
		m := new(mockRepo)
		m.On("UpdateStatus", mock.Anything, "med-1", "user-1", "paused").Return(models.Medication{ID: "med-1", Status: "paused"}, nil)
		h := NewHandler(m)
		c, w := setupContext(http.MethodPatch, "/medications/med-1/status", `{"status":"paused"}`, gin.Params{{Key: "id", Value: "med-1"}})
		h.UpdateStatus(c)
		require.Equal(t, http.StatusOK, w.Code)
		m.AssertExpectations(t)
	})

	t.Run("delete not found", func(t *testing.T) {
		m := new(mockRepo)
		m.On("Delete", mock.Anything, "med-1", "user-1").Return(ErrNotFound)
		h := NewHandler(m)
		c, w := setupContext(http.MethodDelete, "/medications/med-1", "", gin.Params{{Key: "id", Value: "med-1"}})
		h.Delete(c)
		require.Equal(t, http.StatusNotFound, w.Code)
		m.AssertExpectations(t)
	})
}

func TestToday(t *testing.T) {
	m := new(mockRepo)
	resp := TodayResponse{Date: "2026-02-10", Doses: []TodayDose{{MedicationID: "med-1", Status: "pending"}}}
	m.On("Today", mock.Anything, "user-1", mock.AnythingOfType("time.Time"), mock.AnythingOfType("time.Time")).Return(resp, nil)
	h := NewHandler(m)
	c, w := setupContext(http.MethodGet, "/medications/today?date=2026-02-10", "", nil)

	h.Today(c)

	require.Equal(t, http.StatusOK, w.Code)
	var out map[string]TodayResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &out))
	require.Len(t, out["data"].Doses, 1)
	m.AssertExpectations(t)
}

func TestCreateLog(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		m := new(mockRepo)
		m.On("CreateLog", mock.Anything, "med-1", "user-1", mock.MatchedBy(func(p LogPayload) bool {
			return p.ScheduledDate == "2026-02-10" && p.ScheduledTime == "08:00" && p.Status == "given"
		}), mock.AnythingOfType("time.Time")).Return(models.MedicationLog{ID: "log-1"}, nil)
		h := NewHandler(m)
		c, w := setupContext(http.MethodPost, "/medications/med-1/logs",
			`{"scheduled_date":"2026-02-10","scheduled_time":"8:00","status":"given"}`, gin.Params{{Key: "id", Value: "med-1"}})
		h.CreateLog(c)
		require.Equal(t, http.StatusCreated, w.Code)
		m.AssertExpectations(t)
	})

	t.Run("already logged", func(t *testing.T) {
		m := new(mockRepo)
		m.On("CreateLog", mock.Anything, "med-1", "user-1", mock.Anything, mock.AnythingOfType("time.Time")).Return(models.MedicationLog{}, ErrAlreadyLogged)
		h := NewHandler(m)
		c, w := setupContext(http.MethodPost, "/medications/med-1/logs",
			`{"scheduled_date":"2026-02-10","scheduled_time":"08:00","status":"given"}`, gin.Params{{Key: "id", Value: "med-1"}})
		h.CreateLog(c)
		require.Equal(t, http.StatusConflict, w.Code)
		m.AssertExpectations(t)
	})

	t.Run("invalid slot", func(t *testing.T) {
		m := new(mockRepo)
		m.On("CreateLog", mock.Anything, "med-1", "user-1", mock.Anything, mock.AnythingOfType("time.Time")).Return(models.MedicationLog{}, ErrInvalid)
		h := NewHandler(m)
		c, w := setupContext(http.MethodPost, "/medications/med-1/logs",
			`{"scheduled_date":"2026-02-10","scheduled_time":"08:00","status":"skipped"}`, gin.Params{{Key: "id", Value: "med-1"}})
		h.CreateLog(c)
		require.Equal(t, http.StatusBadRequest, w.Code)
		m.AssertExpectations(t)
	})

	t.Run("invalid time format", func(t *testing.T) {
		m := new(mockRepo)
		h := NewHandler(m)
		c, w := setupContext(http.MethodPost, "/medications/med-1/logs",
			`{"scheduled_date":"2026-02-10","scheduled_time":"25:00","status":"given"}`, gin.Params{{Key: "id", Value: "med-1"}})
		h.CreateLog(c)
		require.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestDeleteLog(t *testing.T) {
	m := new(mockRepo)
	m.On("DeleteLog", mock.Anything, "log-1", "user-1").Return(nil)
	h := NewHandler(m)
	c, w := setupContext(http.MethodDelete, "/medication-logs/log-1", "", gin.Params{{Key: "id", Value: "log-1"}})
	h.DeleteLog(c)
	require.Equal(t, http.StatusOK, w.Code)
	m.AssertExpectations(t)
}
