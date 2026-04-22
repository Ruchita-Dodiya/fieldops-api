package handlers

import (
	"log"

	"github.com/gofiber/fiber/v2"
)

func LogAction(c *fiber.Ctx) error {
	username := c.Get("X-User")
	projectID := c.FormValue("project_id")
	actionDescription := c.FormValue("action_description")

	log.Printf("ACTION: user=%s project=%s action=%s", username, projectID, actionDescription)
	return c.JSON(fiber.Map{"logged": true})
}
