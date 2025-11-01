package handlers

import (
	"miniProject/configs"
	"os"
	"path/filepath"
	"time"
	"github.com/gofiber/fiber/v2"
)

func UploadFile(c *fiber.Ctx) error {
	file, err := c.FormFile("file")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "file required"})
	}
	os.MkdirAll(configs.UPLOAD_DIR, os.ModePerm)
	filename := time.Now().Format("20060102150405") + "_" + filepath.Base(file.Filename)
	path := filepath.Join(configs.UPLOAD_DIR, filename)
	if err := c.SaveFile(file, path); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"url": path})
}
