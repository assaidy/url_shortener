package routes

import (
	"net"

	"github.com/assaidy/moon"
	"github.com/assaidy/moon/handlers/limiter"
	"github.com/assaidy/moon/handlers/skip"
	"github.com/redis/go-redis/v9"
)

func Map(app *moon.App) {
	if EnableRateLimiting {
		app.OnPreServerStart(func(dependencies *moon.DependencyContainer) {
			limiterStorage.SetClient(dependencies.Get[*redis.Client]())
		})
		app.OnPreTest(func(dependencies *moon.DependencyContainer) {
			limiterStorage.SetClient(dependencies.Get[*redis.Client]())
		})
	}

	mapDocs(app)
	mapHealth(app)
	mapAuth(app)
	mapShortening(app)
	mapRedirection(app)
}

var (
	EnableRateLimiting = true
	limiterStorage     = limiter.NewRedisStorage()
)

// newLimiter builds a rate limiter for one route. prefix namespaces the Redis
// keys so limiters on different routes never share counters. The key is the
// client's IP address, prefixed with the route prefix.
func newLimiter(prefix string, opts ...limiter.Option) moon.Handler {
	moon.Assert(prefix != "", "rate limiter prefix cannot be empty")

	options := make([]limiter.Option, 0, len(opts)+2)
	options = append(options, opts...)
	options = append(options,
		limiter.WithStorage(limiterStorage),
		limiter.WithKeyGenerator(func(ctx *moon.Context) (string, error) {
			remote := ctx.GetRemoteAddress()
			clientIp := remote
			host, _, err := net.SplitHostPort(remote)
			if err == nil {
				clientIp = host
			}
			return prefix + ":" + clientIp, nil
		}),
	)

	return skip.New(limiter.New(options...), func(ctx *moon.Context) bool {
		return !EnableRateLimiting
	})
}
