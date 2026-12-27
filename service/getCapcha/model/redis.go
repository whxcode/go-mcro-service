package model

import (
	"fmt"
	"os"

	"github.com/redis/go-redis/v9"
)

var Client *redis.Client

func init() {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		// 本地直接 go run 时的默认值
		addr = "localhost:6378"
	}

	fmt.Printf("redis addr: %s\n", addr)

	Client = redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: "", // 没有密码
		DB:       0,
	})
}
