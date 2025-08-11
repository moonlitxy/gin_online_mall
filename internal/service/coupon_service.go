package service

import (
	"errors"
	"time"

	"gin_online_mall/internal/model"
	"gin_online_mall/pkg/database"
	gorm "gorm.io/gorm"
)

type CouponService struct{}

func (s *CouponService) CreateCoupon(coupon *model.Coupon) error {
	result := database.DB.Create(coupon)
	return result.Error
}

func (s *CouponService) GetCouponByID(id uint) (*model.Coupon, error) {
	var coupon model.Coupon
	result := database.DB.First(&coupon, id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, errors.New("coupon not found")
		}
		return nil, result.Error
	}
	return &coupon, nil
}

func (s *CouponService) GetCouponByCode(code string) (*model.Coupon, error) {
	var coupon model.Coupon
	result := database.DB.Where("code = ?", code).First(&coupon)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, errors.New("coupon not found")
		}
		return nil, result.Error
	}
	return &coupon, nil
}

func (s *CouponService) UpdateCoupon(coupon *model.Coupon) error {
	result := database.DB.Save(coupon)
	return result.Error
}

func (s *CouponService) DeleteCoupon(id uint) error {
	result := database.DB.Delete(&model.Coupon{}, id)
	return result.Error
}

func (s *CouponService) GetAllCoupons() ([]model.Coupon, error) {
	var coupons []model.Coupon
	result := database.DB.Find(&coupons)
	return coupons, result.Error
}

// Distribute coupon to a user
func (s *CouponService) DistributeCouponToUser(userID uint, couponID uint) error {
	var userCoupon model.UserCoupon
	result := database.DB.Where("user_id = ? AND coupon_id = ?", userID, couponID).First(&userCoupon)

	if result.Error == nil {
		return errors.New("coupon already distributed to this user")
	}

	if !errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return result.Error
	}

	userCoupon = model.UserCoupon{
		UserID:   userID,
		CouponID: couponID,
		IsUsed:   false,
	}
	createResult := database.DB.Create(&userCoupon)
	return createResult.Error
}

// Use coupon by a user
func (s *CouponService) UseCoupon(userID uint, couponCode string) (*model.Coupon, error) {
	var coupon model.Coupon
	result := database.DB.Where("code = ? AND is_active = ? AND expires_at > ?", couponCode, true, time.Now()).First(&coupon)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, errors.New("invalid or expired coupon")
		}
		return nil, result.Error
	}

	if coupon.UsedCount >= coupon.UsageLimit {
		return nil, errors.New("coupon usage limit reached")
	}

	var userCoupon model.UserCoupon
	userCouponResult := database.DB.Where("user_id = ? AND coupon_id = ?", userID, coupon.ID).First(&userCoupon)

	if userCouponResult.Error != nil {
		if errors.Is(userCouponResult.Error, gorm.ErrRecordNotFound) {
			return nil, errors.New("coupon not distributed to this user")
		}
		return nil, userCouponResult.Error
	}

	if userCoupon.IsUsed {
		return nil, errors.New("coupon already used by this user")
	}

	// Update coupon usage count and mark user coupon as used
	coupon.UsedCount++
	updateCouponResult := database.DB.Save(&coupon)
	if updateCouponResult.Error != nil {
		return nil, updateCouponResult.Error
	}

	now := time.Now()
	userCoupon.IsUsed = true
	userCoupon.UsedAt = &now
	updateUserCouponResult := database.DB.Save(&userCoupon)
	if updateUserCouponResult.Error != nil {
		return nil, updateUserCouponResult.Error
	}

	return &coupon, nil
}

func (s *CouponService) GetUserCoupons(userID uint) ([]model.UserCoupon, error) {
	var userCoupons []model.UserCoupon
	result := database.DB.Preload("Coupon").Where("user_id = ?", userID).Find(&userCoupons)
	return userCoupons, result.Error
}