package utils

import (
	"context"
	"time"

	"github.com/assaidy/moon"
	"github.com/redis/go-redis/v9"
)

// ConnectToRedis returns a client for addr. An optional db selects the Redis
// database, defaulting to 0.
func ConnectToRedis(addr string, db ...int) *redis.Client {
	index := 0
	if len(db) > 0 {
		index = db[0]
	}

	client := redis.NewClient(&redis.Options{
		Addr: addr,
		DB:   index,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	moon.Assert(client.Ping(ctx).Err() == nil)

	return client
}
