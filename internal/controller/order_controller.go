package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"gin_online_mall/internal/service"
)

type OrderController struct {
	OrderService *service.OrderService
}

func NewOrderController() *OrderController {
	return &OrderController{
		OrderService: &service.OrderService{},
	}
}

// @Summary 创建订单
// @Description 创建一个新订单
// @Tags 订单
// @Accept json
// @Produce json
// @Param order body model.Order true "订单信息"
// @Success 200 {object} controller.Response{data=model.Order} "订单创建成功"
// @Failure 400 {object} controller.Response "请求参数错误"
// @Failure 500 {object} controller.Response "服务器内部错误"
// @Security ApiKeyAuth
// @Router /api/v1/orders [post]
func (oc *OrderController) CreateOrder(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	order, err := oc.OrderService.CreateOrder(userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Order created successfully", "order": order})
}

// @Summary 获取订单详情
// @Description 根据订单ID获取订单详情
// @Tags 订单
// @Accept json
// @Produce json
// @Param id path int true "订单ID"
// @Success 200 {object} controller.Response{data=model.Order} "订单详情获取成功"
// @Failure 400 {object} controller.Response "请求参数错误"
// @Failure 404 {object} controller.Response "订单未找到"
// @Failure 500 {object} controller.Response "服务器内部错误"
// @Security ApiKeyAuth
// @Router /api/v1/orders/{id} [get]
func (oc *OrderController) GetOrder(c *gin.Context) {
	orderID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid order ID"})
		return
	}

	order, err := oc.OrderService.GetOrderByID(uint(orderID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// Ensure user can only view their own orders (unless admin)
	if order.UserID != userID.(uint) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"order": order})
}

// @Summary 获取用户所有订单
// @Description 获取当前用户的所有订单列表
// @Tags 订单
// @Accept json
// @Produce json
// @Success 200 {object} controller.Response{data=[]model.Order} "用户订单列表获取成功"
// @Failure 500 {object} controller.Response "服务器内部错误"
// @Security ApiKeyAuth
// @Router /api/v1/user/orders [get]
func (oc *OrderController) GetUserOrders(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	orders, err := oc.OrderService.GetUserOrders(userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"orders": orders})
}

type UpdateOrderStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

// @Summary 更新订单状态
// @Description 更新指定订单的状态
// @Tags 订单
// @Accept json
// @Produce json
// @Param id path int true "订单ID"
// @Param status body UpdateOrderStatusRequest true "订单状态更新请求"
// @Success 200 {object} controller.Response "订单状态更新成功"
// @Failure 400 {object} controller.Response "请求参数错误"
// @Failure 404 {object} controller.Response "订单未找到"
// @Failure 500 {object} controller.Response "服务器内部错误"
// @Security ApiKeyAuth
// @Router /api/v1/orders/{id}/status [put]
func (oc *OrderController) UpdateOrderStatus(c *gin.Context) {
	orderID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid order ID"})
		return
	}

	var req UpdateOrderStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// TODO: Add authorization check for admin users to update order status

	if err := oc.OrderService.UpdateOrderStatus(uint(orderID), req.Status); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Order status updated successfully"})
}
