package database

import (
	"log"
	"miniProject/configs"
	"miniProject/models"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	dsb := configs.DB_DSN
	db, err := gorm.Open(mysql.Open(dsb), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	DB = db

	err = DB.AutoMigrate(&models.User{}, &models.Shop{}, &models.Address{}, &models.Category{}, &models.Product{}, &models.Transaction{}, &models.ProductLog{})
	if err != nil {
		log.Fatal(err)
	}

}
