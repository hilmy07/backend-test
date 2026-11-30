package service

import (
	"github.com/hilmy07/products/internal/models"
	"github.com/hilmy07/products/internal/repository"
)


type ProductService struct {
	repo *repository.ProductRepository
}

func NewProductService(repo *repository.ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

func (s *ProductService) GetAllProduct() ([]models.Product, error) {
	return s.repo.GetAllProduct()
}
