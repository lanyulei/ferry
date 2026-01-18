package redis

import (
	"ferry/tools/config"
	"time"

	"github.com/go-redis/redis"
	"github.com/go-redsync/redsync/v4"
	"github.com/go-redsync/redsync/v4/redis/goredis"
)

var (
	Client  *redis.Client
	Redsync *redsync.Redsync
)

// InitRedis 初始化Redis客户端
func InitRedis() {
	// 解析Redis配置
	addr := config.RedisConfig.Addr
	pwd := config.RedisConfig.Pwd
	db := config.RedisConfig.DB

	// 如果没有配置host，则从URL解析
	if addr == "" {
		// 这里可以添加URL解析逻辑
		// 简化处理，直接使用默认配置
		addr = "localhost:6379"
	}

	// 创建Redis客户端
	Client = redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: pwd,
		DB:       db,
	})

	// 测试连接
	_, err := Client.Ping().Result()
	if err != nil {
		panic(err)
	}

	// 创建Redsync实例
	pool := goredis.NewPool(Client)
	Redsync = redsync.New(pool)
}

// GetClient 获取Redis客户端
func GetClient() *redis.Client {
	if Client == nil {
		InitRedis()
	}
	return Client
}

// GetRedsync 获取Redsync实例
func GetRedsync() *redsync.Redsync {
	if Redsync == nil {
		InitRedis()
	}
	return Redsync
}

// Lock 分布式锁接口
type Lock interface {
	Lock() error
	Unlock() (bool, error)
}

// NewLock 创建分布式锁
func NewLock(key string, expiry time.Duration) Lock {
	return GetRedsync().NewMutex(key, redsync.WithExpiry(expiry))
}
