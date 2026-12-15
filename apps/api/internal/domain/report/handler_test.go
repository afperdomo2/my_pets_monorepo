package report

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

var errTest = errors.New("test error")

type mockRepo struct {
	mock.Mock
}

func (m *mockRepo) GetCoverage(ctx context.Context, ownerID string, now time.Time) (CoverageReport, error) {
	args := m.Called(ctx, ownerID, now)
	return args.Get(0).(CoverageReport), args.Error(1)
}

func (m *mockRepo) GetPetHealthReport(ctx context.Context, petID, ownerID string, now time.Time) (PetHealthReport, error) {
	args := m.Called(ctx, petID, ownerID, now)
	return args.Get(0).(PetHealthReport), args.Error(1)
}

func setupGin() (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/", nil)
	return c, w
}

func TestGetCoverage_Success(t *testing.T) {
	m := new(mockRepo)
	handler := NewHandler(m)

	expected := CoverageReport{
		Summary: CoverageSummary{TotalPets: 1, UpToDatePets: 1, TotalRequiredItems: 2, UpToDateItems: 2},
		Pets: []PetCoverage{{
			PetID: "pet-1", PetName: "Nala", Species: "dog", Status: PetStatusUpToDate,
			TotalRequired: 2, UpToDateCount: 2, Items: []CoverageItem{},
		}},
	}
	m.On("GetCoverage", mock.Anything, "user-1", mock.AnythingOfType("time.Time")).Return(expected, nil)

	c, w := setupGin()
	c.Set("userID", "user-1")

	handler.GetCoverage(c)

	require.Equal(t, http.StatusOK, w.Code)
	var resp map[string]CoverageReport
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Equal(t, expected, resp["data"])
	m.AssertExpectations(t)
}

func TestGetCoverage_RepoError(t *testing.T) {
	m := new(mockRepo)
	handler := NewHandler(m)
	m.On("GetCoverage", mock.Anything, "user-1", mock.AnythingOfType("time.Time")).
		Return(CoverageReport{}, errTest)

	c, w := setupGin()
	c.Set("userID", "user-1")

	handler.GetCoverage(c)

	require.Equal(t, http.StatusInternalServerError, w.Code)
	m.AssertExpectations(t)
}

func TestGetPetHealthReport_Success(t *testing.T) {
	m := new(mockRepo)
	handler := NewHandler(m)

	expected := PetHealthReport{
		Pet:         PetInfo{ID: "pet-1", Name: "Nala", Species: "dog"},
		GeneratedAt: time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC),
		Coverage:    PetCoverage{PetID: "pet-1", PetName: "Nala", Status: PetStatusUpToDate, Items: []CoverageItem{}},
		HealthRecords: []HealthRecordReport{{
			ID: "rec-1", Category: "vaccine", Name: "Rabia", Applications: []ApplicationReport{},
		}},
		Exams: []ExamReport{},
	}
	m.On("GetPetHealthReport", mock.Anything, "pet-1", "user-1", mock.AnythingOfType("time.Time")).
		Return(expected, nil)

	c, w := setupGin()
	c.Set("userID", "user-1")
	c.Params = gin.Params{{Key: "pet_id", Value: "pet-1"}}

	handler.GetPetHealthReport(c)

	require.Equal(t, http.StatusOK, w.Code)
	var resp map[string]PetHealthReport
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Equal(t, "pet-1", resp["data"].Pet.ID)
	require.Len(t, resp["data"].HealthRecords, 1)
	m.AssertExpectations(t)
}

func TestGetPetHealthReport_InvalidID(t *testing.T) {
	m := new(mockRepo)
	handler := NewHandler(m)

	c, w := setupGin()
	c.Set("userID", "user-1")

	handler.GetPetHealthReport(c)

	require.Equal(t, http.StatusBadRequest, w.Code)
	m.AssertNotCalled(t, "GetPetHealthReport", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestGetPetHealthReport_NotFound(t *testing.T) {
	m := new(mockRepo)
	handler := NewHandler(m)
	m.On("GetPetHealthReport", mock.Anything, "pet-other", "user-1", mock.AnythingOfType("time.Time")).
		Return(PetHealthReport{}, ErrNotFound)

	c, w := setupGin()
	c.Set("userID", "user-1")
	c.Params = gin.Params{{Key: "pet_id", Value: "pet-other"}}

	handler.GetPetHealthReport(c)

	require.Equal(t, http.StatusNotFound, w.Code)
	m.AssertExpectations(t)
}

func TestGetPetHealthReport_RepoError(t *testing.T) {
	m := new(mockRepo)
	handler := NewHandler(m)
	m.On("GetPetHealthReport", mock.Anything, "pet-1", "user-1", mock.AnythingOfType("time.Time")).
		Return(PetHealthReport{}, errTest)

	c, w := setupGin()
	c.Set("userID", "user-1")
	c.Params = gin.Params{{Key: "pet_id", Value: "pet-1"}}

	handler.GetPetHealthReport(c)

	require.Equal(t, http.StatusInternalServerError, w.Code)
	m.AssertExpectations(t)
}
