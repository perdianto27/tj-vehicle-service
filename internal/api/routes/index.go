package routes

import (
    "github.com/gofiber/fiber/v2"
    "tj-vehicle-service/internal/app"
)

func RegisterAll(app *fiber.App, c *app.Container) {
    RegisterVehicleRoutes(app, c.VehicleController)
}