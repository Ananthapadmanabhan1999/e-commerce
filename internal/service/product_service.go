package service

import (
	"context"
	"fmt"
	"strings"

	"e-commerce/internal/model"
	"e-commerce/internal/repository"
)

type ProductService interface {
	Search(ctx context.Context, filter model.ProductFilter) (*model.ProductPage, error)
	GetByID(ctx context.Context, id int64) (*model.Product, error)
	ListCategories(ctx context.Context) ([]model.Category, error)
}

type productService struct {
	products repository.ProductRepository
}

func NewProductService(products repository.ProductRepository) ProductService {
	return &productService{products: products}
}

func (s *productService) Search(ctx context.Context, f model.ProductFilter) (*model.ProductPage, error) {
	f.Query = strings.TrimSpace(f.Query)
	f.Limit, f.Offset = normalizePagination(f.Limit, f.Offset)

	if f.MinPriceCents != nil && f.MaxPriceCents != nil && *f.MinPriceCents > *f.MaxPriceCents {
		return nil, fmt.Errorf("%w: min_price cannot be greater than max_price", model.ErrInvalidInput)
	}

	items, total, err := s.products.Search(ctx, f)
	if err != nil {
		return nil, err
	}
	return &model.ProductPage{Items: items, Total: total, Limit: f.Limit, Offset: f.Offset}, nil
}

func (s *productService) GetByID(ctx context.Context, id int64) (*model.Product, error) {
	return s.products.GetByID(ctx, id)
}

func (s *productService) ListCategories(ctx context.Context) ([]model.Category, error) {
	return s.products.ListCategories(ctx)
}
