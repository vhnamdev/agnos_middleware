package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Session struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	StaffID      string    `gorm:"type:varchar(100);not null;index" json:"staff_id"`
	RefreshToken string    `gorm:"type:text;not null" json:"refresh_token"`
	UserAgent    string    `gorm:"type:varchar(255)" json:"user_agent"`
	ClientIP     string    `gorm:"type:varchar(50)" json:"client_ip"`
	IsBlocked    bool      `gorm:"default:false" json:"is_blocked"`
	ExpiresAt    time.Time `gorm:"not null" json:"expires_at"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`
}


func (s *Session) BeforeCreate(tx *gorm.DB) (err error) {
	s.ID = uuid.New()
	return
}
