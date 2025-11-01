package handlers

import (
	"miniProject/database"
	"miniProject/models"

	"github.com/gofiber/fiber/v2"
)

func ListAddresses(c *fiber.Ctx) error {
	user := c.Locals("user").(*models.User)
	var addresses []models.Address

	if err := database.DB.Where("user_id = ?", user.ID).Find(&addresses).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(addresses)
}
