package config

import "github.com/go-redis/redis/v8"

func SetupRedis() *redis.Client {
	redisAddr := "localhost:6379"
	return redis.NewClient(&redis.Options{
		Addr: redisAddr,
	})
}
