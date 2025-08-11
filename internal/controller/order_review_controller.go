package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"gin_online_mall/internal/model"
	"gin_online_mall/internal/service"
)

type OrderReviewController struct {
	OrderReviewService *service.OrderReviewService
}

func NewOrderReviewController() *OrderReviewController {
	return &OrderReviewController{
		OrderReviewService: &service.OrderReviewService{},
	}
}

type CreateOrderReviewRequest struct {
	OrderID   uint   `json:"order_id" binding:"required"`
	ProductID uint   `json:"product_id" binding:"required"`
	Rating    int    `json:"rating" binding:"required,min=1,max=5"`
	Comment   string `json:"comment"`
}

// @Summary 创建订单评价
// @Description 为已完成的订单商品创建评价。
// @Tags 订单评价管理
// @Accept json
// @Produce json
// @Param review body controller.CreateOrderReviewRequest true "订单评价信息"
// @Success 201 {object} controller.Response{data=model.OrderReview} "订单评价创建成功"
// @Failure 401 {object} controller.Response{} "用户未认证"
// @Failure 400 {object} controller.Response{} "请求参数错误"
// @Failure 500 {object} controller.Response{} "服务器内部错误"
// @Security ApiKeyAuth
// @Router /api/v1/order-reviews [post]
func (orc *OrderReviewController) CreateOrderReview(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var req CreateOrderReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	review := model.OrderReview{
		OrderID:   req.OrderID,
		UserID:    userID.(uint),
		ProductID: req.ProductID,
		Rating:    req.Rating,
		Comment:   req.Comment,
	}

	if err := orc.OrderReviewService.CreateOrderReview(&review); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Order review created successfully", "review": review})
}

// @Summary 获取订单评价详情
// @Description 根据评价ID获取单个订单评价详情。
// @Tags 订单评价管理
// @Produce json
// @Param id path int true "评价ID"
// @Success 200 {object} controller.Response{data=model.OrderReview} "成功获取订单评价"
// @Failure 400 {object} controller.Response{} "无效的评价ID"
// @Failure 404 {object} controller.Response{} "评价未找到"
// @Security ApiKeyAuth
// @Router /api/v1/order-reviews/{id} [get]
func (orc *OrderReviewController) GetOrderReview(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid review ID"})
		return
	}

	review, err := orc.OrderReviewService.GetOrderReviewByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"review": review})
}

// GetAllOrderReviews godoc
// @Summary 获取所有订单评价
// @Description 获取所有订单评价列表
// @Tags 订单评价管理
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {array} model.OrderReview "成功获取订单评价列表"
// @Failure 500 {object} controller.Response "内部服务器错误"
// @Router /order-reviews [get]
func (orc *OrderReviewController) GetAllOrderReviews(c *gin.Context) {
	// ... existing code ...
}

// GetProductReviews godoc
// @Summary 获取商品的评价
// @Description 根据商品ID获取所有评价
// @Tags OrderReview
// @Accept json
// @Produce json
// @Param product_id path int true "商品ID"
// @Success 200 {array} model.OrderReview "成功获取商品评价列表"
// @Failure 400 {object} controller.Response "请求参数错误"
// @Failure 500 {object} controller.Response "内部服务器错误"
// @Router /products/{product_id}/reviews [get]
func (orc *OrderReviewController) GetProductReviews(c *gin.Context) {
	productID, err := strconv.ParseUint(c.Param("product_id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product ID"})
		return
	}

	reviews, err := orc.OrderReviewService.GetReviewsByProductID(uint(productID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"reviews": reviews})
}

func (orc *OrderReviewController) GetUserReviews(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	reviews, err := orc.OrderReviewService.GetReviewsByUserID(userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"reviews": reviews})
}

// UpdateOrderReview godoc
// @Summary 更新订单评价
// @Description 根据ID更新订单评价
// @Tags OrderReview
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path int true "订单评价ID"
// @Param review body model.OrderReview true "订单评价信息"
// @Success 200 {object} model.OrderReview "成功更新订单评价"
// @Failure 400 {object} controller.Response "请求参数错误"
// @Failure 401 {object} controller.Response "未授权"
// @Failure 404 {object} controller.Response "订单评价未找到"
// @Failure 500 {object} controller.Response "内部服务器错误"
// @Router /order-reviews/{id} [put]
func (orc *OrderReviewController) UpdateOrderReview(c *gin.Context) {
	// ... existing code ...
}

// DeleteOrderReview godoc
// @Summary 删除订单评价
// @Description 根据ID删除订单评价
// @Tags OrderReview
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path int true "订单评价ID"
// @Success 204 "成功删除订单评价"
// @Failure 400 {object} controller.Response "请求参数错误"
// @Failure 401 {object} controller.Response "未授权"
// @Failure 404 {object} controller.Response "订单评价未找到"
// @Failure 500 {object} controller.Response "内部服务器错误"
// @Router /order-reviews/{id} [delete]
func (orc *OrderReviewController) DeleteOrderReview(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid review ID"})
		return
	}

	if err := orc.OrderReviewService.DeleteOrderReview(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}
