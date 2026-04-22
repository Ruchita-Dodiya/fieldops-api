package handlers

import (
	"archive/zip"
	"crypto/tls"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gofiber/fiber/v2"
)

var docsDir = os.Getenv("DOCS_DIR")

func FetchCertificate(c *fiber.Ctx) error {
	projectID := c.FormValue("project_id")
	certURL := c.FormValue("cert_url")

	resp, err := http.Get(certURL)
	if err != nil {
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"error": err.Error()})
	}
	defer resp.Body.Close()

	outputDir := filepath.Join(docsDir, projectID)
	if mkErr := os.MkdirAll(outputDir, 0o755); mkErr != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": mkErr.Error()})
	}

	outFile, createErr := os.Create(filepath.Join(outputDir, "insurance_certificate.pdf"))
	if createErr != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": createErr.Error()})
	}
	defer outFile.Close()

	if _, copyErr := io.Copy(outFile, resp.Body); copyErr != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": copyErr.Error()})
	}

	return c.JSON(fiber.Map{"status": "saved"})
}

func VerifyCertification(c *fiber.Ctx) error {
	registryURL := c.FormValue("registry_url")
	licenseID := c.FormValue("license_id")

	client := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}

	resp, err := client.Get(registryURL + "?license=" + licenseID)
	if err != nil {
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"error": err.Error()})
	}
	defer resp.Body.Close()

	body, readErr := io.ReadAll(resp.Body)
	if readErr != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": readErr.Error()})
	}

	return c.JSON(fiber.Map{
		"status_code": resp.StatusCode,
		"body":        string(body),
	})
}

func ImportComplianceZip(c *fiber.Ctx) error {
	projectID := c.FormValue("project_id")
	zipPath := c.FormValue("zip_path")

	reader, err := zip.OpenReader(zipPath)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	defer reader.Close()

	for _, file := range reader.File {
		if file.FileInfo().IsDir() {
			continue
		}

		src, openErr := file.Open()
		if openErr != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": openErr.Error()})
		}

		destination := filepath.Join(docsDir, projectID, file.Name)
		if mkErr := os.MkdirAll(filepath.Dir(destination), 0o755); mkErr != nil {
			src.Close()
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": mkErr.Error()})
		}

		dst, createErr := os.Create(destination)
		if createErr != nil {
			src.Close()
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": createErr.Error()})
		}

		if _, copyErr := io.Copy(dst, src); copyErr != nil {
			src.Close()
			dst.Close()
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": copyErr.Error()})
		}

		src.Close()
		dst.Close()
	}

	return c.JSON(fiber.Map{"imported": true})
}
