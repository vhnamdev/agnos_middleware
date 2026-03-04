package service

import (
	"context"
	"net/http"
	"time"

	"github.com/vuhoangnam/agnos-middleware/internal/dto"
	"github.com/vuhoangnam/agnos-middleware/internal/model"
	"github.com/vuhoangnam/agnos-middleware/internal/repository"
	"github.com/vuhoangnam/agnos-middleware/pkg/apperr"
	"github.com/vuhoangnam/agnos-middleware/pkg/token"
	"github.com/vuhoangnam/agnos-middleware/pkg/utils"
)

type StaffService interface {
	Create(ctx context.Context, data dto.Create) error
	Login(ctx context.Context, data dto.Login, userAgent, clientIP string) (*model.Staff, string, string, error)
}

type staffService struct {
	staffRepo   repository.StaffRepository
	token       *token.TokenMaster
	sessionRepo repository.SessionRepository
}

func NewStaffService(staffRepo repository.StaffRepository, token *token.TokenMaster, sessionRepo repository.SessionRepository) StaffService {
	return &staffService{
		staffRepo:   staffRepo,
		token:       token,
		sessionRepo: sessionRepo,
	}
}

// Create new staff
func (s *staffService) Create(ctx context.Context, data dto.Create) error {

	// Check if user name is exist, return bad request
	isExist, err := s.staffRepo.IsUserNameExist(ctx, data.UserName)

	if err != nil {
		return apperr.Wrap(err, http.StatusInternalServerError, "Can not check this user name")
	}
	if isExist {
		return apperr.BadRequest("This user name is exist, please try another")
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(data.Password)

	if err != nil {
		return apperr.Wrap(err, http.StatusInternalServerError, "Can not hash password")
	}

	staff := &model.Staff{
		UserName: data.UserName,
		Hospital: data.Hospital,
		Password: hashedPassword,
	}

	return s.staffRepo.Create(ctx, staff)
}

// Login 
func (s *staffService) Login(ctx context.Context, data dto.Login, userAgent, clientIP string) (*model.Staff, string, string, error) {

	// Get staff by username
	staff, err := s.staffRepo.GetByUserName(ctx, data.UserName)

	// Check err
	if err != nil {
		// Map GORM's RecordNotFound to a 404 client error to avoid exposing DB structure
		if utils.IsRecordNotFoundError(err) {
			return nil, "", "", apperr.NotFound("Staff not found")
		}

		// Return database failed
		return nil, "", "", apperr.Wrap(err, http.StatusInternalServerError, "Database failed")
	}

	// Compare hashed password in DB and password from user's input
	if err := utils.ComparePassword(data.Password, staff.Password); err != nil {
		return nil, "", "", apperr.BadRequest("Password is not correct")
	}

	// Generate access token
	accessToken, err := s.token.GenerateAccessToken(staff.ID.String(), staff.Hospital)

	if err != nil {
		return nil, "", "", apperr.Wrap(err, http.StatusInternalServerError, "Can not generate access token")
	}

	// Generate refresh token
	refreshToken, err := s.token.GenerateRefreshToken(staff.ID.String())
	if err != nil {
		return nil, "", "", apperr.Wrap(err, http.StatusInternalServerError, "Can not generate refresh token")
	}

	// Create new session with access, refresh token, userAgent and client's ip
	session := &model.Session{
		StaffID:      staff.ID.String(),
		RefreshToken: refreshToken,
		UserAgent:    userAgent,
		ClientIP:     clientIP,
		IsBlocked:    false,
		ExpiresAt:    time.Now().Add(7 * 24 * time.Hour),
	}

	if err := s.sessionRepo.Create(ctx, session); err != nil {
		return nil, "", "", apperr.Wrap(err, http.StatusInternalServerError, "Can not create session")
	}
	return staff, accessToken, refreshToken, nil
}
