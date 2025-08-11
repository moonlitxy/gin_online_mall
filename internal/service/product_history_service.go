package service

import (
	"time"

	"gin_online_mall/internal/model"
	"gin_online_mall/pkg/database"
)

type ProductHistoryService struct{}

func (s *ProductHistoryService) AddProductToHistory(userID, productID uint) error {
	var history model.ProductHistory
	// Check if the product is already in the user's history
	result := database.DB.Where("user_id = ? AND product_id = ?", userID, productID).First(&history)

	if result.Error == nil {
		// If exists, update the viewed_at timestamp
		history.ViewedAt = time.Now()
		return database.DB.Save(&history).Error
	} else if result.Error.Error() == "record not found" {
		// If not exists, create a new record
		history = model.ProductHistory{
			UserID:    userID,
			ProductID: productID,
			ViewedAt:  time.Now(),
		}
		return database.DB.Create(&history).Error
	} else {
		return result.Error
	}
}

func (s *ProductHistoryService) GetUserProductHistory(userID uint, limit int) ([]model.ProductHistory, error) {
	var history []model.ProductHistory
	query := database.DB.Where("user_id = ?", userID).Order("viewed_at DESC")
	if limit > 0 {
		query = query.Limit(limit)
	}
	result := query.Preload("Product").Find(&history)
	return history, result.Error
}