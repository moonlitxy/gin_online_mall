package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"gin_online_mall/internal/model"
	"gin_online_mall/internal/service"
)

type ProductController struct {
	ProductService *service.ProductService
}

func NewProductController() *ProductController {
	return &ProductController{
		ProductService: &service.ProductService{},
	}
}

// Product API
// @Summary 创建新产品
// @Description 创建一个新的产品记录。
// @Tags 产品管理
// @Accept json
// @Produce json
// @Param product body model.Product true "产品信息"
// @Success 201 {object} controller.Response{data=model.Product} "产品创建成功"
// @Failure 400 {object} controller.Response "请求参数错误"
// @Failure 500 {object} controller.Response "服务器内部错误"
// @Security ApiKeyAuth
// @Router /api/v1/products [post]
func (pc *ProductController) CreateProduct(c *gin.Context) {
	var product model.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := pc.ProductService.CreateProduct(&product); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Product created successfully", "product": product})
}

// @Summary 获取产品详情
// @Description 根据产品ID获取单个产品详情。
// @Tags 产品管理
// @Produce json
// @Param id path int true "产品ID"
// @Success 200 {object} controller.Response{data=model.Product} "成功获取产品"
// @Failure 400 {object} controller.Response "无效的产品ID"
// @Failure 404 {object} controller.Response "产品未找到"
// @Security ApiKeyAuth
// @Router /api/v1/products/{id} [get]
func (pc *ProductController) GetProduct(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product ID"})
		return
	}

	product, err := pc.ProductService.GetProductByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"product": product})
}

// @Summary 更新产品信息
// @Description 根据产品ID更新产品信息。
// @Tags 产品管理
// @Accept json
// @Produce json
// @Param id path int true "产品ID"
// @Param product body model.Product true "产品信息"
// @Success 200 {object} controller.Response{data=model.Product} "产品更新成功"
// @Failure 400 {object} controller.Response "无效的产品ID或请求参数错误"
// @Failure 500 {object} controller.Response "服务器内部错误"
// @Security ApiKeyAuth
// @Router /api/v1/products/{id} [put]
func (pc *ProductController) UpdateProduct(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product ID"})
		return
	}

	var product model.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	product.ID = uint(id) // Ensure the ID is set for update
	if err := pc.ProductService.UpdateProduct(&product); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Product updated successfully", "product": product})
}

// @Summary 删除产品
// @Description 根据产品ID删除产品。
// @Tags 产品管理
// @Produce json
// @Param id path int true "产品ID"
// @Success 200 {object} controller.Response "产品删除成功"
// @Failure 400 {object} controller.Response "无效的产品ID"
// @Failure 500 {object} controller.Response "服务器内部错误"
// @Security ApiKeyAuth
// @Router /api/v1/products/{id} [delete]
func (pc *ProductController) DeleteProduct(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product ID"})
		return
	}

	if err := pc.ProductService.DeleteProduct(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Product deleted successfully"})
}

// @Summary 获取所有产品
// @Description 获取所有产品的列表。
// @Tags 产品管理
// @Produce json
// @Success 200 {object} controller.Response{data=[]model.Product} "成功获取产品列表"
// @Failure 500 {object} controller.Response "服务器内部错误"
// @Security ApiKeyAuth
// @Router /api/v1/products [get]
func (pc *ProductController) GetAllProducts(c *gin.Context) {
	products, err := pc.ProductService.GetAllProducts()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"products": products})
}

// Category API
// @Summary 创建新分类
// @Description 创建一个新的产品分类。
// @Tags 分类管理
// @Accept json
// @Produce json
// @Param category body model.Category true "分类信息"
// @Success 201 {object} controller.Response{data=model.Category} "分类创建成功"
// @Failure 400 {object} controller.Response "请求参数错误"
// @Failure 500 {object} controller.Response "服务器内部错误"
// @Security ApiKeyAuth
// @Router /api/v1/categories [post]
func (pc *ProductController) CreateCategory(c *gin.Context) {
	var category model.Category
	if err := c.ShouldBindJSON(&category); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := pc.ProductService.CreateCategory(&category); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Category created successfully", "category": category})
}

// @Summary 获取分类详情
// @Description 根据分类ID获取单个分类详情。
// @Tags 分类管理
// @Produce json
// @Param id path int true "分类ID"
// @Success 200 {object} controller.Response{data=model.Category} "成功获取分类"
// @Failure 400 {object} controller.Response "无效的分类ID"
// @Failure 404 {object} controller.Response "分类未找到"
// @Security ApiKeyAuth
// @Router /api/v1/categories/{id} [get]
func (pc *ProductController) GetCategory(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid category ID"})
		return
	}

	category, err := pc.ProductService.GetCategoryByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"category": category})
}

// @Summary 获取所有分类
// @Description 获取所有产品分类的列表。
// @Tags 分类管理
// @Produce json
// @Success 200 {object} controller.Response{data=[]model.Category} "成功获取分类列表"
// @Failure 500 {object} controller.Response{} "服务器内部错误"
// @Security ApiKeyAuth
// @Router /api/v1/categories [get]
func (pc *ProductController) GetAllCategories(c *gin.Context) {
	categories, err := pc.ProductService.GetAllCategories()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"categories": categories})
}

// @Summary 更新分类信息
// @Description 根据分类ID更新分类信息。
// @Tags 分类管理
// @Accept json
// @Produce json
// @Param id path int true "分类ID"
// @Param category body model.Category true "分类信息"
// @Success 200 {object} controller.Response{data=model.Category} "分类更新成功"
// @Failure 400 {object} controller.Response{} "无效的分类ID或请求参数错误"
// @Failure 500 {object} controller.Response{} "服务器内部错误"
// @Security ApiKeyAuth
// @Router /api/v1/categories/{id} [put]
func (pc *ProductController) UpdateCategory(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid category ID"})
		return
	}

	var category model.Category
	if err := c.ShouldBindJSON(&category); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	category.ID = uint(id) // Ensure the ID is set for update
	if err := pc.ProductService.UpdateCategory(&category); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Category updated successfully", "category": category})
}
