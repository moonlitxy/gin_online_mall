package model

import (
	"time"

	gorm "gorm.io/gorm"
)

type Coupon struct {
	ID         uint `gorm:"primarykey"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
	Code       string         `json:"code" gorm:"type:varchar(50);uniqueIndex;not null"`
	Discount   float64        `json:"discount" gorm:"type:decimal(10,2);not null"`    // Discount amount or percentage
	Type       string         `json:"type" gorm:"type:varchar(20);not null"`          // e.g., "percentage", "fixed_amount"
	MinAmount  float64        `json:"min_amount" gorm:"type:decimal(10,2);default:0"` // Minimum order amount to use coupon
	UsageLimit int            `json:"usage_limit" gorm:"default:1"`                   // How many times this coupon can be used in total
	UsedCount  int            `json:"used_count" gorm:"default:0"`                    // How many times this coupon has been used
	ExpiresAt  time.Time      `json:"expires_at" gorm:"not null"`
	IsActive   bool           `json:"is_active" gorm:"default:true"`
}

type UserCoupon struct {
	ID        uint `gorm:"primarykey"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	UserID    uint           `json:"user_id" gorm:"not null"`
	CouponID  uint           `json:"coupon_id" gorm:"not null"`
	IsUsed    bool           `json:"is_used" gorm:"default:false"`
	UsedAt    *time.Time     `json:"used_at"`
	Coupon    Coupon         `json:"coupon" gorm:"foreignKey:CouponID"`
}
