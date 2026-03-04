package repository

import (
	"context"

	"github.com/vuhoangnam/agnos-middleware/internal/dto"
	"github.com/vuhoangnam/agnos-middleware/internal/model"
	"gorm.io/gorm"
)

type PatientRepository interface {
	Search(ctx context.Context, hospital string, searchPattern dto.SearchPatient) ([]*model.Patient, error)
}

type patientRepo struct {
	db *gorm.DB
}

func NewPatientRepository(db *gorm.DB) PatientRepository {
	return &patientRepo{
		db: db,
	}
}

// Search patient by Email, Firstname, MiddleName etc
func (p *patientRepo) Search(ctx context.Context, hospital string, searchPattern dto.SearchPatient) ([]*model.Patient, error) {
	var patients []*model.Patient

	query := p.db.WithContext(ctx).Model(&model.Patient{}).Where("hospital = ?", hospital)

	if searchPattern.Email != "" {
		query = query.Where("email = ?", searchPattern.Email)
	}

	if searchPattern.FirstName != "" {
		query = query.Where("first_name = ?", searchPattern.FirstName)
	}
	if searchPattern.MiddleName != "" {
		query = query.Where("middle_name = ?", searchPattern.MiddleName)
	}
	if searchPattern.LastName != "" {
		query = query.Where("last_name = ?", searchPattern.LastName)
	}
	if searchPattern.NationalID != "" {
		query = query.Where("national_id = ?", searchPattern.NationalID)
	}
	if searchPattern.PassportID != "" {
		query = query.Where("passport_id = ?", searchPattern.PassportID)
	}
	if searchPattern.PhoneNumber != "" {
		query = query.Where("phone_number = ?", searchPattern.PhoneNumber)
	}
	if searchPattern.DateOfBirth != "" {
		query = query.Where("date_of_birth = ?", searchPattern.DateOfBirth)
	}
	if err := query.Find(&patients).Error; err != nil {
		return nil, err
	}
	return patients, nil
}
