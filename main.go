package main

import (
	"log"

	"fieldops-api/db"
	"fieldops-api/handlers"

	"github.com/gofiber/fiber/v2"
)

func main() {
	if err := db.Connect(); err != nil {
		log.Fatal(err)
	}

	app := fiber.New()

	app.Post("/auth/login", handlers.Login)
	app.Get("/inspections/search", handlers.SearchInspections)
	app.Post("/compliance/certificate/fetch", handlers.FetchCertificate)
	app.Post("/compliance/verify", handlers.VerifyCertification)
	app.Post("/compliance/import-zip", handlers.ImportComplianceZip)
	app.Get("/projects/:projectID/photos/:filename", handlers.ServeProgressPhoto)
	app.Post("/bookings/equipment", handlers.CreateEquipmentBooking)
	app.Get("/projects/:projectID/budget/summary", handlers.GetBudgetSummary)
	app.Get("/budget/export", handlers.ExportBudgetCSV)
	app.Post("/audit/log-action", handlers.LogAction)

	log.Fatal(app.Listen(":8080"))
}
