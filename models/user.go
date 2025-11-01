package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	Name      string `gorm:"size:255" json:"name"`
	Email     string `gorm:"uniqueIndex;size:255" json:"email"`
	Phone     string `gorm:"uniqueIndex;size:50" json:"phone"`
	Password  string `json:"-"`
	Role      string `gorm:"size:50;default:'user'" json:"role"` // user atau admin
	Shop      Shop   `gorm:"constraint:OnDelete:SET NULL" json:"shop"`
	ShopID    *uint  `json:"shop_id"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
