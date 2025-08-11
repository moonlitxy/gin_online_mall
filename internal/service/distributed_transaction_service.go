package service

import (
	"errors"
	"time"

	"gin_online_mall/internal/model"
	"gin_online_mall/pkg/database"
	"gin_online_mall/pkg/logger"

	"gorm.io/gorm"
)

type DistributedTransactionService struct{}

// CreateTransactionRecord creates a new distributed transaction record.
func (s *DistributedTransactionService) CreateTransactionRecord(tx *model.DistributedTransaction) error {
	return database.DB.Create(tx).Error
}

// UpdateTransactionStatus updates the status of a distributed transaction.
func (s *DistributedTransactionService) UpdateTransactionStatus(transactionID, status string) error {
	return database.DB.Model(&model.DistributedTransaction{}).Where("transaction_id = ?", transactionID).Update("status", status).Error
}

// GetTransactionRecord retrieves a distributed transaction record by its ID.
func (s *DistributedTransactionService) GetTransactionRecord(transactionID string) (*model.DistributedTransaction, error) {
	var tx model.DistributedTransaction
	result := database.DB.Where("transaction_id = ?", transactionID).First(&tx)
	if result.Error != nil {
		return nil, result.Error
	}
	return &tx, nil
}

// ProcessPendingTransactions is a placeholder for a background worker that processes pending transactions.
// In a real-world scenario, this would involve a more robust mechanism like a message queue or a scheduled job.
func (s *DistributedTransactionService) ProcessPendingTransactions() {
	// This is a simplified example. A real implementation would involve:
	// 1. Fetching pending transactions.
	// 2. Retrying failed operations or compensating committed ones.
	// 3. Handling idempotency.
	// 4. Using a proper distributed locking mechanism if multiple workers are present.

	var pendingTransactions []model.DistributedTransaction
	// Fetch transactions that are pending and have not been attempted recently
	// Or transactions that failed and need retries
	database.DB.Where("status = ? OR (status = ? AND retries < ? AND last_attempt_at < ?)",
		"pending", "failed", 5, time.Now().Add(-5*time.Minute)).Find(&pendingTransactions)

	for _, tx := range pendingTransactions {
		logger.Log.Infof("Processing pending distributed transaction: %s, Operation: %s", tx.TransactionID, tx.Operation)

		// Simulate processing based on operation type
		switch tx.Operation {
		case "create_order":
			// Attempt to commit the order creation or roll back if necessary
			// This would involve calling other services/functions
			if err := s.simulateCommitOrder(tx.TransactionID); err != nil {
				logger.Log.Errorf("Failed to commit order for transaction %s: %v", tx.TransactionID, err)
				s.recordAttempt(tx.ID, err.Error())
			} else {
				s.UpdateTransactionStatus(tx.TransactionID, "committed")
			}
		// Add other operations like "deduct_stock", "process_payment" etc.
		default:
			logger.Log.Warnf("Unknown operation for distributed transaction: %s", tx.Operation)
			s.UpdateTransactionStatus(tx.TransactionID, "failed")
		}
	}
}

func (s *DistributedTransactionService) recordAttempt(id uint, errMsg string) error {
	return database.DB.Model(&model.DistributedTransaction{}).Where("id = ?", id).Updates(map[string]interface{}{
		"retries":         gorm.Expr("retries + ?", 1),
		"last_attempt_at": time.Now(),
		"error":           errMsg,
	}).Error
}

// simulateCommitOrder is a placeholder for actual business logic to commit an order.
// In a real system, this would interact with other microservices or modules.
func (s *DistributedTransactionService) simulateCommitOrder(transactionID string) error {
	// Simulate success or failure
	if transactionID == "fail_this_tx" {
		return errors.New("simulated order commit failure")
	}
	logger.Log.Infof("Simulating successful order commit for transaction: %s", transactionID)
	return nil
}