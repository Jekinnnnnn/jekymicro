package connect

import (
	"context"
	"time"

	cfg "github.com/jekymicro/jekymicro/submodule/pkg/config"

	"github.com/redis/go-redis/v9"
)

const (
	Repeated_Times    = 5   //次数
	Repeated_Interval = 200 //毫秒

	Default_Time = time.Duration(-1) * time.Second
)

// Rdb redis client
var Rdb *redis.Client

func InitRedis(data cfg.RedisConfig) error {
	con, err := NewRedis(data)
	if err != nil {
		return err
	}
	Rdb = con
	return nil
}

func NewRedis(data cfg.RedisConfig) (*redis.Client, error) {
	con := redis.NewClient(&redis.Options{
		PoolSize:     data.PoolSize, // 连接池最大socket连接数，默认为4倍CPU数， 4 * runtime.NumCPU
		Addr:         data.Addr,
		Password:     data.Password,
		DB:           data.DbIndex,    // redis数据库index
		DialTimeout:  5 * time.Second, // 连接建立超时时间，默认5秒。
		ReadTimeout:  3 * time.Second, // 读超时，默认3秒， -1表示取消读超时
		WriteTimeout: 3 * time.Second, // 写超时，默认等于读超时
	})
	_, err := con.Ping(context.TODO()).Result()
	if err != nil {
		return nil, err
	}
	return con, nil
}

func GetRedisClient() *redis.Client {
	return Rdb
}
