package utils

import (
	"context"
	"database/sql"
	"time"

	"github.com/assaidy/moon"
	_ "github.com/lib/pq"
)

func ConnectToPostgres(url string) *sql.DB {
	pool, err := sql.Open("postgres", url)
	moon.Assert(err == nil, err)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	moon.Assert(pool.PingContext(ctx) == nil)

	pool.SetMaxOpenConns(25)
	pool.SetMaxIdleConns(5)
	pool.SetConnMaxLifetime(5 * time.Minute)
	pool.SetConnMaxIdleTime(1 * time.Minute)

	return pool
}
