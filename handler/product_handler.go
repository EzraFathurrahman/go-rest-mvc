package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/yourusername/golang-fiber-clean/models"
	"github.com/yourusername/golang-fiber-clean/service"
	"github.com/yourusername/golang-fiber-clean/utils"
)

type ProductHandler struct {
	productService service.ProductService
}

// NewProductHandler creates new product handler
func NewProductHandler(productService service.ProductService) *ProductHandler {
	return &ProductHandler{
		productService: productService,
	}
}

// Create creates new product
func (h *ProductHandler) Create(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)

	var req models.CreateProductRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.BadRequest(c, "Invalid request body", err.Error())
	}

	if err := utils.ValidateStruct(req); err != nil {
		return utils.BadRequest(c, "Validation failed", utils.FormatValidationError(err))
	}

	product, err := h.productService.Create(c.Context(), userID, &req)
	if err != nil {
		return utils.InternalServerError(c, "Failed to create product", err.Error())
	}

	return utils.Created(c, "Product created successfully", product)
}

// GetByID gets product by ID
func (h *ProductHandler) GetByID(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.BadRequest(c, "Invalid product ID", err.Error())
	}

	product, err := h.productService.GetByID(c.Context(), id)
	if err != nil {
		return utils.NotFound(c, "Product not found")
	}

	return utils.Success(c, "Product retrieved successfully", product)
}

// Update updates product
func (h *ProductHandler) Update(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)
	userRole := c.Locals("userRole").(string)

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.BadRequest(c, "Invalid product ID", err.Error())
	}

	var req models.UpdateProductRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.BadRequest(c, "Invalid request body", err.Error())
	}

	if err := utils.ValidateStruct(req); err != nil {
		return utils.BadRequest(c, "Validation failed", utils.FormatValidationError(err))
	}

	product, err := h.productService.Update(c.Context(), userID, id, userRole, &req)
	if err != nil {
		if err.Error() == "you don't have permission to update this product" {
			return utils.Forbidden(c, err.Error())
		}
		if err.Error() == "product not found" {
			return utils.NotFound(c, err.Error())
		}
		return utils.InternalServerError(c, "Failed to update product", err.Error())
	}

	return utils.Success(c, "Product updated successfully", product)
}

// Delete deletes product
func (h *ProductHandler) Delete(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)
	userRole := c.Locals("userRole").(string)

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.BadRequest(c, "Invalid product ID", err.Error())
	}

	err = h.productService.Delete(c.Context(), userID, id, userRole)
	if err != nil {
		if err.Error() == "you don't have permission to delete this product" {
			return utils.Forbidden(c, err.Error())
		}
		if err.Error() == "product not found" {
			return utils.NotFound(c, err.Error())
		}
		return utils.InternalServerError(c, "Failed to delete product", err.Error())
	}

	return utils.Success(c, "Product deleted successfully", nil)
}

// List returns paginated list of products
func (h *ProductHandler) List(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	result, err := h.productService.List(c.Context(), page, limit)
	if err != nil {
		return utils.InternalServerError(c, "Failed to fetch products", err.Error())
	}

	return utils.Success(c, "Products retrieved successfully", result)
}

// GetMyProducts returns user's products
func (h *ProductHandler) GetMyProducts(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	result, err := h.productService.GetUserProducts(c.Context(), userID, page, limit)
	if err != nil {
		return utils.InternalServerError(c, "Failed to fetch products", err.Error())
	}

	return utils.Success(c, "Products retrieved successfully", result)
}
