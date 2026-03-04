package unit

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/vuhoangnam/agnos-middleware/internal/dto"
	"github.com/vuhoangnam/agnos-middleware/internal/model"
	"github.com/vuhoangnam/agnos-middleware/internal/service"
	"github.com/vuhoangnam/agnos-middleware/pkg/token"
	"github.com/vuhoangnam/agnos-middleware/pkg/utils"
)

type MockStaffRepo struct{ mock.Mock }

func (m *MockStaffRepo) Create(ctx context.Context, s *model.Staff) error {
	return m.Called(ctx, s).Error(0)
}
func (m *MockStaffRepo) IsUserNameExist(ctx context.Context, u string) (bool, error) {
	args := m.Called(ctx, u)
	return args.Bool(0), args.Error(1)
}
func (m *MockStaffRepo) GetByUserName(ctx context.Context, u string) (*model.Staff, error) {
	args := m.Called(ctx, u)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Staff), args.Error(1)
}

type MockSessionRepo struct{ mock.Mock }

func (m *MockSessionRepo) Create(ctx context.Context, s *model.Session) error {
	return m.Called(ctx, s).Error(0)
}

func TestStaffService(t *testing.T) {
	mockStaffRepo := new(MockStaffRepo)
	mockSessionRepo := new(MockSessionRepo)
	tm := token.NewToken("agnos_secret_key_1234567890123456", "agnos_secret_key_1234567890123456", time.Hour, time.Hour)
	svc := service.NewStaffService(mockStaffRepo, tm, mockSessionRepo)

	t.Run("Register_Positive", func(t *testing.T) {
		data := dto.Create{UserName: "nam_greenwich", Password: "secure_pass", Hospital: "Hanoi Clinic"}

		mockStaffRepo.On("IsUserNameExist", mock.Anything, "nam_greenwich").Return(false, nil).Once()
		mockStaffRepo.On("Create", mock.Anything, mock.MatchedBy(func(s *model.Staff) bool {
			return s.UserName == "nam_greenwich" && s.Hospital == "Hanoi Clinic"
		})).Return(nil).Once()

		err := svc.Create(context.Background(), data)
		assert.NoError(t, err)
	})

	t.Run("Register_Negative_UserExists", func(t *testing.T) {
		data := dto.Create{UserName: "duplicate_user", Password: "123", Hospital: "Agnos"}
		mockStaffRepo.On("IsUserNameExist", mock.Anything, "duplicate_user").Return(true, nil).Once()

		err := svc.Create(context.Background(), data)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "user name is exist")
	})

	t.Run("Login_Positive", func(t *testing.T) {
		password := "password123"
		hashed, _ := utils.HashPassword(password)
		staff := &model.Staff{UserName: "staff_01", Password: hashed, Hospital: "Agnos"}
		loginData := dto.Login{UserName: "staff_01", Password: password}

		mockStaffRepo.On("GetByUserName", mock.Anything, "staff_01").Return(staff, nil).Once()
		mockSessionRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Once()

		s, access, refresh, err := svc.Login(context.Background(), loginData, "Mozilla", "1.1.1.1")

		assert.NoError(t, err)
		assert.NotNil(t, s)
		assert.Equal(t, "staff_01", s.UserName)
		assert.NotEmpty(t, access)
		assert.NotEmpty(t, refresh)
	})

	t.Run("Login_Negative_WrongPassword", func(t *testing.T) {
		hashed, _ := utils.HashPassword("real_password")
		staff := &model.Staff{UserName: "user_A", Password: hashed}
		loginData := dto.Login{UserName: "user_A", Password: "wrong_password"}

		mockStaffRepo.On("GetByUserName", mock.Anything, "user_A").Return(staff, nil).Once()

		_, _, _, err := svc.Login(context.Background(), loginData, "", "")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Password is not correct")
	})

	t.Run("Login_Negative_UserNotFound", func(t *testing.T) {
		mockStaffRepo.On("GetByUserName", mock.Anything, "ghost").Return((*model.Staff)(nil), errors.New("not found")).Once()

		_, _, _, err := svc.Login(context.Background(), dto.Login{UserName: "ghost", Password: "123"}, "", "")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Staff not found")
	})
}
