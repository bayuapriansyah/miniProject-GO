package handlers

import (
    "miniProject/database"
    "miniProject/models"
    "github.com/gofiber/fiber/v2"
)

func ListCategories(c *fiber.Ctx) error {
    var categories []models.Category
    if err := database.DB.Find(&categories).Error; err != nil {
        return c.Status(500).JSON(models.Response{
            Status: false,
            Message: "Failed to get categories",
            Errors: err.Error(),
            Data: nil,
        })
    }
    
    return c.JSON(models.Response{
        Status: true,
        Message: "Succeed to GET data",
        Errors: nil,
        Data: categories,
    })
}

func GetCategory(c *fiber.Ctx) error {
    id := c.Params("id")
    var category models.Category
    
    if err := database.DB.First(&category, id).Error; err != nil {
        return c.Status(404).JSON(models.Response{
            Status: false,
            Message: "Category not found",
            Errors: err.Error(),
            Data: nil,
        })
    }
    
    return c.JSON(models.Response{
        Status: true,
        Message: "Succeed to GET data",
        Errors: nil,
        Data: category,
    })
}

func CreateCategory(c *fiber.Ctx) error {
    category := new(models.Category)
    if err := c.BodyParser(category); err != nil {
        return c.Status(400).JSON(models.Response{
            Status: false,
            Message: "Failed to parse request",
            Errors: err.Error(),
            Data: nil,
        })
    }

    if err := database.DB.Create(category).Error; err != nil {
        return c.Status(500).JSON(models.Response{
            Status: false,
            Message: "Failed to create category",
            Errors: err.Error(),
            Data: nil,
        })
    }

    return c.Status(201).JSON(models.Response{
        Status: true,
        Message: "Succeed to CREATE data",
        Errors: nil,
        Data: category,
    })
}

func UpdateCategory(c *fiber.Ctx) error {
    id := c.Params("id")
    
    var category models.Category
    if err := database.DB.First(&category, id).Error; err != nil {
        return c.Status(404).JSON(models.Response{
            Status: false,
            Message: "Category not found",
            Errors: err.Error(),
            Data: nil,
        })
    }

    if err := c.BodyParser(&category); err != nil {
        return c.Status(400).JSON(models.Response{
            Status: false,
            Message: "Failed to parse request",
            Errors: err.Error(),
            Data: nil,
        })
    }

    if err := database.DB.Save(&category).Error; err != nil {
        return c.Status(500).JSON(models.Response{
            Status: false,
            Message: "Failed to update category",
            Errors: err.Error(),
            Data: nil,
        })
    }

    return c.JSON(models.Response{
        Status: true,
        Message: "Succeed to UPDATE data",
        Errors: nil,
        Data: category,
    })
}

func DeleteCategory(c *fiber.Ctx) error {
    id := c.Params("id")

    var category models.Category
    if err := database.DB.First(&category, id).Error; err != nil {
        return c.Status(404).JSON(models.Response{
            Status: false,
            Message: "Category not found",
            Errors: err.Error(),
            Data: nil,
        })
    }

    if err := database.DB.Delete(&category).Error; err != nil {
        return c.Status(500).JSON(models.Response{
            Status: false,
            Message: "Failed to delete category",
            Errors: err.Error(),
            Data: nil,
        })
    }

    return c.JSON(models.Response{
        Status: true,
        Message: "Succeed to DELETE data",
        Errors: nil,
        Data: nil,
    })
}
