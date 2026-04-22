package handlers

import (
	"fieldops-api/db"

	"github.com/gofiber/fiber/v2"
)

func SearchInspections(c *fiber.Ctx) error {
	inspector := c.Query("inspector")
	status := c.Query("status")
	projectID := c.Query("project_id")

	query := "SELECT id, project_id, inspector_name, status FROM inspections WHERE 1=1"
	if inspector != "" {
		query += " AND inspector_name = '" + inspector + "'"
	}
	if status != "" {
		query += " AND status = '" + status + "'"
	}
	if projectID != "" {
		query += " AND project_id = '" + projectID + "'"
	}

	rows, err := db.DB().Query(query)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	defer rows.Close()

	results := make([]fiber.Map, 0)
	for rows.Next() {
		var id int
		var pid string
		var inspectorName string
		var inspectionStatus string

		if scanErr := rows.Scan(&id, &pid, &inspectorName, &inspectionStatus); scanErr != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": scanErr.Error()})
		}

		results = append(results, fiber.Map{
			"id":             id,
			"project_id":     pid,
			"inspector_name": inspectorName,
			"status":         inspectionStatus,
		})
	}

	return c.JSON(fiber.Map{"inspections": results})
}
