package models

import (
	"time"

	"gorm.io/gorm"
)

type Transaction struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	UserID    uint   `json:"user_id"`
	ShopID    uint   `json:"shop_id"`
	Total     int64  `json:"total"`
	Status    string `gorm:"size:50" json:"status"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	Items     []ProductLog   `gorm:"foreignKey:TransactionID" json:"items"`
}
