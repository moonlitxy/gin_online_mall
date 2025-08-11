package model

import (
	"time"

	"gorm.io/gorm"
)

type ProductHistory struct {
	gorm.Model
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	ProductID uint      `gorm:"not null;index" json:"product_id"`
	ViewedAt  time.Time `gorm:"not null" json:"viewed_at"`

	User    User    `gorm:"foreignKey:UserID"`
	Product Product `gorm:"foreignKey:ProductID"`
}