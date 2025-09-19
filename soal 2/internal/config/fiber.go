package config

import (
	"soal2/internal/handler"
	"soal2/internal/repository"
	"soal2/internal/service"

	"github.com/go-redis/redis/v8"
	"github.com/gofiber/fiber/v2"
)

func SetupFiber(redisClient *redis.Client) *fiber.App {
	repo := repository.NewRedisUserRepository(redisClient)
	authService := service.NewAuthService(repo)
	authHandler := handler.NewAuthHandler(authService)

	app := fiber.New()
	app.Post("/login", authHandler.Login)
	return app
}
