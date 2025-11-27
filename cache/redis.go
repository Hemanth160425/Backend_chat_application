package cache

import (
	"context"
	"log"

	"github.com/redis/go-redis/v9"
)

var Rdb *redis.Client
var Ctx = context.Background()

func ConnectRedis(addr string) {
	Rdb = redis.NewClient(&redis.Options{
		Addr: addr, // "redis:6379" inside docker
	})

	_, err := Rdb.Ping(Ctx).Result()
	if err != nil {
		log.Fatal("Failed to connect to Redis:", err)
	}

	log.Println("Connected to Redis")
}
