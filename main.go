package main

import (
	"log"

	"login-system/controllers"
	"login-system/middlewares"
	"login-system/models"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/template/html/v2"
	"github.com/redis/go-redis/v9"
)

func main() {
	engine := html.New("./views", ".html")

	app := fiber.New(fiber.Config{
		Views: engine,
	})

	redisClient := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
	})

	authHandler := controllers.NewAuthHandler(redisClient)

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Welcome to Login System")
	})

	app.Get("/login", authHandler.LoginPage)
	app.Post("/api/login", authHandler.Login)
	app.Post("/api/logout", authHandler.Logout)
	app.Get("/api/profile", middlewares.AuthRequired(redisClient), authHandler.Profile)

	app.Post("/api/create-test-user", authHandler.CreateTestUser)

	app.Get("/api/protected", middlewares.AuthRequired(redisClient), func(c *fiber.Ctx) error {
		user := c.Locals("user").(models.User)
		return c.JSON(fiber.Map{
			"message": "This is a protected route",
			"user":    user.Realname,
		})
	})

	log.Fatal(app.Listen(":3000"))
}
