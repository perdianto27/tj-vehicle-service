package db

import (
	"fmt"
	"tj-vehicle-service/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewPostgresDB(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	// Auto migrate tables
	if err := db.AutoMigrate(&models.VehicleLocation{}); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	fmt.Println("Connected to PostgreSQL and migrated tables")
	return db, nil
}