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
		Addr:            address,
		Password:        ConfEnv.RedisConfig.Password,
		DB:              ConfEnv.RedisConfig.Db,
		MaxRetries:      ConfEnv.RedisConfig.MaxRetries,                                        // 最大重试次数
		MinRetryBackoff: time.Duration(ConfEnv.RedisConfig.MinRetryBackoff) * time.Millisecond, // 重试最小退避间隔
		MaxRetryBackoff: time.Duration(ConfEnv.RedisConfig.MaxRetryBackoff) * time.Millisecond, // 重试最大退避间隔
		PoolSize:        ConfEnv.RedisConfig.PoolSize,                                          // 连接池大小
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
