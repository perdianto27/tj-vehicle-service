package handlers

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	controller "tj-vehicle-service/internal/controllers"
)

type VehicleHandler struct {
	Controller *controller.VehicleController
}

func NewVehicleHandler(ctrl *controller.VehicleController) *VehicleHandler {
	return &VehicleHandler{Controller: ctrl}
}

func (h *VehicleHandler) GetLastLocation(c *fiber.Ctx) error {
	vehicleID := c.Params("vehicle_id")
	loc, err := h.Controller.GetLastLocation(vehicleID)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "vehicle not found"})
	}
	return c.JSON(loc)
}

func (h *VehicleHandler) GetHistory(c *fiber.Ctx) error {
	vehicleID := c.Params("vehicle_id")
	startStr := c.Query("start")
	endStr := c.Query("end")

	start, err := strconv.ParseInt(startStr, 10, 64)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid start timestamp"})
	}
	end, err := strconv.ParseInt(endStr, 10, 64)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid end timestamp"})
	}

	locs, err := h.Controller.GetHistory(vehicleID, start, end)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "vehicle not found"})
	}

	return c.JSON(locs)
}