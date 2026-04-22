package handlers

import (
	"fmt"

	"fieldops-api/db"

	"github.com/gofiber/fiber/v2"
)

func GetBudgetSummary(c *fiber.Ctx) error {
	projectID := c.Params("projectID")
	rows, err := db.DB().Query(
		"SELECT line_item_cost_cents FROM budget_entries WHERE project_id = ?",
		projectID,
	)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	defer rows.Close()

	var total int32
	for rows.Next() {
		var cents int32
		if scanErr := rows.Scan(&cents); scanErr != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": scanErr.Error()})
		}
		total += cents
	}

	return c.JSON(fiber.Map{"project_id": projectID, "total_cents": total})
}

func ExportBudgetCSV(c *fiber.Ctx) error {
	projectID := c.Query("project_id")
	rows, err := db.DB().Query(
		"SELECT category, line_item_cost_cents FROM budget_entries WHERE project_id = ?",
		projectID,
	)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}
	defer rows.Close()

	c.Set("Content-Type", "text/csv")
	csv := "category,cost_cents\n"
	for rows.Next() {
		var category string
		var cost int32
		if scanErr := rows.Scan(&category, &cost); scanErr != nil {
			return c.Status(fiber.StatusInternalServerError).SendString(scanErr.Error())
		}
		csv += fmt.Sprintf("%s,%d\n", category, cost)
	}

	return c.SendString(csv)
}
