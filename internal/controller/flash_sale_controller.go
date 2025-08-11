package controller

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"gin_online_mall/internal/model"
	"gin_online_mall/internal/service"
)

type FlashSaleController struct {
	FlashSaleService *service.FlashSaleService
}

func NewFlashSaleController() *FlashSaleController {
	return &FlashSaleController{
		FlashSaleService: &service.FlashSaleService{},
	}
}

type CreateFlashSaleRequest struct {
	Name          string    `json:"name" binding:"required"`
	ProductID     uint      `json:"product_id" binding:"required"`
	OriginalPrice float64   `json:"original_price" binding:"required,gt=0"`
	SalePrice     float64   `json:"sale_price" binding:"required,gt=0"`
	Stock         int       `json:"stock" binding:"required,gt=0"`
	StartTime     time.Time `json:"start_time" binding:"required"`
	EndTime       time.Time `json:"end_time" binding:"required"`
}

// @Summary 创建秒杀活动
// @Description 创建一个新的秒杀活动。
// @Tags 秒杀管理
// @Accept json
// @Produce json
// @Param flashSale body controller.CreateFlashSaleRequest true "秒杀活动信息"
// @Success 201 {object} controller.Response{data=model.FlashSale} "秒杀活动创建成功"
// @Failure 400 {object} controller.Response{} "请求参数错误"
// @Failure 500 {object} controller.Response{} "服务器内部错误"
// @Security ApiKeyAuth
// @Router /api/v1/flash-sales [post]
func (fsc *FlashSaleController) CreateFlashSale(c *gin.Context) {
	var req CreateFlashSaleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	flashSale := model.FlashSale{
		Name:          req.Name,
		ProductID:     req.ProductID,
		OriginalPrice: req.OriginalPrice,
		SalePrice:     req.SalePrice,
		Stock:         req.Stock,
		StartTime:     req.StartTime,
		EndTime:       req.EndTime,
		IsActive:      true,
	}

	if err := fsc.FlashSaleService.CreateFlashSale(&flashSale); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Flash sale created successfully", "flash_sale": flashSale})
}

// @Summary 获取秒杀活动详情
// @Description 根据秒杀活动ID获取单个秒杀活动详情。
// @Tags 秒杀管理
// @Produce json
// @Param id path int true "秒杀活动ID"
// @Success 200 {object} controller.Response{data=model.FlashSale} "成功获取秒杀活动"
// @Failure 400 {object} controller.Response{} "无效的秒杀活动ID"
// @Failure 404 {object} controller.Response{} "秒杀活动未找到"
// @Security ApiKeyAuth
// @Router /api/v1/flash-sales/{id} [get]
func (fsc *FlashSaleController) GetFlashSale(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid flash sale ID"})
		return
	}

	flashSale, err := fsc.FlashSaleService.GetFlashSaleByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"flash_sale": flashSale})
}

// @Summary 获取所有活跃秒杀活动
// @Description 获取所有当前活跃的秒杀活动列表。
// @Tags 秒杀管理
// @Produce json
// @Success 200 {object} controller.Response{data=[]model.FlashSale} "成功获取活跃秒杀活动列表"
// @Failure 500 {object} controller.Response{} "服务器内部错误"
// @Security ApiKeyAuth
// @Router /api/v1/flash-sales [get]
func (fsc *FlashSaleController) GetAllActiveFlashSales(c *gin.Context) {
	flashSales, err := fsc.FlashSaleService.GetAllActiveFlashSales()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"flash_sales": flashSales})
}

type ParticipateFlashSaleRequest struct {
	FlashSaleID uint `json:"flash_sale_id" binding:"required"`
	Quantity    int  `json:"quantity" binding:"required,gt=0"`
}

// @Summary 参与秒杀活动
// @Description 用户参与指定的秒杀活动。
// @Tags 秒杀管理
// @Accept json
// @Produce json
// @Param participation body controller.ParticipateFlashSaleRequest true "参与秒杀请求"
// @Success 200 {object} controller.Response{} "成功参与秒杀活动并创建订单"
// @Failure 401 {object} controller.Response{} "用户未认证"
// // @Failure 400 {object} controller.Response{} "请求参数错误"
// @Failure 500 {object} controller.Response{} "服务器内部错误"
// @Security ApiKeyAuth
// @Router /api/v1/flash-sales/participate [post]
func (fsc *FlashSaleController) ParticipateInFlashSale(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var req ParticipateFlashSaleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := fsc.FlashSaleService.ParticipateInFlashSale(userID.(uint), req.FlashSaleID, req.Quantity); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Successfully participated in flash sale and order created"})
}
