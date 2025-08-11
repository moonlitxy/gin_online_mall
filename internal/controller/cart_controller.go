package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"gin_online_mall/internal/service"
)

type CartController struct {
	CartService *service.CartService
}

func NewCartController() *CartController {
	return &CartController{
		CartService: &service.CartService{},
	}
}

type AddToCartRequest struct {
	ProductID uint `json:"product_id" binding:"required"`
	Quantity  int  `json:"quantity" binding:"required,min=1"`
}

// @Summary 添加商品到购物车
// @Description 将指定数量的商品添加到用户的购物车。
// @Tags 购物车管理
// @Accept json
// @Produce json
// @Param request body AddToCartRequest true "添加购物车请求"
// @Success 200 {object} controller.Response "商品成功添加到购物车"
// @Failure 400 {object} controller.Response "请求参数错误"
// @Failure 401 {object} map[string]string "用户未认证"
// @Failure 500 {object} controller.Response "服务器内部错误"
// @Security ApiKeyAuth
// @Router /api/v1/cart/items [post]
func (cc *CartController) AddItemToCart(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var req AddToCartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := cc.CartService.AddItemToCart(userID.(uint), req.ProductID, req.Quantity); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Item added to cart successfully"})
}

// @Summary 获取购物车商品列表
// @Description 获取当前用户购物车中的所有商品及其数量。
// @Tags 购物车管理
// @Produce json
// @Success 200 {object} controller.Response{data=[]model.CartItem} "购物车商品列表获取成功"
// @Failure 401 {object} map[string]string "用户未认证"
// @Failure 500 {object} controller.Response "服务器内部错误"
// @Security ApiKeyAuth
// @Router /api/v1/cart/items [get]
func (cc *CartController) GetCartItems(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	cartItems, err := cc.CartService.GetCartItems(userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"cart_items": cartItems})
}

type UpdateCartItemRequest struct {
	Quantity int `json:"quantity" binding:"required,min=0"`
}

// @Summary 更新购物车商品数量
// @Description 更新购物车中指定商品的数量。如果数量为0，则移除该商品。
// @Tags 购物车管理
// @Accept json
// @Produce json
// @Param product_id path int true "商品ID"
// @Param request body UpdateCartItemRequest true "更新购物车商品数量请求"
// @Success 200 {object} controller.Response "购物车商品数量更新成功"
// @Failure 400 {object} controller.Response "请求参数错误"
// @Failure 401 {object} map[string]string "用户未认证"
// @Failure 500 {object} controller.Response "服务器内部错误"
// @Security ApiKeyAuth
// @Router /api/v1/cart/items/{product_id} [put]
func (cc *CartController) UpdateCartItemQuantity(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	productID, err := strconv.ParseUint(c.Param("product_id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product ID"})
		return
	}

	var req UpdateCartItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := cc.CartService.UpdateCartItemQuantity(userID.(uint), uint(productID), req.Quantity); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Cart item quantity updated successfully"})
}

// @Summary 从购物车移除商品
// @Description 从用户的购物车中移除指定商品。
// @Tags 购物车管理
// @Produce json
// @Param product_id path int true "商品ID"
// @Success 200 {object} controller.Response "购物车商品移除成功"
// @Failure 400 {object} controller.Response "请求参数错误"
// @Failure 401 {object} map[string]string "用户未认证"
// @Failure 500 {object} controller.Response "服务器内部错误"
// @Security ApiKeyAuth
// @Router /api/v1/cart/items/{product_id} [delete]
func (cc *CartController) RemoveItemFromCart(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	productID, err := strconv.ParseUint(c.Param("product_id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product ID"})
		return
	}

	if err := cc.CartService.RemoveItemFromCart(userID.(uint), uint(productID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Item removed from cart successfully"})
}

// @Summary 清空购物车
// @Description 清空当前用户购物车中的所有商品。
// @Tags 购物车管理
// @Produce json
// @Success 200 {object} controller.Response "购物车已清空"
// @Failure 401 {object} map[string]string "用户未认证"
// @Failure 500 {object} controller.Response "服务器内部错误"
// @Security ApiKeyAuth
// @Router /api/v1/cart/clear [delete]
func (cc *CartController) ClearCart(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	if err := cc.CartService.ClearCart(userID.(uint)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Cart cleared successfully"})
}
