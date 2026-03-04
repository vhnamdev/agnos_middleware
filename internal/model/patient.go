package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Patient struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	NationalID  string    `gorm:"type:varchar(20);index" json:"national_id"`
	PassportID  string    `gorm:"type:varchar(20);index" json:"passport_id"`
	FirstName   string    `gorm:"type:varchar(20);not null" json:"first_name"`
	MiddleName  string    `gorm:"type:varchar(20)" json:"middle_name"`
	LastName    string    `gorm:"type:varchar(20);not null" json:"last_name"`
	DateOfBirth time.Time `json:"date_of_birth"`
	PhoneNumber string    `gorm:"type:varchar(20);not null" json:"phone_number"`
	Email       string    `gorm:"type:varchar(100);uniqueIndex;not null" json:"email"`
	Hospital    string    `gorm:"type:varchar(100);not null;index" json:"hospital"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (p *Patient) BeforeCreate(tx *gorm.DB) (err error) {
	p.ID = uuid.New()
	return
}
