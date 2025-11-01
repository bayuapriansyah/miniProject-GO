package handlers

import (
	"miniProject/database"
	"miniProject/middlewares"
	"miniProject/models"
	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
)

func Register(c *fiber.Ctx) error {
	input := new(struct{ Name, Email, Phone, Password string })
	if err := c.BodyParser(input); err != nil {
		return c.Status(400).JSON(err.Error())
	}

	// Validasi 
	var exists models.User
	if err := database.DB.Where("email = ? OR phone = ?", input.Email, input.Phone).First(&exists).Error; err == nil {
		return c.Status(400).JSON(fiber.Map{"error": "email atau phone sudah terdaftar"})
	}

	pw, _ := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	user := models.User{Name: input.Name, Email: input.Email, Phone: input.Phone, Password: string(pw)}
	if err := database.DB.Create(&user).Error; err != nil {
		return c.Status(500).JSON(err.Error())
	}

	// Buat toko otomatis
	shop := models.Shop{Name: user.Name + "'s Shop", OwnerID: user.ID}
	database.DB.Create(&shop)

	// Update user shop id
	database.DB.Model(&user).Update("shop_id", shop.ID)

	// Generate token
	token, _ := middlewares.GenerateToken(user.ID, user.Role)
	return c.JSON(fiber.Map{"message": "registered", "token": token, "user": user})
}

func Login(c *fiber.Ctx) error {
	input := new(struct{ EmailOrPhone, Password string })
	if err := c.BodyParser(input); err != nil {
		return c.Status(400).JSON(err.Error())
	}

	var user models.User
	if err := database.DB.Where("email = ? OR phone = ?", input.EmailOrPhone, input.EmailOrPhone).First(&user).Error; err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "user tidak ditemukan"})
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "password salah"})
	}
	token, _ := middlewares.GenerateToken(user.ID, user.Role)
	return c.JSON(fiber.Map{"token": token, "user": user})
}
