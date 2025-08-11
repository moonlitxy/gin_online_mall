package service

import (
	"errors"
	"fmt"
	"time"

	"gin_online_mall/internal/model"
	"gin_online_mall/pkg/database"
	gorm "gorm.io/gorm"
)

type PaymentService struct{}

// Simulate creating a payment order with a third-party payment gateway
func (s *PaymentService) CreatePayment(orderID uint, amount float64, paymentMethod string) (*model.Payment, error) {
	var order model.Order
	result := database.DB.First(&order, orderID)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, errors.New("order not found")
		}
		return nil, result.Error
	}

	if order.Status != "pending" {
		return nil, errors.New("order is not in pending status")
	}

	// Simulate interaction with a third-party payment gateway
	// In a real application, this would involve API calls to Alipay, WeChat Pay, etc.
	transactionID := fmt.Sprintf("TXN-%d-%d", orderID, time.Now().UnixNano())
	paymentStatus := "pending" // Initial status

	payment := model.Payment{
		OrderID:         orderID,
		Amount:          amount,
		PaymentMethod:   paymentMethod,
		TransactionID:   transactionID,
		Status:          paymentStatus,
		PaidAt:          nil, // Will be set upon successful payment
	}

	if err := database.DB.Create(&payment).Error; err != nil {
		return nil, err
	}

	return &payment, nil
}

// Simulate handling payment callback/notification from a third-party payment gateway
func (s *PaymentService) HandlePaymentCallback(transactionID string, status string) error {
	var payment model.Payment
	result := database.DB.Where("transaction_id = ?", transactionID).First(&payment)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return errors.New("payment not found")
		}
		return result.Error
	}

	if payment.Status == "completed" {
		return errors.New("payment already completed")
	}

	payment.Status = status
	if status == "completed" {
		now := time.Now()
		payment.PaidAt = &now

		// Update order status to paid
		var order model.Order
		result = database.DB.First(&order, payment.OrderID)
		if result.Error != nil {
			return result.Error
		}
		order.Status = "paid"
		if err := database.DB.Save(&order).Error; err != nil {
			return err
		}
	}

	return database.DB.Save(&payment).Error
}

func (s *PaymentService) GetPaymentByOrderID(orderID uint) (*model.Payment, error) {
	var payment model.Payment
	result := database.DB.Where("order_id = ?", orderID).First(&payment)
	if result.Error != nil {
		return nil, result.Error
	}
	return &payment, nil
}