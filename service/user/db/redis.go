package db

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

var RedisDB *redis.Client

func init() {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		// 本地直接 go run 时的默认值
		addr = "localhost:6378"
	}

	fmt.Printf("redis addr: %s\n", addr)

	RedisDB = redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: "", // 没有密码
		DB:       0,
	})
}

func RedisSetJSON(ctx context.Context, key string, v any, ttl time.Duration) error {
	b, _ := json.Marshal(v)
	return RedisDB.Set(ctx, key, b, ttl).Err()
}

func RedisGetJSON[T any](ctx context.Context, key string) (T, error) {
	b, err := RedisDB.Get(ctx, key).Bytes()
	var v T

	if err == redis.Nil {
		return v, nil
	}

	if err != nil {
		return v, err
	}

	err = json.Unmarshal(b, &v)
	if err != nil {
		return v, err
	}

	return v, nil
}
