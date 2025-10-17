package main

import (
	"go-redis-login/config"
	"go-redis-login/initializers"
	"go-redis-login/routes"
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {
	config.LoadConfig()
	initializers.InitRedis()
	defer initializers.CloseRedis()

	port := config.AppConfig.ServerPort

	app := fiber.New(fiber.Config{
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	})

	app.Use(logger.New())
	app.Use(cors.New())

	routes.SetupRoutes(app)

	log.Println("Server starting on port 3000")
	log.Fatal(app.Listen(":" + port))
}
