package models

import (
    "time"
    "gorm.io/gorm"
)

type Product struct {
    ID          uint   `gorm:"primaryKey" json:"id"`
    UserID      uint   `json:"user_id"`
    ShopID      uint   `json:"shop_id"`
    CategoryID  *uint  `json:"category_id"`
    Name        string `gorm:"size:255" json:"name"`
    Description string `gorm:"type:text" json:"description"`
    Price       int64  `json:"price"`
    Stock       int    `json:"stock"`
    Image       string `json:"image"`
    CreatedAt   time.Time
    UpdatedAt   time.Time
    DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}
