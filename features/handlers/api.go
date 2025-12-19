package handlers

import (
	"transfer-money-api/config"
	"transfer-money-api/features/repositories"
	"transfer-money-api/features/services"
	"transfer-money-api/utils/middleware"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func RouterAPI(app *fiber.App, DB *gorm.DB, cfg config.Config) {
	healthCheckHandler := NewHealthCheckHandler(DB)

	userRepo := repositories.NewTransferMoneyRepository(DB)
	userService := services.NewTransferMoneyService(userRepo, cfg.JWT_SECRET)
	userHandler := NewTransferMoneyHandler(userService)

	// Create auth middleware
	authMiddleware := middleware.AuthMiddleware(cfg.JWT_SECRET)

	baseV1 := app.Group("/api/v1")

	// Health Check
	baseV1.Get("/health", healthCheckHandler.HealthCheck)

	// User routes
	users := baseV1.Group("/users")

	// Public routes
	users.Post("/register", userHandler.RegisterUser)
	users.Post("/login", userHandler.LoginUser)
	users.Post("/refresh", userHandler.RefreshToken)

	// Protected routes (require authentication)
	users.Put("/profile", authMiddleware, userHandler.UpdateProfile)
	
	transaction := baseV1.Group("/transaction")
	transaction.Post("/topup", authMiddleware, userHandler.TopUp)
	transaction.Post("/payment", authMiddleware, userHandler.Payment)
	transaction.Post("/transfer", authMiddleware, userHandler.Transfer)
	transaction.Get("/transactions", authMiddleware, userHandler.GetTransactionHistory)
}
