package service

import (
	"gin_online_mall/internal/model"
	"gin_online_mall/pkg/database"
)

type RecommendationService struct{}

// GetUserBasedRecommendations provides product recommendations based on user's past interactions.
// This is a simplified example; a real-world collaborative filtering would be more complex.
func (s *RecommendationService) GetUserBasedRecommendations(userID uint, limit int) ([]model.Product, error) {
	var userHistory []model.ProductHistory
	// Get products viewed by the current user
	result := database.DB.Where("user_id = ?", userID).Find(&userHistory)
	if result.Error != nil {
		return nil, result.Error
	}

	var viewedProductIDs []uint
	for _, h := range userHistory {
		viewedProductIDs = append(viewedProductIDs, h.ProductID)
	}

	if len(viewedProductIDs) == 0 {
		// If user has no history, return some popular products or random ones
		var popularProducts []model.Product
		// This is a placeholder for a more sophisticated "popular products" query
		result = database.DB.Limit(limit).Find(&popularProducts)
		return popularProducts, result.Error
	}

	// Find other users who viewed similar products
	var similarUsersHistory []model.ProductHistory
	result = database.DB.Where("product_id IN (?) AND user_id != ?", viewedProductIDs, userID).Find(&similarUsersHistory)
	if result.Error != nil {
		return nil, result.Error
	}

	// Collect product IDs viewed by similar users but not by the current user
	recommendedProductIDs := make(map[uint]struct{})
	for _, h := range similarUsersHistory {
		found := false
		for _, viewedID := range viewedProductIDs {
			if h.ProductID == viewedID {
				found = true
				break
			}
		}
		if !found {
			recommendedProductIDs[h.ProductID] = struct{}{}
		}
	}

	var finalRecommendedProductIDs []uint
	for id := range recommendedProductIDs {
		finalRecommendedProductIDs = append(finalRecommendedProductIDs, id)
	}

	var recommendations []model.Product
	if len(finalRecommendedProductIDs) > 0 {
		result = database.DB.Where("id IN (?) AND stock > 0", finalRecommendedProductIDs).Limit(limit).Find(&recommendations)
		return recommendations, result.Error
	}

	// Fallback if no specific recommendations found
	var fallbackProducts []model.Product
	result = database.DB.Limit(limit).Find(&fallbackProducts)
	return fallbackProducts, result.Error
}

// GetItemBasedRecommendations provides product recommendations based on product similarity.
// This is a simplified example; a real-world item-based collaborative filtering would be more complex.
func (s *RecommendationService) GetItemBasedRecommendations(productID uint, limit int) ([]model.Product, error) {
	// Find users who viewed the given product
	var productViewers []model.ProductHistory
	result := database.DB.Where("product_id = ?", productID).Find(&productViewers)
	if result.Error != nil {
		return nil, result.Error
	}

	var viewerIDs []uint
	for _, pv := range productViewers {
		viewerIDs = append(viewerIDs, pv.UserID)
	}

	if len(viewerIDs) == 0 {
		// If no one viewed this product, return some popular products or random ones
		var popularProducts []model.Product
		result = database.DB.Limit(limit).Find(&popularProducts)
		return popularProducts, result.Error
	}

	// Find other products viewed by these users
	var otherProductsViewed []model.ProductHistory
	result = database.DB.Where("user_id IN (?) AND product_id != ?", viewerIDs, productID).Find(&otherProductsViewed)
	if result.Error != nil {
		return nil, result.Error
	}

	recommendedProductIDs := make(map[uint]struct{})
	for _, opv := range otherProductsViewed {
		recommendedProductIDs[opv.ProductID] = struct{}{}
	}

	var finalRecommendedProductIDs []uint
	for id := range recommendedProductIDs {
		finalRecommendedProductIDs = append(finalRecommendedProductIDs, id)
	}

	var recommendations []model.Product
	if len(finalRecommendedProductIDs) > 0 {
		result = database.DB.Where("id IN (?) AND stock > 0", finalRecommendedProductIDs).Limit(limit).Find(&recommendations)
		return recommendations, result.Error
	}

	// Fallback if no specific recommendations found
	var fallbackProducts []model.Product
	result = database.DB.Limit(limit).Find(&fallbackProducts)
	return fallbackProducts, result.Error
}