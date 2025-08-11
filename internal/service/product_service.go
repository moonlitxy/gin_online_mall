package service

import (
	"errors"

	"gin_online_mall/internal/model"
	"gin_online_mall/pkg/database"
	gorm "gorm.io/gorm"
)

type ProductService struct{}

func (s *ProductService) CreateProduct(product *model.Product) error {
	result := database.DB.Create(product)
	return result.Error
}

func (s *ProductService) GetProductByID(id uint) (*model.Product, error) {
	var product model.Product
	result := database.DB.First(&product, id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, errors.New("product not found")
		}
		return nil, result.Error
	}
	return &product, nil
}

func (s *ProductService) UpdateProduct(product *model.Product) error {
	result := database.DB.Save(product)
	return result.Error
}

func (s *ProductService) DeleteProduct(id uint) error {
	result := database.DB.Delete(&model.Product{}, id)
	return result.Error
}

func (s *ProductService) GetAllProducts() ([]model.Product, error) {
	var products []model.Product
	result := database.DB.Find(&products)
	return products, result.Error
}

func (s *ProductService) CreateCategory(category *model.Category) error {
	result := database.DB.Create(category)
	return result.Error
}

func (s *ProductService) GetCategoryByID(id uint) (*model.Category, error) {
	var category model.Category
	result := database.DB.First(&category, id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, errors.New("category not found")
		}
		return nil, result.Error
	}
	return &category, nil
}

func (s *ProductService) GetAllCategories() ([]model.Category, error) {
	var categories []model.Category
	result := database.DB.Find(&categories)
	return categories, result.Error
}

func (s *ProductService) UpdateCategory(category *model.Category) error {
	result := database.DB.Save(category)
	return result.Error
}