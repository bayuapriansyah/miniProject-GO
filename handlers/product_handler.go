package handlers

import (
    "miniProject/database"
    "miniProject/models"
    "github.com/gofiber/fiber/v2"
)

func CreateProduct(c *fiber.Ctx) error {
    user := c.Locals("user").(*models.User)
    product := new(models.Product)
    
    if err := c.BodyParser(product); err != nil {
        return c.Status(400).JSON(fiber.Map{"error": err.Error()})
    }

    product.UserID = user.ID
    if err := database.DB.Create(product).Error; err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }

    return c.Status(201).JSON(product)
}

func ListProducts(c *fiber.Ctx) error {
    var products []models.Product
    if err := database.DB.Find(&products).Error; err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }
    return c.JSON(products)
}

func GetProduct(c *fiber.Ctx) error {
    id := c.Params("id")
    var product models.Product
    if err := database.DB.First(&product, id).Error; err != nil {
        return c.Status(404).JSON(fiber.Map{"error": "Product not found"})
    }
    return c.JSON(product)
}

func UpdateProduct(c *fiber.Ctx) error {
    id := c.Params("id")
    user := c.Locals("user").(*models.User)
    
    var product models.Product
    if err := database.DB.First(&product, id).Error; err != nil {
        return c.Status(404).JSON(fiber.Map{"error": "Product not found"})
    }

    // Verify ownership
    if product.UserID != user.ID {
        return c.Status(403).JSON(fiber.Map{"error": "Unauthorized"})
    }

    if err := c.BodyParser(&product); err != nil {
        return c.Status(400).JSON(fiber.Map{"error": err.Error()})
    }

    database.DB.Save(&product)
    return c.JSON(product)
}

func DeleteProduct(c *fiber.Ctx) error {
    id := c.Params("id")
    user := c.Locals("user").(*models.User)

    var product models.Product
    if err := database.DB.First(&product, id).Error; err != nil {
        return c.Status(404).JSON(fiber.Map{"error": "Product not found"})
    }

    // Verify ownership
    if product.UserID != user.ID {
        return c.Status(403).JSON(fiber.Map{"error": "Unauthorized"})
    }

    database.DB.Delete(&product)
    return c.SendStatus(204)
}
