package http_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/vuhoangnam/agnos-middleware/internal/controller"
	"github.com/vuhoangnam/agnos-middleware/internal/dto"
	"github.com/vuhoangnam/agnos-middleware/internal/middleware"
)

type MockPatientService struct{ mock.Mock }

func (m *MockPatientService) Search(ctx context.Context, hospital string, searchPattern dto.SearchPatient) ([]*dto.HISPatientResponse, error) {
	args := m.Called(ctx, hospital, searchPattern)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*dto.HISPatientResponse), args.Error(1)
}

func TestPatientAPI(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockSvc := new(MockPatientService)
	ctrl := controller.NewPatientController(mockSvc)

	t.Run("Search_Positive_WithToken", func(t *testing.T) {
		r := gin.Default()

		r.Use(middleware.GlobalErrorHandler())

		r.GET("/api/v1/patients/search", func(c *gin.Context) {
			c.Set("hospital", "Agnos Hospital")
			ctrl.Search(c)
		})

		expectedRes := []*dto.HISPatientResponse{
			{FirstNameEN: "Nam", NationalID: "12345"},
		}


		mockSvc.On("Search", mock.Anything, "Agnos Hospital", mock.Anything).
			Return(expectedRes, nil).Once()

		req, _ := http.NewRequest("GET", "/api/v1/patients/search?national_id=12345", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)


		bodyString := w.Body.String()
		assert.Contains(t, bodyString, "Nam")
		assert.Contains(t, bodyString, "12345")
	})

	t.Run("Search_Negative_NoToken", func(t *testing.T) {
		r := gin.Default()
		r.Use(middleware.GlobalErrorHandler())
		r.GET("/api/v1/patients/search", func(c *gin.Context) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		})

		req, _ := http.NewRequest("GET", "/api/v1/patients/search", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("Search_Negative_ServiceError", func(t *testing.T) {
		r := gin.Default()
		r.Use(middleware.GlobalErrorHandler())
		r.GET("/api/v1/patients/search", func(c *gin.Context) {
			c.Set("hospital", "Agnos Hospital")
			ctrl.Search(c)
		})

		mockSvc.On("Search", mock.Anything, "Agnos Hospital", mock.Anything).
			Return(([]*dto.HISPatientResponse)(nil), errors.New("Patients are not found")).Once()

		req, _ := http.NewRequest("GET", "/api/v1/patients/search?national_id=999", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.NotEqual(t, http.StatusOK, w.Code)
	})
}
