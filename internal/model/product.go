package model

import (
	"time"
)

// Product represents a product in the online mall.
type Product struct {
	ID          uint `gorm:"primarykey"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time `gorm:"index" json:"-"`
	Name        string     `gorm:"type:varchar(100);not null" json:"name"`
	Description string     `gorm:"type:text" json:"description"`
	Price       float64    `gorm:"type:decimal(10,2);not null" json:"price"`
	Stock       int        `gorm:"type:int;not null" json:"stock"`
	CategoryID  uint       `json:"category_id"`
	Status      int        `gorm:"type:tinyint;default:1" json:"status"` // 1: on sale, 0: off sale
}

// Category represents a product category.
type Category struct {
	ID        uint `gorm:"primarykey"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time `gorm:"index" json:"-"`
	Name      string     `gorm:"type:varchar(50);not null;unique" json:"name"`
}
