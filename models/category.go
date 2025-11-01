package models

import (
    "time"
    "gorm.io/gorm"
)

type Category struct {
    ID           uint   `gorm:"primaryKey" json:"id"`
    NamaCategory string `gorm:"uniqueIndex;size:255" json:"nama_category"`
    CreatedAt    time.Time
    UpdatedAt    time.Time
    DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}
