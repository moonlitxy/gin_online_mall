package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gin_online_mall/internal/metrics"
	"gin_online_mall/internal/service"
	"gin_online_mall/pkg/jwt"
)

type UserController struct {
	UserService *service.UserService
}

type UserResponse struct {
	ID        uint   `json:"id"`
	Username  string `json:"username"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	Avatar    string `json:"avatar"`
	Status    int    `json:"status"`
}

type RegisterRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func NewUserController() *UserController {
	return &UserController{
		UserService: &service.UserService{},
	}
}

// @Summary 用户注册
// @Description 用户通过提供用户名、密码、邮箱和电话进行注册。
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param request body RegisterRequest true "注册请求"
// @Success 200 {object} controller.Response "注册成功"
// @Failure 400 {object} controller.Response "请求参数错误"
// @Failure 500 {object} controller.Response "服务器内部错误"
// @Router /api/v1/register [post]
func (uc *UserController) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := uc.UserService.Register(req.Username, req.Password, req.Email, req.Phone)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"error": err.Error()})
		return
	}

	// 记录用户注册指标
	metrics.RecordUserRegister()

	userResp := UserResponse{
		ID:       user.ID,
		Username: user.Username,
		Email:    user.Email,
		Phone:    user.Phone,
		Avatar:   user.Avatar,
		Status:   user.Status,
	}

	c.JSON(http.StatusOK, gin.H{"message": "Registration successful", "user": userResp})
}

// @Summary 用户登录
// @Description 用户通过提供用户名和密码进行登录，成功后返回 JWT token。
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param request body LoginRequest true "登录请求"
// @Success 200 {object} controller.Response "登录成功，返回token"
// @Failure 400 {object} controller.Response "请求参数错误"
// @Failure 401 {object} controller.Response "认证失败"
// @Failure 500 {object} controller.Response "服务器内部错误"
// @Router /api/v1/login [post]
func (uc *UserController) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{"error": err.Error()})
		return
	}

	user, err := uc.UserService.Login(req.Username, req.Password)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"error": err.Error()})
		return
	}

	token, err := jwt.GenerateToken(user.Username)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Login successful", "token": token})
}
