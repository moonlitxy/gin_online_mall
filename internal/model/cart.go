package model

import (
	"time"
)

type CartItem struct {
	ID        uint       `json:"id" gorm:"primarykey"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"-" gorm:"index"`
	UserID    uint       `json:"user_id" gorm:"not null"`
	ProductID uint       `json:"product_id" gorm:"not null"`
	Quantity  int        `json:"quantity" gorm:"not null;default:1"`
	Product   Product    `json:"product" gorm:"foreignKey:ProductID"` // Belongs to Product
}
