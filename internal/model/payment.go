package model

import (
	"time"

	"gorm.io/gorm"
)

type Payment struct {
	ID            uint           `gorm:"primarykey" json:"id"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
	OrderID       uint           `gorm:"not null;uniqueIndex" json:"order_id"`
	Amount        float64        `gorm:"not null" json:"amount"`
	PaymentMethod string         `gorm:"not null" json:"payment_method"` // e.g., "Alipay", "WeChatPay", "CreditCard"
	TransactionID string         `gorm:"not null;uniqueIndex:idx_payments_transaction_id,length:255" json:"transaction_id"`
	Status        string         `gorm:"not null" json:"status"` // e.g., "pending", "completed", "failed", "refunded"
	PaidAt        *time.Time     `json:"paid_at"`

	Order Order `gorm:"foreignKey:OrderID"`
}
