package service

import (
	"errors"

	"gin_online_mall/internal/model"
	"gin_online_mall/pkg/database"
	gorm "gorm.io/gorm"
)

type OrderReviewService struct{}

func (s *OrderReviewService) CreateOrderReview(review *model.OrderReview) error {
	// Check if the order exists and belongs to the user
	var order model.Order
	result := database.DB.Where("id = ? AND user_id = ?", review.OrderID, review.UserID).First(&order)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return errors.New("order not found or does not belong to user")
		}
		return result.Error
	}

	// Check if the product is part of the order
	var orderItem model.OrderItem
	result = database.DB.Where("order_id = ? AND product_id = ?", review.OrderID, review.ProductID).First(&orderItem)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return errors.New("product not found in this order")
		}
		return result.Error
	}

	// Check if a review for this order and product already exists
	var existingReview model.OrderReview
	result = database.DB.Where("order_id = ? AND product_id = ?", review.OrderID, review.ProductID).First(&existingReview)
	if result.Error == nil {
		return errors.New("this product in this order has already been reviewed")
	}

	return database.DB.Create(review).Error
}

func (s *OrderReviewService) GetOrderReviewByID(id uint) (*model.OrderReview, error) {
	var review model.OrderReview
	result := database.DB.Preload("User").Preload("Product").First(&review, id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &review, nil
}

func (s *OrderReviewService) GetReviewsByProductID(productID uint) ([]model.OrderReview, error) {
	var reviews []model.OrderReview
	result := database.DB.Where("product_id = ?", productID).Preload("User").Find(&reviews)
	return reviews, result.Error
}

func (s *OrderReviewService) GetReviewsByUserID(userID uint) ([]model.OrderReview, error) {
	var reviews []model.OrderReview
	result := database.DB.Where("user_id = ?", userID).Preload("Product").Find(&reviews)
	return reviews, result.Error
}

func (s *OrderReviewService) DeleteOrderReview(id uint) error {
	result := database.DB.Delete(&model.OrderReview{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("order review not found")
	}
	return nil
}