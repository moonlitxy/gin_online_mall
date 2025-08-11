package model

import (
	"time"

	"gorm.io/gorm"
)

type FlashSale struct {
	ID            uint `gorm:"primarykey"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
	Name          string         `gorm:"not null" json:"name"`
	ProductID     uint           `gorm:"not null;uniqueIndex" json:"product_id"` // Each product can only be in one flash sale at a time
	OriginalPrice float64        `gorm:"not null" json:"original_price"`
	SalePrice     float64        `gorm:"not null" json:"sale_price"`
	Stock         int            `gorm:"not null" json:"stock"` // Stock specifically for the flash sale
	StartTime     time.Time      `gorm:"not null" json:"start_time"`
	EndTime       time.Time      `gorm:"not null" json:"end_time"`
	IsActive      bool           `gorm:"default:true" json:"is_active"`

	Product Product `gorm:"foreignKey:ProductID"`
}
