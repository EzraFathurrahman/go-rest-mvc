package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/yourusername/golang-fiber-clean/models"
	"github.com/yourusername/golang-fiber-clean/service"
	"github.com/yourusername/golang-fiber-clean/utils"
)

type AuthHandler struct {
	authService service.AuthService
}

// NewAuthHandler creates new auth handler
func NewAuthHandler(authService service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

// Register handles user registration
func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req models.CreateUserRequest

	// Parse request body
	if err := c.BodyParser(&req); err != nil {
		return utils.BadRequest(c, "Invalid request body", err.Error())
	}

	// Validate request
	if err := utils.ValidateStruct(req); err != nil {
		return utils.BadRequest(c, "Validation failed", utils.FormatValidationError(err))
	}

	// Register user
	user, token, err := h.authService.Register(c.Context(), &req)
	if err != nil {
		if err.Error() == "email already registered" {
			return utils.Conflict(c, err.Error())
		}
		return utils.InternalServerError(c, "Failed to register user", err.Error())
	}

	return utils.Created(c, "User registered successfully", fiber.Map{
		"user":  user.ToResponse(),
		"token": token,
	})
}

// Login handles user login
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req models.LoginRequest

	// Parse request body
	if err := c.BodyParser(&req); err != nil {
		return utils.BadRequest(c, "Invalid request body", err.Error())
	}

	// Validate request
	if err := utils.ValidateStruct(req); err != nil {
		return utils.BadRequest(c, "Validation failed", utils.FormatValidationError(err))
	}

	// Login user
	user, token, err := h.authService.Login(c.Context(), &req)
	if err != nil {
		if err.Error() == "invalid credentials" || err.Error() == "account is inactive" {
			return utils.Unauthorized(c, err.Error())
		}
		return utils.InternalServerError(c, "Failed to login", err.Error())
	}

	return utils.Success(c, "Login successful", fiber.Map{
		"user":  user.ToResponse(),
		"token": token,
	})
}

// GetProfile returns current user profile
func (h *AuthHandler) GetProfile(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)

	user, err := h.authService.GetProfile(c.Context(), userID)
	if err != nil {
		return utils.NotFound(c, "User not found")
	}

	return utils.Success(c, "Profile retrieved successfully", user.ToResponse())
}

// UpdateProfile updates current user profile
func (h *AuthHandler) UpdateProfile(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)

	var req models.UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.BadRequest(c, "Invalid request body", err.Error())
	}

	if err := utils.ValidateStruct(req); err != nil {
		return utils.BadRequest(c, "Validation failed", utils.FormatValidationError(err))
	}

	user, err := h.authService.UpdateProfile(c.Context(), userID, &req)
	if err != nil {
		return utils.InternalServerError(c, "Failed to update profile", err.Error())
	}

	return utils.Success(c, "Profile updated successfully", user.ToResponse())
}
