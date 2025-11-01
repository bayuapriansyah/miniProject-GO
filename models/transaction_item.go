package models

import (
	"time"

	"gorm.io/gorm"
)

type TransactionItem struct {
	ID            uint `gorm:"primaryKey" json:"id"`
	TransactionID uint `json:"transaction_id"`
	ProductID     uint `json:"product_id"`
	Quantity      int  `json:"quantity"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
}
