package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yourusername/golang-fiber-clean/models"
)

type ProductRepository interface {
	Create(ctx context.Context, product *models.Product) error
	FindByID(ctx context.Context, id uuid.UUID) (*models.ProductWithUser, error)
	Update(ctx context.Context, product *models.Product) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, page, limit int) ([]*models.ProductWithUser, int64, error)
	FindByUserID(ctx context.Context, userID uuid.UUID, page, limit int) ([]*models.ProductWithUser, int64, error)
	FindProductByID(ctx context.Context, id uuid.UUID) (*models.Product, error)
}

type productRepository struct {
	db *pgxpool.Pool
}

// NewProductRepository creates new product repository
func NewProductRepository(db *pgxpool.Pool) ProductRepository {
	return &productRepository{db: db}
}

// Create inserts new product into database
func (r *productRepository) Create(ctx context.Context, product *models.Product) error {
	query := `
		INSERT INTO products (id, name, description, price, stock, category, is_available, user_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, created_at, updated_at
	`

	product.ID = uuid.New()
	product.CreatedAt = time.Now()
	product.UpdatedAt = time.Now()

	err := r.db.QueryRow(
		ctx,
		query,
		product.ID,
		product.Name,
		product.Description,
		product.Price,
		product.Stock,
		product.Category,
		product.IsAvailable,
		product.UserID,
		product.CreatedAt,
		product.UpdatedAt,
	).Scan(&product.ID, &product.CreatedAt, &product.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create product: %w", err)
	}

	return nil
}

// FindByID finds product by ID with user information
func (r *productRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.ProductWithUser, error) {
	query := `
		SELECT 
			p.id, p.name, p.description, p.price, p.stock, p.category, 
			p.is_available, p.user_id, p.created_at, p.updated_at, p.deleted_at,
			u.id, u.name, u.email, u.role, u.is_active, u.created_at
		FROM products p
		INNER JOIN users u ON p.user_id = u.id
		WHERE p.id = $1 AND p.deleted_at IS NULL AND u.deleted_at IS NULL
	`

	var product models.ProductWithUser
	product.User = &models.UserResponse{}

	err := r.db.QueryRow(ctx, query, id).Scan(
		&product.ID,
		&product.Name,
		&product.Description,
		&product.Price,
		&product.Stock,
		&product.Category,
		&product.IsAvailable,
		&product.UserID,
		&product.CreatedAt,
		&product.UpdatedAt,
		&product.DeletedAt,
		&product.User.ID,
		&product.User.Name,
		&product.User.Email,
		&product.User.Role,
		&product.User.IsActive,
		&product.User.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("product not found")
		}
		return nil, fmt.Errorf("failed to find product: %w", err)
	}

	return &product, nil
}

// FindProductByID finds product without user info (for ownership check)
func (r *productRepository) FindProductByID(ctx context.Context, id uuid.UUID) (*models.Product, error) {
	query := `
		SELECT id, name, description, price, stock, category, is_available, 
		       user_id, created_at, updated_at, deleted_at
		FROM products
		WHERE id = $1 AND deleted_at IS NULL
	`

	product := &models.Product{}
	err := r.db.QueryRow(ctx, query, id).Scan(
		&product.ID,
		&product.Name,
		&product.Description,
		&product.Price,
		&product.Stock,
		&product.Category,
		&product.IsAvailable,
		&product.UserID,
		&product.CreatedAt,
		&product.UpdatedAt,
		&product.DeletedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("product not found")
		}
		return nil, fmt.Errorf("failed to find product: %w", err)
	}

	return product, nil
}

// Update updates product information
func (r *productRepository) Update(ctx context.Context, product *models.Product) error {
	query := `
		UPDATE products
		SET name = $1, description = $2, price = $3, stock = $4, 
		    category = $5, is_available = $6, updated_at = $7
		WHERE id = $8 AND deleted_at IS NULL
	`

	product.UpdatedAt = time.Now()

	result, err := r.db.Exec(
		ctx,
		query,
		product.Name,
		product.Description,
		product.Price,
		product.Stock,
		product.Category,
		product.IsAvailable,
		product.UpdatedAt,
		product.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update product: %w", err)
	}

	if result.RowsAffected() == 0 {
		return errors.New("product not found")
	}

	return nil
}

// Delete soft deletes product
func (r *productRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `
		UPDATE products
		SET deleted_at = $1
		WHERE id = $2 AND deleted_at IS NULL
	`

	result, err := r.db.Exec(ctx, query, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to delete product: %w", err)
	}

	if result.RowsAffected() == 0 {
		return errors.New("product not found")
	}

	return nil
}

// List returns paginated list of products with user information
func (r *productRepository) List(ctx context.Context, page, limit int) ([]*models.ProductWithUser, int64, error) {
	offset := (page - 1) * limit

	// Count total products
	var total int64
	countQuery := `SELECT COUNT(*) FROM products WHERE deleted_at IS NULL`
	err := r.db.QueryRow(ctx, countQuery).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count products: %w", err)
	}

	// Get paginated products with user info
	query := `
		SELECT 
			p.id, p.name, p.description, p.price, p.stock, p.category,
			p.is_available, p.user_id, p.created_at, p.updated_at,
			u.id, u.name, u.email, u.role, u.is_active, u.created_at
		FROM products p
		INNER JOIN users u ON p.user_id = u.id
		WHERE p.deleted_at IS NULL AND u.deleted_at IS NULL
		ORDER BY p.created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list products: %w", err)
	}
	defer rows.Close()

	products := make([]*models.ProductWithUser, 0)
	for rows.Next() {
		var product models.ProductWithUser
		product.User = &models.UserResponse{}

		err := rows.Scan(
			&product.ID,
			&product.Name,
			&product.Description,
			&product.Price,
			&product.Stock,
			&product.Category,
			&product.IsAvailable,
			&product.UserID,
			&product.CreatedAt,
			&product.UpdatedAt,
			&product.User.ID,
			&product.User.Name,
			&product.User.Email,
			&product.User.Role,
			&product.User.IsActive,
			&product.User.CreatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan product: %w", err)
		}
		products = append(products, &product)
	}

	return products, total, nil
}

// FindByUserID returns products created by specific user
func (r *productRepository) FindByUserID(ctx context.Context, userID uuid.UUID, page, limit int) ([]*models.ProductWithUser, int64, error) {
	offset := (page - 1) * limit

	// Count user's products
	var total int64
	countQuery := `SELECT COUNT(*) FROM products WHERE user_id = $1 AND deleted_at IS NULL`
	err := r.db.QueryRow(ctx, countQuery, userID).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count user products: %w", err)
	}

	// Get paginated user products
	query := `
		SELECT 
			p.id, p.name, p.description, p.price, p.stock, p.category,
			p.is_available, p.user_id, p.created_at, p.updated_at,
			u.id, u.name, u.email, u.role, u.is_active, u.created_at
		FROM products p
		INNER JOIN users u ON p.user_id = u.id
		WHERE p.user_id = $1 AND p.deleted_at IS NULL AND u.deleted_at IS NULL
		ORDER BY p.created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.Query(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list user products: %w", err)
	}
	defer rows.Close()

	products := make([]*models.ProductWithUser, 0)
	for rows.Next() {
		var product models.ProductWithUser
		product.User = &models.UserResponse{}

		err := rows.Scan(
			&product.ID,
			&product.Name,
			&product.Description,
			&product.Price,
			&product.Stock,
			&product.Category,
			&product.IsAvailable,
			&product.UserID,
			&product.CreatedAt,
			&product.UpdatedAt,
			&product.User.ID,
			&product.User.Name,
			&product.User.Email,
			&product.User.Role,
			&product.User.IsActive,
			&product.User.CreatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan user product: %w", err)
		}
		products = append(products, &product)
	}

	return products, total, nil
}
