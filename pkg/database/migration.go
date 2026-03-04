package database

import (
	"log"
	"time"

	"github.com/vuhoangnam/agnos-middleware/internal/model"
	"gorm.io/gorm"
)

// RunAutoMigrate synchronizes the database schema and seeds initial data
func RunAutoMigrate(db *gorm.DB) {
	log.Println("Loading Auto Migrations")

	err := db.AutoMigrate(
		&model.Patient{},
		&model.Staff{},
		&model.Session{},
	)

	if err != nil {
		log.Fatal("Database Migration Failed: ", err)
	}
	seedPatients(db)
	log.Println("Database Migration Successfully!")
}

// seedPatients injects dummy data for testing purposes if the table is empty
func seedPatients(db *gorm.DB) {
	var count int64

	if err := db.Model(&model.Patient{}).Count(&count); err != nil {
		log.Printf("Failed to create fake patients: %v", err)
		return
	}

	if count > 0 {
		log.Println("Patients already exist, skipping seed.")
		return
	}

	log.Println("Seeding dummy patient data...")

	patients := []model.Patient{
		{
			FirstName:   "Nam",
			LastName:    "Vu Hoang",
			Email:       "nam.vu@example.com",
			PhoneNumber: "0901234567",
			NationalID:  "123456789",
			Hospital:    "Hanoi International Hospital",
			DateOfBirth: time.Date(2003, 3, 15, 0, 0, 0, 0, time.Local),
		},
		{
			FirstName:   "John",
			LastName:    "Doe",
			Email:       "john.doe@example.com",
			PhoneNumber: "0987654321",
			NationalID:  "987654321",
			Hospital:    "City General Hospital",
			DateOfBirth: time.Date(1995, 1, 1, 0, 0, 0, 0, time.Local),
		},
	}

	if err := db.Create(&patients).Error; err != nil {
		log.Printf("Could not seed patients: %v", err)
	} else {
		log.Println("Seeded 2 patients successfully!")
	}
}
