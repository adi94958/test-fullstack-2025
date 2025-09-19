package handler

import (
	"soal2/internal/service"

	"github.com/gofiber/fiber/v2"
)

type Response struct {
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type AuthHandler struct {
	service *service.AuthService
}

func NewAuthHandler(service *service.AuthService) *AuthHandler {
	return &AuthHandler{service: service}
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req loginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(Response{Message: "Invalid request"})
	}
	user, err := h.service.Login(req.Username, req.Password)
	if err != nil {
		return c.Status(401).JSON(Response{Message: err.Error()})
	}
	return c.JSON(Response{
		Message: "Login successful",
		Data: fiber.Map{
			"realname": user.RealName,
			"email":    user.Email,
		},
	})
}
