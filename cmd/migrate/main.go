package main

import (
	"log"

	"tj-vehicle-service/internal/config"
	"tj-vehicle-service/internal/db"
	"tj-vehicle-service/internal/models"
)

func main() {
	cfg := config.LoadConfig()

	dbConn, err := db.NewPostgresDB(cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}

	// AutoMigrate tables
	if err := dbConn.AutoMigrate(&models.VehicleLocation{}); err != nil {
		log.Fatal("Migration failed:", err)
	}

	log.Println("Migration finished successfully")
}