package model

import (
	"time"
)

type Order struct {
	ID          uint        `json:"id" gorm:"primarykey"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
	DeletedAt   *time.Time  `json:"-" gorm:"index"`
	UserID      uint        `json:"user_id" gorm:"not null"`
	TotalAmount float64     `json:"total_amount" gorm:"type:decimal(10,2);not null"`
	Status      string      `json:"status" gorm:"type:varchar(50);not null;default:'pending'"` // e.g., pending, completed, cancelled
	OrderItems  []OrderItem `json:"order_items" gorm:"foreignKey:OrderID"`
}

type OrderItem struct {
	ID        uint       `json:"id" gorm:"primarykey"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"-" gorm:"index"`
	OrderID   uint       `json:"order_id" gorm:"not null"`
	ProductID uint       `json:"product_id" gorm:"not null"`
	Quantity  int        `json:"quantity" gorm:"not null"`
	Price     float64    `json:"price" gorm:"type:decimal(10,2);not null"` // Price at the time of order
	Product   Product    `json:"product" gorm:"foreignKey:ProductID"`
}
