package api

import (
	"github.com/gofiber/fiber/v2"
	"tj-vehicle-service/internal/config"
	"tj-vehicle-service/internal/logger"
	"tj-vehicle-service/internal/api/routes"
	"tj-vehicle-service/internal/app"
)

func NewServer(cfg *config.Config, log logger.Logger, container *app.Container) *fiber.App {
	app := fiber.New()

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	// Register all routes
	routes.RegisterAll(app, container)

	return app
}