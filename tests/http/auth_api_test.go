package http_test

import (
	"bytes"
	"context"
	"encoding/json"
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
	"github.com/vuhoangnam/agnos-middleware/internal/model"
)

type MockStaffService struct{ mock.Mock }

func (m *MockStaffService) Create(ctx context.Context, d dto.Create) error {
	return m.Called(ctx, d).Error(0)
}

func (m *MockStaffService) Login(ctx context.Context, d dto.Login, ua, ip string) (*model.Staff, string, string, error) {
	args := m.Called(ctx, d, ua, ip)
	if args.Get(0) == nil {
		return nil, "", "", args.Error(3)
	}
	return args.Get(0).(*model.Staff), args.String(1), args.String(2), args.Error(3)
}

func TestAuthAPI(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockSvc := new(MockStaffService)
	ctrl := controller.NewStaffController(mockSvc)

	r := gin.Default()
	r.Use(middleware.GlobalErrorHandler())
	v1 := r.Group("/api/v1/auth")
	{
		v1.POST("/register", ctrl.Register)
		v1.POST("/login", ctrl.Login)
	}

	t.Run("Register_Positive", func(t *testing.T) {
		data := dto.Create{UserName: "nam_staff", Password: "123", Hospital: "Agnos"}
		body, _ := json.Marshal(data)

		// Setup mock cho case Positive
		mockSvc.On("Create", mock.Anything, data).Return(nil).Once()

		req, _ := http.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("Register_Negative_ValidationFail", func(t *testing.T) {

		req, _ := http.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer([]byte("{invalid-json")))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("Login_Positive", func(t *testing.T) {
		data := dto.Login{UserName: "nam_dev", Password: "123"}
		body, _ := json.Marshal(data)


		mockStaff := &model.Staff{UserName: "nam_dev", Hospital: "Agnos"}
		mockSvc.On("Login", mock.Anything, data, mock.Anything, mock.Anything).
			Return(mockStaff, "fake_access_token", "fake_refresh_token", nil).Once()

		req, _ := http.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "access_token")
	})

	t.Run("Login_Negative_WrongCredentials", func(t *testing.T) {
		data := dto.Login{UserName: "hacker", Password: "wrong_password"}
		body, _ := json.Marshal(data)


		mockSvc.On("Login", mock.Anything, data, mock.Anything, mock.Anything).
			Return((*model.Staff)(nil), "", "", errors.New("Password is not correct")).Once()

		req, _ := http.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.NotEqual(t, http.StatusOK, w.Code)
	})

	t.Run("Login_Negative_EmptyBody", func(t *testing.T) {

		req, _ := http.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer([]byte("{invalid")))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}
