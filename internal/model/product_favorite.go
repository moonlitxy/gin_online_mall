package model

import (
	"gorm.io/gorm"
)

type ProductFavorite struct {
	gorm.Model
	UserID    uint `gorm:"not null;uniqueIndex:idx_user_product" json:"user_id"`
	ProductID uint `gorm:"not null;uniqueIndex:idx_user_product" json:"product_id"`

	User    User    `gorm:"foreignKey:UserID"`
	Product Product `gorm:"foreignKey:ProductID"`
}
