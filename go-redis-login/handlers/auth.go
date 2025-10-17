package handlers

import (
	"go-redis-login/dtos"
	"go-redis-login/services"

	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	authService *services.AuthService
}

func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	registerReq := dtos.RegisterReq{}
	resp := make(map[string]interface{})

	if err := c.BodyParser(&registerReq); err != nil {
		resp["status"] = "NOK"
		resp["message"] = "Invalid request"

		return c.Status(fiber.StatusBadRequest).JSON(resp)
	}

	user, err := h.authService.Register(registerReq)
	if err != nil {
		resp["status"] = "NOK"
		resp["message"] = err
		return c.Status(fiber.StatusInternalServerError).JSON(resp)
	}

	resp["status"] = "OK"
	resp["message"] = "Success"
	resp["data"] = user

	return c.JSON(resp)
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	loginReq := dtos.LoginReq{}

	resp := make(map[string]interface{})

	if err := c.BodyParser(&loginReq); err != nil {
		resp["status"] = "NOK"
		resp["message"] = "Invalid request"

		return c.Status(fiber.StatusBadRequest).JSON(resp)
	}

	user, err := h.authService.Login(loginReq)
	if err != nil {
		resp["status"] = "NOK"
		resp["message"] = err
		return c.Status(fiber.StatusInternalServerError).JSON(resp)
	}

	resp["status"] = "OK"
	resp["message"] = "Success"
	resp["data"] = user

	return c.JSON(resp)
}
