// pkg/redis.go
package pkg

import (
    "context"
    "github.com/redis/go-redis/v9"
)

func InitRedis(addr, password string, db int) *redis.Client {
    rdb := redis.NewClient(&redis.Options{
        Addr:     addr,
        Password: password,
        DB:       db,
    })
    // optional ping
    _ = rdb.Ping(context.Background()).Err()
    return rdb
}
