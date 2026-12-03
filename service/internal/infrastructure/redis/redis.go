package redis

import (
	"context"
	"github.com/redis/go-redis/v9"
	"time"

	"github.com/james730922/wallet/service/internal/config"
	"github.com/james730922/wallet/service/internal/infrastructure/logger"
)

var defaultPoolSize = 1000

func NewRedis() *redis.Client {
	logger.ApLog().Debug("init redis")
	rdb := redis.NewClient(&redis.Options{
		Addr:                  config.Redis().GetHost(),
		Password:              config.Redis().GetPasswd(), // no password set
		DB:                    config.Redis().GetDB(),     // use default DB
		PoolSize:              defaultPoolSize,
		ContextTimeoutEnabled: true,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pong, err := rdb.Ping(ctx).Result()
	if err != nil {
		logger.ApLog().Panic(err)
	}

	logger.ApLog().Debugf("redis reply %v", pong)

	return rdb
}

func NewRedisMock() *redis.Client {
	logger.ApLog().Debugf("init mock redis : %s", config.Redis().GetMockHost())
	rdb := redis.NewClient(&redis.Options{
		Addr:                  config.Redis().GetMockHost(),
		Password:              config.Redis().GetPasswd(), // no password set
		DB:                    config.Redis().GetDB(),     // use default DB
		PoolSize:              defaultPoolSize,
		ContextTimeoutEnabled: true,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pong, err := rdb.Ping(ctx).Result()
	if err != nil {
		logger.ApLog().Panic(err)
	}

	logger.ApLog().Debugf("redis reply %v", pong)
	return rdb
}
