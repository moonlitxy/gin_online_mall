package service

import (
	"errors"

	"gin_online_mall/internal/model"
	"gin_online_mall/pkg/database"
	gorm "gorm.io/gorm"
)

type ProductFavoriteService struct{}

func (s *ProductFavoriteService) AddToFavorites(userID, productID uint) error {
	var favorite model.ProductFavorite
	result := database.DB.Where("user_id = ? AND product_id = ?", userID, productID).First(&favorite)

	if result.Error == nil {
		return errors.New("product already in favorites")
	} else if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		favorite = model.ProductFavorite{
			UserID:    userID,
			ProductID: productID,
		}
		return database.DB.Create(&favorite).Error
	} else {
		return result.Error
	}
}

func (s *ProductFavoriteService) RemoveFromFavorites(userID, productID uint) error {
	result := database.DB.Where("user_id = ? AND product_id = ?", userID, productID).Delete(&model.ProductFavorite{})
	return result.Error
}

func (s *ProductFavoriteService) GetUserFavorites(userID uint) ([]model.ProductFavorite, error) {
	var favorites []model.ProductFavorite
	result := database.DB.Where("user_id = ?", userID).Preload("Product").Find(&favorites)
	return favorites, result.Error
}