package routes

import (
	"github.com/gofiber/fiber/v2"
	"github.com/yourusername/golang-fiber-clean/handler"
	"github.com/yourusername/golang-fiber-clean/middleware"
)

// Setup configures all application routes
func Setup(app *fiber.App, authHandler *handler.AuthHandler, productHandler *handler.ProductHandler) {
	// API version prefix
	api := app.Group("/api")

	// Health check
	api.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "healthy",
			"message": "API is running smoothly",
		})
	})

	// Auth routes
	auth := api.Group("/auth")
	auth.Post("/register", authHandler.Register)
	auth.Post("/login", authHandler.Login)
	auth.Get("/profile", middleware.AuthMiddleware(), authHandler.GetProfile)
	auth.Put("/profile", middleware.AuthMiddleware(), authHandler.UpdateProfile)

	// Product routes
	products := api.Group("/products")
	
	// Public routes
	products.Get("/", productHandler.List)
	products.Get("/:id", productHandler.GetByID)
	
	// Protected routes
	products.Use(middleware.AuthMiddleware())
	products.Post("/", productHandler.Create)
	products.Put("/:id", productHandler.Update)
	products.Delete("/:id", productHandler.Delete)
	products.Get("/my/list", productHandler.GetMyProducts)
}
