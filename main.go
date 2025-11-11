package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/yourusername/golang-fiber-clean/config"
	"github.com/yourusername/golang-fiber-clean/database"
	"github.com/yourusername/golang-fiber-clean/handler"
	"github.com/yourusername/golang-fiber-clean/middleware"
	"github.com/yourusername/golang-fiber-clean/repository"
	"github.com/yourusername/golang-fiber-clean/routes"
	"github.com/yourusername/golang-fiber-clean/service"
)

func main() {
	// Load configuration
	if err := config.Load(); err != nil {
		log.Fatal("Failed to load config:", err)
	}

	// Connect to database
	if err := database.Connect(config.AppConfig); err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer database.DB.Close()

	// Run migrations
	if err := database.DB.RunMigrations(); err != nil {
		log.Fatal("Failed to run migrations:", err)
	}

	// Initialize repositories
	userRepo := repository.NewUserRepository(database.DB.Pool)
	productRepo := repository.NewProductRepository(database.DB.Pool)

	// Initialize services
	authService := service.NewAuthService(userRepo)
	productService := service.NewProductService(productRepo)

	// Initialize handlers
	authHandler := handler.NewAuthHandler(authService)
	productHandler := handler.NewProductHandler(productService)

	// Create Fiber app
	app := fiber.New(fiber.Config{
		ErrorHandler: customErrorHandler,
		AppName:      config.AppConfig.Server.AppName,
	})

	// Global middleware
	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: config.AppConfig.CORS.AllowedOrigins,
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET, POST, PUT, DELETE, OPTIONS",
	}))
	app.Use(middleware.LoggerMiddleware())

	// Root endpoint
	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message":     "Golang Fiber Clean Architecture API",
			"version":     "1.0.0",
			"environment": config.AppConfig.Server.Environment,
			"status":      "healthy",
		})
	})

	// Setup routes
	routes.Setup(app, authHandler, productHandler)

	// 404 handler
	app.Use(func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "Route not found",
		})
	})

	// Graceful shutdown
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-c
		log.Println("Gracefully shutting down...")
		_ = app.Shutdown()
	}()

	// Start server
	port := ":" + config.AppConfig.Server.Port
	log.Printf("🚀 Server starting on port %s", port)
	log.Printf("📝 Environment: %s", config.AppConfig.Server.Environment)
	log.Printf("🗄️  Database: %s", config.AppConfig.Database.Name)

	if err := app.Listen(port); err != nil {
		log.Fatal("Server failed to start:", err)
	}

	log.Println("Server stopped")
}

// customErrorHandler handles errors globally
func customErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError

	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
	}

	return c.Status(code).JSON(fiber.Map{
		"success": false,
		"message": "Internal server error",
		"error":   err.Error(),
	})
}
