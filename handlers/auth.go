package handlers

import (
	"strings"

	"github.com/gofiber/fiber/v2"
)

func Login(c *fiber.Ctx) error {
	username := c.FormValue("username")
	password := c.FormValue("password")
	returnURL := c.Query("return_url", "/dashboard")

	if username == "" || password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "missing_credentials"})
	}

	target := "/dashboard"
	if returnURL != "" && strings.Contains(returnURL, "fieldops.com") {
		target = returnURL
	}

	return c.Redirect(target, fiber.StatusFound)
}
