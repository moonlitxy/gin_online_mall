package service

import (
	"errors"
	"fmt"

	"gin_online_mall/internal/model"
	"gin_online_mall/pkg/database"

	gorm "gorm.io/gorm"
)

type OrderService struct{}

func (s *OrderService) CreateOrder(userID uint) (*model.Order, error) {
	// Start a transaction
	tx := database.DB.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}

	// Get cart items for the user
	var cartItems []model.CartItem
	result := tx.Preload("Product").Where("user_id = ?", userID).Find(&cartItems)
	if result.Error != nil {
		tx.Rollback()
		return nil, result.Error
	}

	if len(cartItems) == 0 {
		tx.Rollback()
		return nil, errors.New("cart is empty")
	}

	// Calculate total amount and create order items
	var totalAmount float64
	var orderItems []model.OrderItem
	for _, item := range cartItems {
		if item.ProductID == 0 {
			tx.Rollback()
			return nil, fmt.Errorf("product with ID %d not found for cart item", item.ProductID)
		}
		// Check product stock
		if item.Product.Stock < item.Quantity {
			tx.Rollback()
			return nil, fmt.Errorf("not enough stock for product %s (ID: %d)", item.Product.Name, item.ProductID)
		}

		orderItem := model.OrderItem{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			Price:     item.Product.Price, // Use current product price
		}
		orderItems = append(orderItems, orderItem)
		totalAmount += float64(item.Quantity) * item.Product.Price

		// Decrease product stock
		item.Product.Stock -= item.Quantity
		updateProductResult := tx.Save(&item.Product)
		if updateProductResult.Error != nil {
			tx.Rollback()
			return nil, updateProductResult.Error
		}
	}

	// Create the order
	order := model.Order{
		UserID:      userID,
		TotalAmount: totalAmount,
		Status:      "pending", // Initial status
		OrderItems:  orderItems,
	}
	createOrderResult := tx.Create(&order)
	if createOrderResult.Error != nil {
		tx.Rollback()
		return nil, createOrderResult.Error
	}

	// Clear the cart
	clearCartResult := tx.Where("user_id = ?", userID).Delete(&model.CartItem{})
	if clearCartResult.Error != nil {
		tx.Rollback()
		return nil, clearCartResult.Error
	}

	// Commit the transaction
	tx.Commit()
	return &order, nil
}

func (s *OrderService) GetOrderByID(orderID uint) (*model.Order, error) {
	var order model.Order
	result := database.DB.Preload("OrderItems.Product").Where("id = ?", orderID).First(&order)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, errors.New("order not found")
		}
		return nil, result.Error
	}
	return &order, nil
}

func (s *OrderService) GetUserOrders(userID uint) ([]model.Order, error) {
	var orders []model.Order
	result := database.DB.Preload("OrderItems.Product").Where("user_id = ?", userID).Find(&orders)
	return orders, result.Error
}

func (s *OrderService) UpdateOrderStatus(orderID uint, status string) error {
	var order model.Order
	result := database.DB.First(&order, orderID)
	if result.Error != nil {
		return result.Error
	}

	order.Status = status
	updateResult := database.DB.Save(&order)
	return updateResult.Error
}
