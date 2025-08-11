package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"gin_online_mall/internal/service"
)

type PaymentController struct {
	PaymentService *service.PaymentService
}

func NewPaymentController() *PaymentController {
	return &PaymentController{
		PaymentService: &service.PaymentService{},
	}
}

type CreatePaymentRequest struct {
	OrderID       uint    `json:"order_id" binding:"required"`
	Amount        float64 `json:"amount" binding:"required,gt=0"`
	PaymentMethod string  `json:"payment_method" binding:"required"`
}

// CreatePayment godoc
// @Summary 创建支付
// @Description 创建一个新的支付记录
// @Tags Payment
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param payment body controller.CreatePaymentRequest true "支付信息"
// @Success 201 {object} model.Payment "支付创建成功"
// @Failure 400 {object} controller.Response "请求参数错误"
// @Failure 500 {object} controller.Response "内部服务器错误"
// @Router /api/v1/payments [post]
func (pc *PaymentController) CreatePayment(c *gin.Context) {
	var req CreatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	payment, err := pc.PaymentService.CreatePayment(req.OrderID, req.Amount, req.PaymentMethod)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Payment initiated successfully", "payment": payment})
}

type HandlePaymentCallbackRequest struct {
	TransactionID string `json:"transaction_id" binding:"required"`
	Status        string `json:"status" binding:"required,oneof=completed failed"`
}

// HandlePaymentCallback godoc
// @Summary 处理支付回调
// @Description 处理第三方支付平台的回调通知
// @Tags Payment
// @Accept json
// @Produce json
// @Param callback body controller.HandlePaymentCallbackRequest true "支付回调信息"
// @Success 200 {object} controller.Response "支付回调处理成功"
// @Failure 400 {object} controller.Response "请求参数错误"
// @Failure 500 {object} controller.Response "内部服务器错误"
// @Router /api/v1/payments/callback [post]
func (pc *PaymentController) HandlePaymentCallback(c *gin.Context) {
	var req HandlePaymentCallbackRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := pc.PaymentService.HandlePaymentCallback(req.TransactionID, req.Status); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Payment callback handled successfully"})
}

// GetPaymentByOrderID godoc
// @Summary 获取订单支付信息
// @Description 根据订单ID获取支付详情
// @Tags Payment
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param order_id path int true "订单ID"
// @Success 200 {object} model.Payment "成功获取支付信息"
// @Failure 400 {object} controller.Response "请求参数错误"
// @Failure 404 {object} controller.Response "支付信息未找到"
// @Failure 500 {object} controller.Response "内部服务器错误"
// @Router /api/v1/payments/order/{order_id} [get]
func (pc *PaymentController) GetPaymentByOrderID(c *gin.Context) {
	orderID, err := strconv.ParseUint(c.Param("order_id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid order ID"})
		return
	}

	payment, err := pc.PaymentService.GetPaymentByOrderID(uint(orderID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"payment": payment})
}
