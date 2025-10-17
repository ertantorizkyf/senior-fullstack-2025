package routes

import (
	"go-redis-login/handlers"
	"go-redis-login/services"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
	app.Get("/ping", func(c *fiber.Ctx) error {
		resp := make(map[string]interface{})
		resp["status"] = "OK"
		resp["message"] = "pong"

		return c.JSON(resp)
	})

	// Auth
	authService := services.NewAuthService()
	authHandler := handlers.NewAuthHandler(authService)
	app.Post("/register", authHandler.Register)
	app.Post("/login", authHandler.Login)
}
