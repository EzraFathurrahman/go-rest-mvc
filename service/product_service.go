package service

import (
	"context"
	"errors"
	"math"

	"github.com/google/uuid"
	"github.com/yourusername/golang-fiber-clean/config"
	"github.com/yourusername/golang-fiber-clean/models"
	"github.com/yourusername/golang-fiber-clean/repository"
)

type ProductService interface {
	Create(ctx context.Context, userID uuid.UUID, req *models.CreateProductRequest) (*models.ProductWithUser, error)
	GetByID(ctx context.Context, id uuid.UUID) (*models.ProductWithUser, error)
	Update(ctx context.Context, userID uuid.UUID, productID uuid.UUID, role string, req *models.UpdateProductRequest) (*models.ProductWithUser, error)
	Delete(ctx context.Context, userID uuid.UUID, productID uuid.UUID, role string) error
	List(ctx context.Context, page, limit int) (*models.PaginatedResponse, error)
	GetUserProducts(ctx context.Context, userID uuid.UUID, page, limit int) (*models.PaginatedResponse, error)
}

type productService struct {
	productRepo repository.ProductRepository
}

// NewProductService creates new product service
func NewProductService(productRepo repository.ProductRepository) ProductService {
	return &productService{
		productRepo: productRepo,
	}
}

// Create creates new product
func (s *productService) Create(ctx context.Context, userID uuid.UUID, req *models.CreateProductRequest) (*models.ProductWithUser, error) {
	product := &models.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
		Category:    req.Category,
		IsAvailable: req.IsAvailable,
		UserID:      userID,
	}

	if err := s.productRepo.Create(ctx, product); err != nil {
		return nil, err
	}

	// Fetch product with user info
	return s.productRepo.FindByID(ctx, product.ID)
}

// GetByID gets product by ID
func (s *productService) GetByID(ctx context.Context, id uuid.UUID) (*models.ProductWithUser, error) {
	return s.productRepo.FindByID(ctx, id)
}

// Update updates product
func (s *productService) Update(ctx context.Context, userID uuid.UUID, productID uuid.UUID, role string, req *models.UpdateProductRequest) (*models.ProductWithUser, error) {
	// Check product exists and get ownership
	product, err := s.productRepo.FindProductByID(ctx, productID)
	if err != nil {
		return nil, err
	}

	// Check ownership (only owner or admin can update)
	if product.UserID != userID && role != "admin" {
		return nil, errors.New("you don't have permission to update this product")
	}

	// Update fields
	if req.Name != "" {
		product.Name = req.Name
	}
	if req.Description != "" {
		product.Description = req.Description
	}
	if req.Price > 0 {
		product.Price = req.Price
	}
	if req.Stock >= 0 {
		product.Stock = req.Stock
	}
	if req.Category != "" {
		product.Category = req.Category
	}
	if req.IsAvailable != nil {
		product.IsAvailable = *req.IsAvailable
	}

	if err := s.productRepo.Update(ctx, product); err != nil {
		return nil, err
	}

	// Return updated product with user info
	return s.productRepo.FindByID(ctx, product.ID)
}

// Delete deletes product
func (s *productService) Delete(ctx context.Context, userID uuid.UUID, productID uuid.UUID, role string) error {
	// Check product exists and get ownership
	product, err := s.productRepo.FindProductByID(ctx, productID)
	if err != nil {
		return err
	}

	// Check ownership (only owner or admin can delete)
	if product.UserID != userID && role != "admin" {
		return errors.New("you don't have permission to delete this product")
	}

	return s.productRepo.Delete(ctx, productID)
}

// List returns paginated list of products
func (s *productService) List(ctx context.Context, page, limit int) (*models.PaginatedResponse, error) {
	// Validate and set defaults
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = config.AppConfig.Server.DefaultPageSize
	}
	if limit > config.AppConfig.Server.MaxPageSize {
		limit = config.AppConfig.Server.MaxPageSize
	}

	products, total, err := s.productRepo.List(ctx, page, limit)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	return &models.PaginatedResponse{
		Data:       products,
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}

// GetUserProducts returns user's products
func (s *productService) GetUserProducts(ctx context.Context, userID uuid.UUID, page, limit int) (*models.PaginatedResponse, error) {
	// Validate and set defaults
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = config.AppConfig.Server.DefaultPageSize
	}
	if limit > config.AppConfig.Server.MaxPageSize {
		limit = config.AppConfig.Server.MaxPageSize
	}

	products, total, err := s.productRepo.FindByUserID(ctx, userID, page, limit)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	return &models.PaginatedResponse{
		Data:       products,
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}
