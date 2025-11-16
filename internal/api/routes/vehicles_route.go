package routes

import (
	"github.com/gofiber/fiber/v2"
	"tj-vehicle-service/internal/api/handlers"
	controller "tj-vehicle-service/internal/controllers"
)

func RegisterVehicleRoutes(app *fiber.App, vCtrl *controller.VehicleController) {
	h := handlers.NewVehicleHandler(vCtrl)

	v := app.Group("/vehicles")
	v.Get("/:vehicle_id/location", h.GetLastLocation)
	v.Get("/:vehicle_id/history", h.GetHistory)
}