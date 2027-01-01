package database

import (
	"context"
	"errors"
	"time"

	"rengari-admin-gin/internal/config"

	"github.com/redis/go-redis/v9"
)

// RedisClient Redis 客户端封装，与 FastAPI 的 Redis 操作语义保持 1:1 一致
type RedisClient struct {
	client *redis.Client
}

func NewRedis(cfg config.RedisConfig) *RedisClient {
	rdb := redis.NewClient(&redis.Options{
		Addr:         cfg.Addr(),
		Password:     cfg.Password,
		DB:           cfg.DB,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
		PoolSize:     20,
	})
	return &RedisClient{client: rdb}
}

func (r *RedisClient) Ping(ctx context.Context) error {
	return r.client.Ping(ctx).Err()
}

func (r *RedisClient) Close() error {
	return r.client.Close()
}

func (r *RedisClient) Set(ctx context.Context, key string, value string, expire time.Duration) error {
	return r.client.Set(ctx, key, value, expire).Err()
}

func (r *RedisClient) SetNX(ctx context.Context, key string, value string, expire time.Duration) (bool, error) {
	return r.client.SetNX(ctx, key, value, expire).Result()
}

func (r *RedisClient) Get(ctx context.Context, key string) (string, bool, error) {
	val, err := r.client.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return val, true, nil
}

// GetDel 原子读取并删除（Redis 6.2+ GETDEL），防止滑块验证码并发重放
func (r *RedisClient) GetDel(ctx context.Context, key string) (string, bool, error) {
	val, err := r.client.GetDel(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return val, true, nil
}

func (r *RedisClient) Delete(ctx context.Context, keys ...string) error {
	if len(keys) == 0 {
		return nil
	}
	return r.client.Del(ctx, keys...).Err()
}

func (r *RedisClient) Exists(ctx context.Context, key string) (bool, error) {
	n, err := r.client.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

func (r *RedisClient) SAddWithExpire(ctx context.Context, key string, expire time.Duration, members ...any) error {
	if len(members) == 0 {
		return nil
	}
	if expire > 0 {
		pipe := r.client.Pipeline()
		pipe.SAdd(ctx, key, members...)
		pipe.Expire(ctx, key, expire)
		_, err := pipe.Exec(ctx)
		return err
	}
	return r.client.SAdd(ctx, key, members...).Err()
}

func (r *RedisClient) SMembers(ctx context.Context, key string) ([]string, error) {
	return r.client.SMembers(ctx, key).Result()
}

func (r *RedisClient) SIsMember(ctx context.Context, key, member string) (bool, error) {
	return r.client.SIsMember(ctx, key, member).Result()
}
