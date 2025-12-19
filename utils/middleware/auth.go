package middleware

import (
	"strings"
	jwtUtil "transfer-money-api/utils/jwt"

	"github.com/gofiber/fiber/v2"
)

func AuthMiddleware(jwtSecret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(401).JSON(fiber.Map{
				"status":  "ERROR",
				"message": "Unauthenticated",
			})
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			return c.Status(401).JSON(fiber.Map{
				"status":  "ERROR",
				"message": "Unauthenticated",
			})
		}

		claims, err := jwtUtil.ValidateToken(tokenString, jwtSecret)
		if err != nil {
			return c.Status(401).JSON(fiber.Map{
				"status":  "ERROR",
				"message": "Invalid or expired token",
			})
		}

		// Store userId in context for use in handlers
		c.Locals("userID", claims.UserID)

		return c.Next()
	}
}
