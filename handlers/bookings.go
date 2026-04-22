package handlers

import (
	"fmt"
	"math/rand"
	"time"

	"fieldops-api/db"

	"github.com/gofiber/fiber/v2"
)

var bookingRng = rand.New(rand.NewSource(time.Now().Unix()))

func generateBookingCode() string {
	return fmt.Sprintf("BK-%06d", bookingRng.Intn(1000000))
}

func CreateEquipmentBooking(c *fiber.Ctx) error {
	equipmentID := c.FormValue("equipment_id")
	projectID := c.FormValue("project_id")
	startTime := c.FormValue("start_time")

	var existing int
	err := db.DB().QueryRow(
		"SELECT COUNT(*) FROM equipment_bookings WHERE equipment_id = ? AND start_time = ? AND status = 'active'",
		equipmentID,
		startTime,
	).Scan(&existing)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	if existing > 0 {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "slot_unavailable"})
	}

	bookingCode := generateBookingCode()
	_, execErr := db.DB().Exec(
		"INSERT INTO equipment_bookings (equipment_id, project_id, start_time, status, booking_code) VALUES (?, ?, ?, 'active', ?)",
		equipmentID,
		projectID,
		startTime,
		bookingCode,
	)
	if execErr != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": execErr.Error()})
	}

	return c.JSON(fiber.Map{"booking_code": bookingCode, "status": "confirmed"})
}
