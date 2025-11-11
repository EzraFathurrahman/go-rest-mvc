package models

import (
	"time"

	"github.com/google/uuid"
)

// Product represents product entity
type Product struct {
	ID          uuid.UUID  `json:"id"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Price       float64    `json:"price"`
	Stock       int        `json:"stock"`
	Category    string     `json:"category"`
	IsAvailable bool       `json:"is_available"`
	UserID      uuid.UUID  `json:"user_id"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty"`
}

// ProductWithUser represents product with user details
type ProductWithUser struct {
	Product
	User *UserResponse `json:"user"`
}

// CreateProductRequest represents product creation request
type CreateProductRequest struct {
	Name        string  `json:"name" validate:"required,min=2,max=100"`
	Description string  `json:"description"`
	Price       float64 `json:"price" validate:"required,gt=0"`
	Stock       int     `json:"stock" validate:"gte=0"`
	Category    string  `json:"category"`
	IsAvailable bool    `json:"is_available"`
}

// UpdateProductRequest represents product update request
type UpdateProductRequest struct {
	Name        string  `json:"name" validate:"omitempty,min=2,max=100"`
	Description string  `json:"description"`
	Price       float64 `json:"price" validate:"omitempty,gt=0"`
	Stock       int     `json:"stock" validate:"omitempty,gte=0"`
	Category    string  `json:"category"`
	IsAvailable *bool   `json:"is_available"`
}

// PaginationParams represents pagination parameters
type PaginationParams struct {
	Page  int `query:"page"`
	Limit int `query:"limit"`
}

// PaginatedResponse represents paginated response
type PaginatedResponse struct {
	Data       interface{} `json:"data"`
	Page       int         `json:"page"`
	Limit      int         `json:"limit"`
	Total      int64       `json:"total"`
	TotalPages int         `json:"total_pages"`
}
