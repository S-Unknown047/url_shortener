package databaseredis

import (
	"context"
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

var ctx = context.Background()

func Client(db int) *redis.Client {
	err := godotenv.Load()

	if err != nil {
		fmt.Println("ERROR IS ", err)
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:     os.Getenv("REDIS_URL"),
		Password: os.Getenv("REIS_PASSWORD"),
		DB:       db,
	})

	return rdb

}
