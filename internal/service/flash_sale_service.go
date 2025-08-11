package service

import (
	"errors"
	"time"

	"gin_online_mall/internal/model"
	"gin_online_mall/pkg/database"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type FlashSaleService struct{}

func (s *FlashSaleService) CreateFlashSale(flashSale *model.FlashSale) error {
	// Check if product exists
	var product model.Product
	result := database.DB.First(&product, flashSale.ProductID)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return errors.New("product not found")
		}
		return result.Error
	}

	// Check if product is already in an active flash sale
	var existingFlashSale model.FlashSale
	result = database.DB.Where("product_id = ? AND end_time > ? AND is_active = ?", flashSale.ProductID, time.Now(), true).First(&existingFlashSale)
	if result.Error == nil {
		return errors.New("product is already part of an active flash sale")
	}

	// Basic validation for start and end times
	if flashSale.StartTime.After(flashSale.EndTime) {
		return errors.New("start time cannot be after end time")
	}

	return database.DB.Create(flashSale).Error
}

func (s *FlashSaleService) GetFlashSaleByID(id uint) (*model.FlashSale, error) {
	var flashSale model.FlashSale
	result := database.DB.Preload("Product").First(&flashSale, id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &flashSale, nil
}

func (s *FlashSaleService) GetAllActiveFlashSales() ([]model.FlashSale, error) {
	var flashSales []model.FlashSale
	result := database.DB.Where("end_time > ? AND is_active = ?", time.Now(), true).Preload("Product").Find(&flashSales)
	return flashSales, result.Error
}

func (s *FlashSaleService) UpdateFlashSale(flashSale *model.FlashSale) error {
	return database.DB.Save(flashSale).Error
}

func (s *FlashSaleService) DeleteFlashSale(id uint) error {
	return database.DB.Delete(&model.FlashSale{}, id).Error
}

// ParticipateInFlashSale handles the logic for a user attempting to purchase a flash sale item.
// This is a simplified version and would require robust concurrency control in a real system.
// func (s *FlashSaleService) ParticipateInFlashSale(userID, flashSaleID uint, quantity int) error {
// 	return database.DB.Transaction(func(tx *gorm.DB) error {
// 		var flashSale model.FlashSale
// 		// Lock the flash sale record for update
// 			result := tx.Clauses(gorm.Clause{Name: "FOR UPDATE", Expression: gorm.Expr("")}).First(&flashSale, flashSaleID)
// 		if result.Error != nil {
// 			if errors.Is(result.Error, gorm.ErrRecordNotFound) {
// 				return errors.New("flash sale not found")
// 			}
// 			return result.Error
// 		}

// 		// Check if flash sale is active and within time frame
// 		if !flashSale.IsActive || time.Now().Before(flashSale.StartTime) || time.Now().After(flashSale.EndTime) {
// 			return errors.New("flash sale is not active or not within the valid time frame")
// 		}

// 		// Check stock
// 		if flashSale.Stock < quantity {
// 			return errors.New("not enough stock for flash sale item")
// 		}

// 		// Decrease stock
// 		flashSale.Stock -= quantity
// 		if err := tx.Save(&flashSale).Error; err != nil {
// 			return err
// 		}

// 		// Create an order for the flash sale item
// 		order := model.Order{
// 			UserID:      userID,
// 			TotalAmount: flashSale.SalePrice * float64(quantity),
// 			Status:      "pending", // Or directly to "paid" if payment is immediate
// 			OrderItems: []model.OrderItem{
// 				{
// 					ProductID: flashSale.ProductID,
// 					Quantity:  quantity,
// 					Price:     flashSale.SalePrice,
// 				},
// 			},
// 		}
// 		if err := tx.Create(&order).Error; err != nil {
// 			return err
// 		}

// 		// Optionally, you might want to create a payment record here as well

// 		return nil
// 	})
// }

func (s *FlashSaleService) ParticipateInFlashSale(userID, flashSaleID uint, quantity int) error {
	return database.DB.Transaction(func(tx *gorm.DB) error {
		var flashSale model.FlashSale

		// 正确使用 FOR UPDATE 加锁防止并发写冲突
		result := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&flashSale, flashSaleID)
		if result.Error != nil {
			if errors.Is(result.Error, gorm.ErrRecordNotFound) {
				return errors.New("flash sale not found")
			}
			return result.Error
		}

		// 校验活动状态和时间窗口
		now := time.Now()
		if !flashSale.IsActive || now.Before(flashSale.StartTime) || now.After(flashSale.EndTime) {
			return errors.New("flash sale is not active or not within the valid time frame")
		}

		// 判断库存
		if flashSale.Stock < quantity {
			return errors.New("not enough stock for flash sale item")
		}

		// 扣减库存
		flashSale.Stock -= quantity
		if err := tx.Save(&flashSale).Error; err != nil {
			return err
		}

		// 创建订单
		order := model.Order{
			UserID:      userID,
			TotalAmount: flashSale.SalePrice * float64(quantity),
			Status:      "pending",
			OrderItems: []model.OrderItem{
				{
					ProductID: flashSale.ProductID,
					Quantity:  quantity,
					Price:     flashSale.SalePrice,
				},
			},
		}
		if err := tx.Create(&order).Error; err != nil {
			return err
		}

		// 可扩展：异步支付/限时支付/发送消息通知等

		return nil
	})
}
