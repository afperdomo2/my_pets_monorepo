package care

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

type mockRepo struct {
	mock.Mock
}

func (m *mockRepo) ListTasks(ctx context.Context, ownerID, petID string, active *bool) ([]models.CareTask, error) {
	args := m.Called(ctx, ownerID, petID, active)
	return args.Get(0).([]models.CareTask), args.Error(1)
}
func (m *mockRepo) CreateTask(ctx context.Context, ownerID string, payload CreateTaskPayload, times []string, weekdays []int) (models.CareTask, error) {
	args := m.Called(ctx, ownerID, payload, times, weekdays)
	return args.Get(0).(models.CareTask), args.Error(1)
}
func (m *mockRepo) UpdateTask(ctx context.Context, id, ownerID string, payload UpdateTaskPayload, times []string, weekdays []int) (models.CareTask, error) {
	args := m.Called(ctx, id, ownerID, payload, times, weekdays)
	return args.Get(0).(models.CareTask), args.Error(1)
}
func (m *mockRepo) DeleteTask(ctx context.Context, id, ownerID string) error {
	args := m.Called(ctx, id, ownerID)
	return args.Error(0)
}
func (m *mockRepo) Today(ctx context.Context, ownerID string, date, now time.Time) (TodayResponse, error) {
	args := m.Called(ctx, ownerID, date, now)
	return args.Get(0).(TodayResponse), args.Error(1)
}
func (m *mockRepo) ListLogs(ctx context.Context, ownerID, petID string, from, to *time.Time) ([]models.CareLog, error) {
	args := m.Called(ctx, ownerID, petID, from, to)
	return args.Get(0).([]models.CareLog), args.Error(1)
}
func (m *mockRepo) CreateLog(ctx context.Context, ownerID string, payload LogPayload, now time.Time) (models.CareLog, error) {
	args := m.Called(ctx, ownerID, payload, now)
	return args.Get(0).(models.CareLog), args.Error(1)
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

func TestListTasks(t *testing.T) {
	m := new(mockRepo)
	m.On("ListTasks", mock.Anything, "user-1", "pet-1", mock.Anything).Return([]models.CareTask{{ID: "t-1"}}, nil)
	h := NewHandler(m)
	c, w := setupContext(http.MethodGet, "/care-tasks?pet_id=pet-1&active=true", "", nil)
	h.ListTasks(c)
	require.Equal(t, http.StatusOK, w.Code)
	m.AssertExpectations(t)
}

func TestCreateTask(t *testing.T) {
	body := `{"pet_id":"11111111-1111-1111-1111-111111111111","title":"Comida","category":"feeding","frequency_type":"daily","times":["20:00","08:00"]}`
	t.Run("success", func(t *testing.T) {
		m := new(mockRepo)
		m.On("CreateTask", mock.Anything, "user-1", mock.MatchedBy(func(p CreateTaskPayload) bool {
			return p.PetID == "11111111-1111-1111-1111-111111111111" && len(p.Times) == 2 && p.Times[0] == "08:00"
		}), []string{"08:00", "20:00"}, []int{}).Return(models.CareTask{ID: "t-1"}, nil)
		h := NewHandler(m)
		c, w := setupContext(http.MethodPost, "/care-tasks", body, nil)
		h.CreateTask(c)
		require.Equal(t, http.StatusCreated, w.Code)
		m.AssertExpectations(t)
	})

	t.Run("weekly without weekdays", func(t *testing.T) {
		m := new(mockRepo)
		h := NewHandler(m)
		c, w := setupContext(http.MethodPost, "/care-tasks",
			`{"pet_id":"11111111-1111-1111-1111-111111111111","title":"Paseo","frequency_type":"weekly","times":["08:00"]}`, nil)
		h.CreateTask(c)
		require.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("pet not found", func(t *testing.T) {
		m := new(mockRepo)
		m.On("CreateTask", mock.Anything, "user-1", mock.Anything, []string{"08:00", "20:00"}, []int{}).Return(models.CareTask{}, ErrNotFound)
		h := NewHandler(m)
		c, w := setupContext(http.MethodPost, "/care-tasks", body, nil)
		h.CreateTask(c)
		require.Equal(t, http.StatusNotFound, w.Code)
		m.AssertExpectations(t)
	})
}

func TestUpdateAndDeleteTask(t *testing.T) {
	t.Run("update success", func(t *testing.T) {
		m := new(mockRepo)
		m.On("UpdateTask", mock.Anything, "t-1", "user-1", mock.Anything, []string{"09:00"}, []int{1, 3}).
			Return(models.CareTask{ID: "t-1"}, nil)
		h := NewHandler(m)
		c, w := setupContext(http.MethodPut, "/care-tasks/t-1",
			`{"title":"Paseo","category":"walk","frequency_type":"weekly","weekdays":[3,1],"times":["9:00"],"active":true}`,
			gin.Params{{Key: "id", Value: "t-1"}})
		h.UpdateTask(c)
		require.Equal(t, http.StatusOK, w.Code)
		m.AssertExpectations(t)
	})

	t.Run("delete not found", func(t *testing.T) {
		m := new(mockRepo)
		m.On("DeleteTask", mock.Anything, "t-1", "user-1").Return(ErrNotFound)
		h := NewHandler(m)
		c, w := setupContext(http.MethodDelete, "/care-tasks/t-1", "", gin.Params{{Key: "id", Value: "t-1"}})
		h.DeleteTask(c)
		require.Equal(t, http.StatusNotFound, w.Code)
		m.AssertExpectations(t)
	})
}

func TestToday(t *testing.T) {
	m := new(mockRepo)
	resp := TodayResponse{Date: "2026-02-10", Tasks: []TodayTask{{TaskID: "t-1", Status: "pending"}}}
	m.On("Today", mock.Anything, "user-1", mock.AnythingOfType("time.Time"), mock.AnythingOfType("time.Time")).Return(resp, nil)
	h := NewHandler(m)
	c, w := setupContext(http.MethodGet, "/care-tasks/today?date=2026-02-10", "", nil)
	h.Today(c)
	require.Equal(t, http.StatusOK, w.Code)
	m.AssertExpectations(t)
}

func TestCareLogs(t *testing.T) {
	t.Run("create success", func(t *testing.T) {
		m := new(mockRepo)
		m.On("CreateLog", mock.Anything, "user-1", mock.MatchedBy(func(p LogPayload) bool {
			return p.TaskID == "11111111-1111-1111-1111-111111111111" && p.ScheduledTime == "08:00" && p.Status == "done"
		}), mock.AnythingOfType("time.Time")).Return(models.CareLog{ID: "l-1"}, nil)
		h := NewHandler(m)
		c, w := setupContext(http.MethodPost, "/care-logs",
			`{"task_id":"11111111-1111-1111-1111-111111111111","scheduled_date":"2026-02-10","scheduled_time":"8:00","status":"done"}`, nil)
		h.CreateLog(c)
		require.Equal(t, http.StatusCreated, w.Code)
		m.AssertExpectations(t)
	})

	t.Run("duplicate log", func(t *testing.T) {
		m := new(mockRepo)
		m.On("CreateLog", mock.Anything, "user-1", mock.Anything, mock.AnythingOfType("time.Time")).Return(models.CareLog{}, ErrAlreadyLogged)
		h := NewHandler(m)
		c, w := setupContext(http.MethodPost, "/care-logs",
			`{"task_id":"11111111-1111-1111-1111-111111111111","scheduled_date":"2026-02-10","scheduled_time":"08:00","status":"done"}`, nil)
		h.CreateLog(c)
		require.Equal(t, http.StatusConflict, w.Code)
		m.AssertExpectations(t)
	})

	t.Run("list logs", func(t *testing.T) {
		m := new(mockRepo)
		m.On("ListLogs", mock.Anything, "user-1", "pet-1", (*time.Time)(nil), (*time.Time)(nil)).
			Return([]models.CareLog{{ID: "l-1"}}, nil)
		h := NewHandler(m)
		c, w := setupContext(http.MethodGet, "/care-logs?pet_id=pet-1", "", nil)
		h.ListLogs(c)
		require.Equal(t, http.StatusOK, w.Code)
		m.AssertExpectations(t)
	})

	t.Run("delete log", func(t *testing.T) {
		m := new(mockRepo)
		m.On("DeleteLog", mock.Anything, "l-1", "user-1").Return(nil)
		h := NewHandler(m)
		c, w := setupContext(http.MethodDelete, "/care-logs/l-1", "", gin.Params{{Key: "id", Value: "l-1"}})
		h.DeleteLog(c)
		require.Equal(t, http.StatusOK, w.Code)
		m.AssertExpectations(t)
	})
}

var _ = errors.New
