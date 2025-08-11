package controller

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"gin_online_mall/internal/model"
	"gin_online_mall/internal/service"
)

type CouponController struct {
	CouponService *service.CouponService
}

func NewCouponController() *CouponController {
	return &CouponController{
		CouponService: &service.CouponService{},
	}
}

type CreateCouponRequest struct {
	Code       string    `json:"code" binding:"required"`
	Discount   float64   `json:"discount" binding:"required,gt=0"`
	Type       string    `json:"type" binding:"required,oneof=percentage fixed_amount"`
	MinAmount  float64   `json:"min_amount"`
	UsageLimit int       `json:"usage_limit"`
	ExpiresAt  time.Time `json:"expires_at" binding:"required"`
}

// @Summary 创建优惠券
// @Description 创建一个新的优惠券。
// @Tags 优惠券管理
// @Accept json
// @Produce json
// @Param coupon body controller.CreateCouponRequest true "优惠券信息"
// @Success 201 {object} controller.Response{data=model.Coupon} "优惠券创建成功"
// @Failure 400 {object} controller.Response{} "请求参数错误"
// @Failure 500 {object} controller.Response{} "服务器内部错误"
// @Security ApiKeyAuth
// @Router /api/v1/coupons [post]
func (cc *CouponController) CreateCoupon(c *gin.Context) {
	var req CreateCouponRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	coupon := model.Coupon{
		Code:       req.Code,
		Discount:   req.Discount,
		Type:       req.Type,
		MinAmount:  req.MinAmount,
		UsageLimit: req.UsageLimit,
		ExpiresAt:  req.ExpiresAt,
		IsActive:   true,
	}

	if err := cc.CouponService.CreateCoupon(&coupon); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Coupon created successfully", "coupon": coupon})
}

// @Summary 获取优惠券详情
// @Description 根据优惠券ID获取单个优惠券详情。
// @Tags 优惠券管理
// @Produce json
// @Param id path int true "优惠券ID"
// @Success 200 {object} controller.Response{data=model.Coupon} "成功获取优惠券"
// @Failure 400 {object} controller.Response{} "无效的优惠券ID"
// @Failure 404 {object} controller.Response{} "优惠券未找到"
// @Security ApiKeyAuth
// @Router /api/v1/coupons/{id} [get]
func (cc *CouponController) GetCoupon(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid coupon ID"})
		return
	}

	coupon, err := cc.CouponService.GetCouponByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"coupon": coupon})
}

// @Summary 获取所有优惠券
// @Description 获取所有优惠券的列表。
// @Tags 优惠券管理
// @Produce json
// @Success 200 {object} controller.Response{data=[]model.Coupon} "成功获取优惠券列表"
// @Failure 500 {object} controller.Response{} "服务器内部错误"
// @Security ApiKeyAuth
// @Router /api/v1/coupons [get]
func (cc *CouponController) GetAllCoupons(c *gin.Context) {
	coupons, err := cc.CouponService.GetAllCoupons()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"coupons": coupons})
}

type DistributeCouponRequest struct {
	CouponID uint `json:"coupon_id" binding:"required"`
}

// @Summary 分发优惠券给用户
// @Description 将指定优惠券分发给当前认证用户。
// @Tags 优惠券管理
// @Accept json
// @Produce json
// @Param coupon body controller.DistributeCouponRequest true "优惠券分发请求"
// @Success 200 {object} controller.Response{} "优惠券分发成功"
// @Failure 401 {object} controller.Response{} "用户未认证"
// @Failure 400 {object} controller.Response{} "请求参数错误"
// @Failure 500 {object} controller.Response{} "服务器内部错误"
// @Security ApiKeyAuth
// @Router /api/v1/coupons/distribute [post]
func (cc *CouponController) DistributeCouponToUser(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var req DistributeCouponRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := cc.CouponService.DistributeCouponToUser(userID.(uint), req.CouponID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Coupon distributed successfully"})
}

type UseCouponRequest struct {
	CouponCode string `json:"coupon_code" binding:"required"`
}

// @Summary 使用优惠券
// @Description 用户使用优惠券。
// @Tags 优惠券管理
// @Accept json
// @Produce json
// @Param coupon body controller.UseCouponRequest true "优惠券使用请求"
// @Success 200 {object} controller.Response{data=model.Coupon} "优惠券使用成功"
// @Failure 401 {object} controller.Response{} "用户未认证"
// @Failure 400 {object} controller.Response{} "请求参数错误"
// @Failure 500 {object} controller.Response{} "服务器内部错误"
// @Security ApiKeyAuth
// @Router /api/v1/coupons/use [post]
func (cc *CouponController) UseCoupon(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var req UseCouponRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	coupon, err := cc.CouponService.UseCoupon(userID.(uint), req.CouponCode)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Coupon used successfully", "coupon": coupon})
}

// @Summary 获取用户优惠券
// @Description 获取当前认证用户的所有优惠券。
// @Tags 优惠券管理
// @Produce json
// @Success 200 {object} controller.Response{data=[]model.UserCoupon} "成功获取用户优惠券列表"
// @Failure 401 {object} controller.Response{} "用户未认证"
// @Failure 500 {object} controller.Response{} "服务器内部错误"
// @Security ApiKeyAuth
// @Router /api/v1/user/coupons [get]
func (cc *CouponController) GetUserCoupons(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	coupons, err := cc.CouponService.GetUserCoupons(userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"user_coupons": coupons})
}
