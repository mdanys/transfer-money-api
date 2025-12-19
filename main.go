package main

import (
	"fmt"
	"log"
	"transfer-money-api/config"
	"transfer-money-api/config/database"
	docs "transfer-money-api/docs"
	"transfer-money-api/features/handlers"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/swagger"
)

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.
func main() {
	cfg, err := config.LoadEnv()
	if err != nil {
		log.Fatal(err)
	}

	docs.SwaggerInfo.Title = "Transfer Money API"
	docs.SwaggerInfo.Description = "This is your API documentation using Swaggo and Fiber."
	docs.SwaggerInfo.Version = "1.0"
	docs.SwaggerInfo.BasePath = "/"
	docs.SwaggerInfo.Schemes = []string{"http", "https"}

	switch cfg.APP_ENV {
	case "production":
		docs.SwaggerInfo.Host = "api.yourdomain.com"
	case "development":
		docs.SwaggerInfo.Host = "development.yourdomain.com"
	default:
		docs.SwaggerInfo.Host = "localhost:" + cfg.SERVER_PORT
	}

	conn, err := database.PostgresConnection(cfg.DB_HOST, cfg.DB_USER, cfg.DB_PASSWORD, cfg.DB_NAME, cfg.DB_PORT)
	if err != nil {
		log.Fatal(err)
	}

	database.AutoMigrate(conn)

	app := fiber.New()
	app.Use(cors.New())
	app.Use(logger.New())

	app.Get("/swagger/*", swagger.HandlerDefault)

	handlers.RouterAPI(app, conn, cfg)

	log.Fatal(app.Listen(fmt.Sprintf(":%s", cfg.SERVER_PORT)))
}
