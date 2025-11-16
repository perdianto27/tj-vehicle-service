package controllers

import (
	"tj-vehicle-service/internal/models"
	"tj-vehicle-service/internal/repository"
)

type VehicleController struct {
	repo repository.VehicleRepository
}

func NewVehicleController(repo repository.VehicleRepository) *VehicleController {
	return &VehicleController{repo: repo}
}

func (c *VehicleController) GetLastLocation(vehicleID string) (*models.VehicleLocation, error) {
	return c.repo.GetLastLocation(vehicleID)
}

func (c *VehicleController) GetHistory(vehicleID string, start, end int64) ([]models.VehicleLocation, error) {
	return c.repo.GetHistory(vehicleID, start, end)
}