package main

import (
	"log"
	"soal2/internal/config"
)

func main() {
	redisClient := config.SetupRedis()
	app := config.SetupFiber(redisClient)
	log.Fatal(app.Listen(":3000"))
}
