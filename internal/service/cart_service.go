package service

import (
	"errors"

	"gin_online_mall/internal/model"
	"gin_online_mall/pkg/database"
	gorm "gorm.io/gorm"
)

type CartService struct{}

func (s *CartService) AddItemToCart(userID uint, productID uint, quantity int) error {
	var cartItem model.CartItem
	result := database.DB.Where("user_id = ? AND product_id = ?", userID, productID).First(&cartItem)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			// Item not in cart, create new
			cartItem = model.CartItem{
				UserID:    userID,
				ProductID: productID,
				Quantity:  quantity,
			}
			createResult := database.DB.Create(&cartItem)
			return createResult.Error
		} else {
			return result.Error
		}
	} else {
		// Item already in cart, update quantity
		cartItem.Quantity += quantity
		updateResult := database.DB.Save(&cartItem)
		return updateResult.Error
	}
}

func (s *CartService) GetCartItems(userID uint) ([]model.CartItem, error) {
	var cartItems []model.CartItem
	result := database.DB.Preload("Product").Where("user_id = ?", userID).Find(&cartItems)
	return cartItems, result.Error
}

func (s *CartService) UpdateCartItemQuantity(userID uint, productID uint, quantity int) error {
	var cartItem model.CartItem
	result := database.DB.Where("user_id = ? AND product_id = ?", userID, productID).First(&cartItem)

	if result.Error != nil {
		return errors.New("cart item not found")
	}

	if quantity <= 0 {
		// If quantity is 0 or less, remove item from cart
		deleteResult := database.DB.Delete(&cartItem)
		return deleteResult.Error
	} else {
		cartItem.Quantity = quantity
		updateResult := database.DB.Save(&cartItem)
		return updateResult.Error
	}
}

func (s *CartService) RemoveItemFromCart(userID uint, productID uint) error {
	result := database.DB.Where("user_id = ? AND product_id = ?", userID, productID).Delete(&model.CartItem{})
	return result.Error
}

func (s *CartService) ClearCart(userID uint) error {
	result := database.DB.Where("user_id = ?", userID).Delete(&model.CartItem{})
	return result.Error
}