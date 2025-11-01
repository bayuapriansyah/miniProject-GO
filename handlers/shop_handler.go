package handlers

import (
	"miniProject/database"
	"miniProject/models"

	"github.com/gofiber/fiber/v2"
)

func ListShops(c *fiber.Ctx) error {
	var shops []models.Shop
	if err := database.DB.Find(&shops).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(shops)
}

func GetShop(c *fiber.Ctx) error {
	id := c.Params("id")
	var shop models.Shop
	if err := database.DB.First(&shop, id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Shop not found"})
	}
	return c.JSON(shop)
}

func CreateShop(c *fiber.Ctx) error {
	user := c.Locals("user").(*models.User)
	shop := new(models.Shop)

	if err := c.BodyParser(shop); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	shop.OwnerID = user.ID
	if err := database.DB.Create(shop).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(201).JSON(shop)
}

func UpdateShop(c *fiber.Ctx) error {
	id := c.Params("id")
	user := c.Locals("user").(*models.User)

	var shop models.Shop
	if err := database.DB.First(&shop, id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Shop not found"})
	}

	// Verify ownership
	if shop.OwnerID != user.ID {
		return c.Status(403).JSON(fiber.Map{"error": "Unauthorized"})
	}

	if err := c.BodyParser(&shop); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	database.DB.Save(&shop)
	return c.JSON(shop)
}

func DeleteShop(c *fiber.Ctx) error {
	id := c.Params("id")
	user := c.Locals("user").(*models.User)

	var shop models.Shop
	if err := database.DB.First(&shop, id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Shop not found"})
	}

	// Verify ownership
	if shop.OwnerID != user.ID {
		return c.Status(403).JSON(fiber.Map{"error": "Unauthorized"})
	}

	database.DB.Delete(&shop)
	return c.SendStatus(204)
}

// ListShop is renamed to ListUserShops for clarity
func ListShop(c *fiber.Ctx) error {
	user := c.Locals("user").(*models.User)
	var shops []models.Shop

	if err := database.DB.Where("owner_id = ?", user.ID).Find(&shops).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(shops)
}
