package config

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

var RedisClient *redis.Client

// InitRedisClient 初始化redis链接
func InitRedisClient() error {
	address := fmt.Sprintf("%s:%s", ConfEnv.RedisConfig.Host, ConfEnv.RedisConfig.Port)
	RedisClient = redis.NewClient(&redis.Options{
		Addr:     address,
		Password: ConfEnv.RedisConfig.Password,
		DB:       ConfEnv.RedisConfig.Db,
	})
	ctx := context.Background()
	timeOutCtx, cancel := context.WithTimeout(ctx, time.Second*1)
	defer cancel()
	_, err := RedisClient.Ping(timeOutCtx).Result()
	if err != nil {
		return err
	}
	return nil
}
