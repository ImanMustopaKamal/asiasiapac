package controllers

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"login-system/models"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

type AuthHandler struct {
	RedisClient *redis.Client
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func NewAuthHandler(redisClient *redis.Client) *AuthHandler {
	return &AuthHandler{RedisClient: redisClient}
}

func (h *AuthHandler) LoginPage(c *fiber.Ctx) error {
	return c.Render("login", fiber.Map{
		"Title": "Login",
	})
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request",
		})
	}

	userKey := fmt.Sprintf("login_%s", req.Username)
	userData, err := h.RedisClient.Get(c.Context(), userKey).Result()
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Invalid username or password",
		})
	}

	var user models.User
	if err := user.UnmarshalBinary([]byte(userData)); err != nil {
		log.Printf("Error parsing user data: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Internal server error",
		})
	}

	hashedInput := sha1Hash(req.Password)
	if hashedInput != user.Password {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Invalid username or password",
		})
	}

	sessionData := fiber.Map{
		"username": user.Username,
		"realname": user.Realname,
		"email":    user.Email,
		"loggedIn": true,
	}

	sessionKey := fmt.Sprintf("session_%s", user.Username)
	sessionBytes, _ := json.Marshal(sessionData)
	h.RedisClient.Set(c.Context(), sessionKey, sessionBytes, 24*time.Hour)

	c.Cookie(&fiber.Cookie{
		Name:     "session",
		Value:    user.Username,
		Expires:  time.Now().Add(24 * time.Hour),
		HTTPOnly: true,
	})

	return c.JSON(fiber.Map{
		"message":  "Login successful",
		"user":     user.Realname,
		"email":    user.Email,
		"username": user.Username,
	})
}

func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	username := c.Cookies("session")
	if username != "" {
		sessionKey := fmt.Sprintf("session_%s", username)
		h.RedisClient.Del(c.Context(), sessionKey)
	}

	c.ClearCookie("session")
	return c.JSON(fiber.Map{
		"message": "Logout successful",
	})
}

func (h *AuthHandler) Profile(c *fiber.Ctx) error {
	username := c.Cookies("session")
	if username == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	userKey := fmt.Sprintf("login_%s", username)
	userData, err := h.RedisClient.Get(c.Context(), userKey).Result()
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "User not found",
		})
	}

	var user models.User
	if err := user.UnmarshalBinary([]byte(userData)); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Internal server error",
		})
	}

	user.Password = ""
	return c.JSON(user)
}

func sha1Hash(password string) string {
	hash := sha1.Sum([]byte(password))
	return hex.EncodeToString(hash[:])
}

func (h *AuthHandler) CreateTestUser(c *fiber.Ctx) error {
	username := "testuser"
	password := "password123"

	user := models.User{
		Username: username,
		Realname: "Test User",
		Email:    "test@example.com",
		Password: sha1Hash(password),
	}

	userKey := fmt.Sprintf("login_%s", username)
	userData, _ := user.MarshalBinary()

	err := h.RedisClient.Set(c.Context(), userKey, userData, 0).Err()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create test user",
		})
	}

	return c.JSON(fiber.Map{
		"message":  "Test user created",
		"username": username,
		"password": password,
	})
}
