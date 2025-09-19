package main

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"

	"github.com/go-redis/redis/v8"
)

type User struct {
	RealName string `json:"realname"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func hashSHA1(s string) string {
	h := sha1.New()
	h.Write([]byte(s))
	return hex.EncodeToString(h.Sum(nil))
}

func main() {
	ctx := context.Background()
	redisAddr := "localhost:6379"
	client := redis.NewClient(&redis.Options{
		Addr: redisAddr,
	})

	username := "adisaputera"
	user := User{
		RealName: "Muhammad Adi Saputra",
		Email:    "adi@example.com",
		Password: hashSHA1("password123"),
	}
	data, err := json.Marshal(user)
	if err != nil {
		log.Fatal(err)
	}
	key := fmt.Sprintf("login_%s", username)
	if err := client.Set(ctx, key, data, 0).Err(); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Seeder berhasil dimasukkan ke Redis dengan key:", key)
}
