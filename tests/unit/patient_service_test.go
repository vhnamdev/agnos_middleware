package unit

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/vuhoangnam/agnos-middleware/internal/dto"
	"github.com/vuhoangnam/agnos-middleware/internal/model"
	"github.com/vuhoangnam/agnos-middleware/internal/service"
)

type MockPatientRepo struct{ mock.Mock }

func (m *MockPatientRepo) Search(ctx context.Context, h string, s dto.SearchPatient) ([]*model.Patient, error) {
	args := m.Called(ctx, h, s)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.Patient), args.Error(1)
}

type MockHISClient struct{ mock.Mock }

func (m *MockHISClient) FetchFromHospital(ctx context.Context, id string) (*dto.HISPatientResponse, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.HISPatientResponse), args.Error(1)
}

func TestPatientService_Search(t *testing.T) {
	mockRepo := new(MockPatientRepo)
	mockHIS := new(MockHISClient)
	svc := service.NewPatientService(mockRepo, mockHIS)

	hospital := "Hanoi International Hospital"
	searchQuery := dto.SearchPatient{NationalID: "123456789"}

	t.Run("Search_Positive_FullFlow", func(t *testing.T) {

		dbPatients := []*model.Patient{
			{FirstName: "Nam", NationalID: "123456789", Hospital: hospital},
		}
		mockRepo.On("Search", mock.Anything, hospital, searchQuery).Return(dbPatients, nil).Once()

		hisResponse := &dto.HISPatientResponse{
			FirstNameEN: "Nam",
			PatientHN:   "HN001",
			NationalID:  "123456789",
		}
		mockHIS.On("FetchFromHospital", mock.Anything, "123456789").Return(hisResponse, nil).Once()

		res, err := svc.Search(context.Background(), hospital, searchQuery)

		assert.NoError(t, err)
		assert.Len(t, res, 1)
		assert.Equal(t, "Nam", res[0].FirstNameEN)
		mockRepo.AssertExpectations(t)
		mockHIS.AssertExpectations(t)
	})

	t.Run("Search_Negative_NotFoundInDB", func(t *testing.T) {

		mockRepo.On("Search", mock.Anything, hospital, searchQuery).
			Return(([]*model.Patient)(nil), errors.New("record not found")).Once()

		res, err := svc.Search(context.Background(), hospital, searchQuery)

		assert.Error(t, err)
		assert.Nil(t, res)
		assert.Contains(t, err.Error(), "Patients are not found")
	})

	t.Run("Search_Negative_DatabaseError", func(t *testing.T) {

		mockRepo.On("Search", mock.Anything, hospital, searchQuery).
			Return(([]*model.Patient)(nil), errors.New("db connection lost")).Once()

		res, err := svc.Search(context.Background(), hospital, searchQuery)

		assert.Error(t, err)
		assert.Nil(t, res)
		assert.Contains(t, err.Error(), "Patients are not found")
	})

	t.Run("Search_Negative_HISClientFailsButDBWorks", func(t *testing.T) {

		dbPatients := []*model.Patient{{NationalID: "999"}}
		mockRepo.On("Search", mock.Anything, "A", mock.Anything).Return(dbPatients, nil).Once()
		mockHIS.On("FetchFromHospital", mock.Anything, "999").Return(nil, errors.New("HIS timeout")).Once()

		res, err := svc.Search(context.Background(), "A", dto.SearchPatient{})

		assert.NoError(t, err)
		assert.Len(t, res, 1)
		assert.Nil(t, res[0])
	})
}
