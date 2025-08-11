package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"gin_online_mall/internal/service"
)

type RecommendationController struct {
	RecommendationService *service.RecommendationService
}

func NewRecommendationController() *RecommendationController {
	return &RecommendationController{
		RecommendationService: &service.RecommendationService{},
	}
}

func (rc *RecommendationController) GetUserRecommendations(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	limitStr := c.DefaultQuery("limit", "10")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 10 // Default limit
	}

	recommendations, err := rc.RecommendationService.GetUserBasedRecommendations(userID.(uint), limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"recommendations": recommendations})
}

func (rc *RecommendationController) GetItemRecommendations(c *gin.Context) {
	productID, err := strconv.ParseUint(c.Param("product_id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product ID"})
		return
	}

	limitStr := c.DefaultQuery("limit", "10")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 10 // Default limit
	}

	recommendations, err := rc.RecommendationService.GetItemBasedRecommendations(uint(productID), limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"recommendations": recommendations})
}