package config

import (
	"context"
	"log"
	"os"
	"time"
	"github.com/redis/go-redis/v9"
)

var Ctx = context.Background()
var RedisClient *redis.Client

func ConnectRedis() {
	option,err:=redis.ParseURL(os.Getenv("REDIS_URL"))
	if err!=nil{
		log.Fatal("REDIS URL is wrong.",err)
	}

	RedisClient = redis.NewClient(option)

	// Test connection
    ctx, cancel := context.WithTimeout(
        context.Background(),
        5*time.Second,
    )
    defer cancel()

    if err := RedisClient.Ping(ctx).Err(); err != nil {
        log.Fatal("❌ Redis Connection Failed: ", err)
    }

	log.Println("✅ Redis Connection Successful")
}