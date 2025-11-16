package repository

import (
	"tj-vehicle-service/internal/models"

	"gorm.io/gorm"
)

type VehicleRepository interface {
	SaveVehicleLocation(loc *models.VehicleLocation) error
	GetLastLocation(vehicleID string) (*models.VehicleLocation, error)
	GetHistory(vehicleID string, start, end int64) ([]models.VehicleLocation, error)
}

type vehicleRepo struct {
	db *gorm.DB
}

func NewVehicleRepository(db *gorm.DB) VehicleRepository {
	return &vehicleRepo{db: db}
}

func (r *vehicleRepo) SaveVehicleLocation(loc *models.VehicleLocation) error {
	return r.db.Create(loc).Error
}

func (r *vehicleRepo) GetLastLocation(vehicleID string) (*models.VehicleLocation, error) {
	var loc models.VehicleLocation
	if err := r.db.
		Select("vehicle_id", "latitude, longitude, timestamp").
		Where("vehicle_id = ?", vehicleID).
		Order("timestamp DESC").
		First(&loc).Error; err != nil {
		return nil, err
	}
	return &loc, nil
}

func (r *vehicleRepo) GetHistory(vehicleID string, start, end int64) ([]models.VehicleLocation, error) {
	var locs []models.VehicleLocation
	if err := r.db.
		Select("vehicle_id", "latitude, longitude, timestamp").
		Where("vehicle_id = ? AND timestamp BETWEEN ? AND ?", vehicleID, start, end).
		Order("timestamp ASC").
		Find(&locs).Error; err != nil {
		return nil, err
	}
	return locs, nil
}