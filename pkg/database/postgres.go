package database

import (
	"fmt"
	"log"
	"time"
	_ "time/tzdata"

	config "github.com/vuhoangnam/agnos-middleware/internal/configs"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// ConnectPostgres establishes a connection to the PostgreSQL database using GORM
// It also configures the underlying SQL connection pool to handle high concurrency,
// which is essential for load testing and ensuring application stability
func ConnectPostgres(cfg *config.Config) *gorm.DB {

	// Create dsn to open postgres
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=UTC",

		cfg.DBHost,
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBName,
		cfg.DBPort,
		cfg.DBSSLMode,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		log.Fatal("Can not connect to Postgres: ", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal("Error when get SQL DB: ", err)
	}

	// ----------------------TUNNING CONNNECTION POOL----------------------------

	// Keep 10 connections always open
	sqlDB.SetMaxIdleConns(10)

	// The maximum number of simultaneous connections is limited to 1000
	sqlDB.SetMaxOpenConns(1000)

	// Close and reconnect connections every hour.
	// This helps free up memory and clean up the system.
	sqlDB.SetConnMaxLifetime(time.Hour)

	log.Println("Connect to Postgres database successful")
	return db
}
