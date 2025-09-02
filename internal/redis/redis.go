package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/gin-starter/gin-starter/internal/config"
	"github.com/gin-starter/gin-starter/pkg/logger"
	"github.com/go-redis/redis/v8"
	"github.com/redisson/go-redisson/v9"
)

var (
	// Client Redis客户端
	Client *redis.Client
	// RedissonClient Redisson客户端
	RedissonClient *redisson.Client
)

// InitRedis 初始化Redis连接
func InitRedis(cfg *config.Config) error {
	// 检查是否启用Redis功能
	if !cfg.Redis.Enabled {
		logger.Info("Redis功能已禁用，跳过初始化")
		return nil
	}

	// 初始化Redis客户端
	Client = redis.NewClient(&redis.Options{
		Addr:         cfg.Redis.GetRedisAddr(),
		Password:     cfg.Redis.Password,
		DB:           cfg.Redis.DB,
		PoolSize:     cfg.Redis.PoolSize,
		MinIdleConns: cfg.Redis.MinIdleConns,
		DialTimeout:  time.Duration(cfg.Redis.DialTimeout) * time.Second,
		ReadTimeout:  time.Duration(cfg.Redis.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Redis.WriteTimeout) * time.Second,
	})

	// 测试连接
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := Client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("Redis连接测试失败: %w", err)
	}

	logger.Info("Redis连接成功")

	// 初始化Redisson客户端
	if cfg.Redisson.Enabled {
		RedissonClient = redisson.NewClient(&redisson.Options{
			Addr:     cfg.Redis.GetRedisAddr(),
			Password: cfg.Redis.Password,
			DB:       cfg.Redis.DB,
		})

		logger.Info("Redisson连接成功")
	}

	return nil
}

// GetClient 获取Redis客户端
func GetClient() *redis.Client {
	return Client
}

// GetRedissonClient 获取Redisson客户端
func GetRedissonClient() *redisson.Client {
	return RedissonClient
}

// Close 关闭Redis连接
func Close() error {
	if Client != nil {
		if err := Client.Close(); err != nil {
			return fmt.Errorf("关闭Redis连接失败: %w", err)
		}
	}

	if RedissonClient != nil {
		if err := RedissonClient.Close(); err != nil {
			return fmt.Errorf("关闭Redisson连接失败: %w", err)
		}
	}

	return nil
}

// Set 设置键值对
func Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return Client.Set(ctx, key, value, expiration).Err()
}

// Get 获取值
func Get(ctx context.Context, key string) (string, error) {
	return Client.Get(ctx, key).Result()
}

// Del 删除键
func Del(ctx context.Context, keys ...string) error {
	return Client.Del(ctx, keys...).Err()
}

// Exists 检查键是否存在
func Exists(ctx context.Context, keys ...string) (int64, error) {
	return Client.Exists(ctx, keys...).Result()
}

// Expire 设置过期时间
func Expire(ctx context.Context, key string, expiration time.Duration) error {
	return Client.Expire(ctx, key, expiration).Err()
}

// TTL 获取剩余过期时间
func TTL(ctx context.Context, key string) (time.Duration, error) {
	return Client.TTL(ctx, key).Result()
}

// Incr 递增
func Incr(ctx context.Context, key string) error {
	return Client.Incr(ctx, key).Err()
}

// IncrBy 按指定值递增
func IncrBy(ctx context.Context, key string, value int64) error {
	return Client.IncrBy(ctx, key, value).Err()
}

// Decr 递减
func Decr(ctx context.Context, key string) error {
	return Client.Decr(ctx, key).Err()
}

// DecrBy 按指定值递减
func DecrBy(ctx context.Context, key string, value int64) error {
	return Client.DecrBy(ctx, key, value).Err()
}

// HSet 设置哈希字段
func HSet(ctx context.Context, key string, values ...interface{}) error {
	return Client.HSet(ctx, key, values...).Err()
}

// HGet 获取哈希字段
func HGet(ctx context.Context, key, field string) (string, error) {
	return Client.HGet(ctx, key, field).Result()
}

// HGetAll 获取所有哈希字段
func HGetAll(ctx context.Context, key string) (map[string]string, error) {
	return Client.HGetAll(ctx, key).Result()
}

// HDel 删除哈希字段
func HDel(ctx context.Context, key string, fields ...string) error {
	return Client.HDel(ctx, key, fields...).Err()
}

// LPush 左推入列表
func LPush(ctx context.Context, key string, values ...interface{}) error {
	return Client.LPush(ctx, key, values...).Err()
}

// RPush 右推入列表
func RPush(ctx context.Context, key string, values ...interface{}) error {
	return Client.RPush(ctx, key, values...).Err()
}

// LPop 左弹出列表
func LPop(ctx context.Context, key string) (string, error) {
	return Client.LPop(ctx, key).Result()
}

// RPop 右弹出列表
func RPop(ctx context.Context, key string) (string, error) {
	return Client.RPop(ctx, key).Result()
}

// LLen 获取列表长度
func LLen(ctx context.Context, key string) (int64, error) {
	return Client.LLen(ctx, key).Result()
}

// SAdd 添加集合元素
func SAdd(ctx context.Context, key string, members ...interface{}) error {
	return Client.SAdd(ctx, key, members...).Err()
}

// SRem 删除集合元素
func SRem(ctx context.Context, key string, members ...interface{}) error {
	return Client.SRem(ctx, key, members...).Err()
}

// SMembers 获取集合所有元素
func SMembers(ctx context.Context, key string) ([]string, error) {
	return Client.SMembers(ctx, key).Result()
}

// SIsMember 检查元素是否在集合中
func SIsMember(ctx context.Context, key string, member interface{}) (bool, error) {
	return Client.SIsMember(ctx, key, member).Result()
}

// ZAdd 添加有序集合元素
func ZAdd(ctx context.Context, key string, score float64, member interface{}) error {
	return Client.ZAdd(ctx, key, &redis.Z{Score: score, Member: member}).Err()
}

// ZRem 删除有序集合元素
func ZRem(ctx context.Context, key string, members ...interface{}) error {
	return Client.ZRem(ctx, key, members...).Err()
}

// ZRange 获取有序集合范围
func ZRange(ctx context.Context, key string, start, stop int64) ([]string, error) {
	return Client.ZRange(ctx, key, start, stop).Result()
}

// ZRevRange 获取有序集合倒序范围
func ZRevRange(ctx context.Context, key string, start, stop int64) ([]string, error) {
	return Client.ZRevRange(ctx, key, start, stop).Result()
}
