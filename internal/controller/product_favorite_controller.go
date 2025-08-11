package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"gin_online_mall/internal/service"
)

type ProductFavoriteController struct {
	ProductFavoriteService *service.ProductFavoriteService
}

func NewProductFavoriteController() *ProductFavoriteController {
	return &ProductFavoriteController{
		ProductFavoriteService: &service.ProductFavoriteService{},
	}
}

// AddToFavorites godoc
// @Summary 添加商品到收藏夹
// @Description 将指定商品添加到当前用户的收藏夹
// @Tags ProductFavorite
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param product_id path int true "商品ID"
// @Success 200 {object} controller.Response "商品成功添加到收藏夹"
// @Failure 400 {object} controller.Response "请求参数错误"
// @Failure 401 {object} controller.Response "未授权"
// @Failure 500 {object} controller.Response "内部服务器错误"
// @Router /api/v1/user/favorites/{product_id} [post]
func (pfc *ProductFavoriteController) AddToFavorites(c *gin.Context) {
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

	if err := pfc.ProductFavoriteService.AddToFavorites(userID.(uint), uint(productID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Product added to favorites successfully"})
}

// RemoveFromFavorites godoc
// @Summary 从收藏夹移除商品
// @Description 从当前用户的收藏夹中移除指定商品
// @Tags ProductFavorite
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param product_id path int true "商品ID"
// @Success 200 {object} controller.Response "商品成功从收藏夹移除"
// @Failure 400 {object} controller.Response "请求参数错误"
// @Failure 401 {object} controller.Response "未授权"
// @Failure 500 {object} controller.Response "内部服务器错误"
// @Router /api/v1/user/favorites/{product_id} [delete]
func (pfc *ProductFavoriteController) RemoveFromFavorites(c *gin.Context) {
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

	if err := pfc.ProductFavoriteService.RemoveFromFavorites(userID.(uint), uint(productID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Product removed from favorites successfully"})
}

// GetUserFavorites godoc
// @Summary 获取用户收藏夹
// @Description 获取当前用户收藏夹中的所有商品
// @Tags ProductFavorite
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {array} model.ProductFavorite "成功获取用户收藏夹列表"
// @Failure 401 {object} controller.Response "未授权"
// @Failure 500 {object} controller.Response "内部服务器错误"
// @Router /api/v1/user/favorites [get]
func (pfc *ProductFavoriteController) GetUserFavorites(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	favorites, err := pfc.ProductFavoriteService.GetUserFavorites(userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"favorites": favorites})
}
