package handlers

import (
	"os"
	"path/filepath"

	"github.com/gofiber/fiber/v2"
)

var photosDir = os.Getenv("PHOTOS_DIR")

func ServeProgressPhoto(c *fiber.Ctx) error {
	projectID := c.Params("projectID")
	filename := c.Params("filename")

	filePath := filepath.Join(photosDir, projectID, filename)
	return c.SendFile(filePath)
}
