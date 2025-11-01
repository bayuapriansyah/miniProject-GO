package models

import (
	"time"

	"gorm.io/gorm"
)

type ProductLog struct {
	ID            uint   `gorm:"primaryKey" json:"id"`
	TransactionID uint   `json:"transaction_id"`
	ProductID     uint   `json:"product_id"`
	Name          string `json:"name"`
	Price         int64  `json:"price"`
	Quantity      int    `json:"quantity"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
}
