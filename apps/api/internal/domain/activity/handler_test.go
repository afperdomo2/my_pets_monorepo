package activity

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type mockRepo struct {
	mock.Mock
}

func (m *mockRepo) List(ctx context.Context, ownerID, petID, activityType string, page, perPage int) (ActivityReport, error) {
	args := m.Called(ctx, ownerID, petID, activityType, page, perPage)
	return args.Get(0).(ActivityReport), args.Error(1)
}

func setupGin() (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	c.Set("userID", "user-1")
	return c, w
}

func TestListActivity(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		m := new(mockRepo)
		expected := ActivityReport{Data: []ActivityItem{{ID: "weight:1", Type: "weight"}}, Total: 1, Page: 1, PerPage: 10, TotalPages: 1}
		m.On("List", mock.Anything, "user-1", "pet-1", "weight", 1, 10).Return(expected, nil)
		h := NewHandler(m)
		c, w := setupGin()
		c.Request = httptest.NewRequest(http.MethodGet, "/activity?pet_id=pet-1&type=weight", nil)

		h.List(c)

		require.Equal(t, http.StatusOK, w.Code)
		var resp ActivityReport
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		require.Equal(t, 1, resp.Total)
		m.AssertExpectations(t)
	})

	t.Run("invalid type", func(t *testing.T) {
		m := new(mockRepo)
		h := NewHandler(m)
		c, w := setupGin()
		c.Request = httptest.NewRequest(http.MethodGet, "/activity?type=foo", nil)

		h.List(c)

		require.Equal(t, http.StatusBadRequest, w.Code)
		m.AssertNotCalled(t, "List", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	})
}
