package middlewares

import (
	"fmt"

	"login-system/models"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

func AuthRequired(redisClient *redis.Client) fiber.Handler {
	return func(c *fiber.Ctx) error {
		username := c.Cookies("session")
		if username == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Unauthorized - Please login first",
			})
		}

		sessionKey := fmt.Sprintf("session_%s", username)
		sessionExists, err := redisClient.Exists(c.Context(), sessionKey).Result()
		if err != nil || sessionExists == 0 {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Session expired - Please login again",
			})
		}

		userKey := fmt.Sprintf("login_%s", username)
		userData, err := redisClient.Get(c.Context(), userKey).Result()
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "User not found",
			})
		}

		var user models.User
		if err := user.UnmarshalBinary([]byte(userData)); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Internal server error",
			})
		}

		c.Locals("user", user)
		return c.Next()
	}
}
