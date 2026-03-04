package repository

import (
	"context"

	"github.com/vuhoangnam/agnos-middleware/internal/model"
	"gorm.io/gorm"
)

type StaffRepository interface {
	Create(ctx context.Context, staff *model.Staff) error
	IsUserNameExist(ctx context.Context, userName string) (bool, error)
	GetByUserName(ctx context.Context, userName string) (*model.Staff, error)
}

type staffRepo struct {
	db *gorm.DB
}

func NewStaffRepository(db *gorm.DB) StaffRepository {
	return &staffRepo{
		db: db,
	}
}

// Create 
func (s *staffRepo) Create(ctx context.Context, staff *model.Staff) error {
	return s.db.WithContext(ctx).Create(staff).Error
}

// Get by username when login
func (s *staffRepo) GetByUserName(ctx context.Context, userName string) (*model.Staff, error) {
	var staff model.Staff

	if err := s.db.WithContext(ctx).Where("user_name = ?", userName).First(&staff).Error; err != nil {
		return nil, err
	}

	return &staff, nil
}

// Check username is exist
func (s *staffRepo) IsUserNameExist(ctx context.Context, userName string) (bool, error) {
	var count int64

	if err := s.db.WithContext(ctx).Model(&model.Staff{}).Where("user_name = ?", userName).Count(&count).Error; err != nil {
		return false, err
	}

	return count > 1, nil
}
