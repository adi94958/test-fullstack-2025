package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"soal2/domain"

	"github.com/go-redis/redis/v8"
)

type RedisUserRepository struct {
	client *redis.Client
}

func NewRedisUserRepository(client *redis.Client) domain.UserRepository {
	return &RedisUserRepository{client: client}
}

func (r *RedisUserRepository) GetByUsername(username string) (*domain.User, error) {
	ctx := context.Background()
	key := fmt.Sprintf("login_%s", username)
	val, err := r.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	var user domain.User
	if err := json.Unmarshal([]byte(val), &user); err != nil {
		return nil, err
	}
	return &user, nil
}
