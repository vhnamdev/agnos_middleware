package model

import (
	"time"

	"github.com/google/uuid"

	"gorm.io/gorm"
)

type Staff struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	UserName  string    `gorm:"type:varchar(20);uniqueIndex;not null" json:"user_name"`
	Password  string    `gorm:"not null" json:"-"`
	Hospital  string    `gorm:"type:varchar(100);not null;index" json:"hospital"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (s *Staff) BeforeCreate(tx *gorm.DB) (err error) {
	s.ID = uuid.New()
	return
}
