package model

import (
	"time"

	"gorm.io/gorm"
)

// DistributedTransaction represents a record for a distributed transaction.
// This model is a placeholder for a more complex distributed transaction management system
// (e.g., based on Saga pattern, TCC, or message queues).
type DistributedTransaction struct {
	gorm.Model
	TransactionID string     `gorm:"uniqueIndex:idx_transaction_id,length:255;not null" json:"transaction_id"`
	Service       string     `gorm:"not null" json:"service"`   // e.g., "order", "payment", "inventory"
	Operation     string     `gorm:"not null" json:"operation"` // e.g., "create_order", "deduct_stock", "process_payment"
	Status        string     `gorm:"not null" json:"status"`    // e.g., "pending", "committed", "rolled_back", "failed"
	Payload       string     `gorm:"type:text" json:"payload"`  // JSON payload of the transaction data
	Retries       int        `gorm:"default:0" json:"retries"`
	LastAttemptAt *time.Time `json:"last_attempt_at"`
	Error         string     `gorm:"type:text" json:"error"`
}
