package redis

import (
	"auth-service/config"
	"auth-service/pkg/cache"
	"auth-service/pkg/logger"
	"context"
	"fmt"
	"time"

	redisClient "github.com/redis/go-redis/v9"
)

type Client struct {
	client *redisClient.Client
}

func New(ctx context.Context) (cache cache.Cache, err error) {
	logger.L.Info("Connecting to redis...")
	addr := config.Cfg.Redis.Addr
	if addr == "" {
		addr = ":6379"
	} else {
		addr = fmt.Sprintf("%s:%s", config.Cfg.Redis.Addr, config.Cfg.Redis.Port)
	}

	client := redisClient.NewClient(&redisClient.Options{
		Addr:     addr,
		Password: config.Cfg.Redis.Password,
	})

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := client.Ping(pingCtx).Err(); err != nil {
		return nil, err
	}

	logger.L.Info("Redis connected successfully")
	return &Client{client: client}, nil
}

func (c *Client) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return c.client.Set(ctx, key, value, expiration).Err()
}

func (c *Client) Get(ctx context.Context, key string) (string, error) {
	return c.client.Get(ctx, key).Result()
}

func (c *Client) Delete(ctx context.Context, key string) error {
	return c.client.Del(ctx, key).Err()
}

func (c *Client) Close() error {
	return c.client.Close()
}
