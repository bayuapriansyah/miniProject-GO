package handlers

import (
    "miniProject/database"
    "miniProject/models"
    "github.com/gofiber/fiber/v2"
)

func CreateTransaction(c *fiber.Ctx) error {
    user := c.Locals("user").(*models.User)
    input := new(struct {
        ShopID uint `json:"shop_id"`
        Items  []struct {
            ProductID uint `json:"product_id"`
            Quantity  int  `json:"quantity"`
        } `json:"items"`
    })
    
    if err := c.BodyParser(input); err != nil {
        return c.Status(400).JSON(fiber.Map{"error": err.Error()})
    }

    // Create transaction
    tx := models.Transaction{
        UserID: user.ID,
        ShopID: input.ShopID,
    }

    if err := database.DB.Create(&tx).Error; err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }

    // Create transaction items
    for _, item := range input.Items {
        txItem := models.TransactionItem{
            TransactionID: tx.ID,
            ProductID:    item.ProductID,
            Quantity:     item.Quantity,
        }
        if err := database.DB.Create(&txItem).Error; err != nil {
            return c.Status(500).JSON(fiber.Map{"error": err.Error()})
        }
    }

    return c.Status(201).JSON(tx)
}

func GetTransaction(c *fiber.Ctx) error {
    id := c.Params("id")
    user := c.Locals("user").(*models.User)

    var transaction models.Transaction
    if err := database.DB.First(&transaction, id).Error; err != nil {
        return c.Status(404).JSON(fiber.Map{"error": "Transaction not found"})
    }

    // Verify ownership
    if transaction.UserID != user.ID {
        return c.Status(403).JSON(fiber.Map{"error": "Unauthorized"})
    }

    // Load items
    var items []models.TransactionItem
    if err := database.DB.Where("transaction_id = ?", transaction.ID).Find(&items).Error; err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }

    return c.JSON(fiber.Map{
        "transaction": transaction,
        "items":      items,
    })
}

func ListTransactions(c *fiber.Ctx) error {
    user := c.Locals("user").(*models.User)
    var transactions []models.Transaction
    
    if err := database.DB.Where("user_id = ?", user.ID).Find(&transactions).Error; err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }
    
    return c.JSON(transactions)
}
