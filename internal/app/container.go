package app

import (
	"gorm.io/gorm"

	"tj-vehicle-service/internal/controllers"
	"tj-vehicle-service/internal/repository"
)

type Container struct {
	VehicleController *controllers.VehicleController
}

func NewContainer(db *gorm.DB) *Container {
	vRepo := repository.NewVehicleRepository(db)
	vCtrl := controllers.NewVehicleController(vRepo)

	return &Container{
		VehicleController: vCtrl,
	}
}