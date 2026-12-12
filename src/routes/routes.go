package routes

import (
	"net"

	"github.com/assaidy/moon"
	"github.com/assaidy/moon/handlers/limiter"
)

type RoutesConfig struct {
	EnableRateLimiting bool
	Storage            limiter.Storage
}

type RateLimitingGenerator func(prefix string, opts ...limiter.Option) moon.Handler

func Map(app *moon.App, cfg RoutesConfig) {
	rateLimiterGenerator := func(prefix string, opts ...limiter.Option) moon.Handler {
		if !cfg.EnableRateLimiting {
			return func(ctx *moon.Context) error {
				return ctx.Next()
			}
		}

		moon.Assert(prefix != "", "rate limiter prefix cannot be empty")

		options := make([]limiter.Option, 0, len(opts)+2)
		options = append(options, opts...)
		options = append(options,
			limiter.WithStorage(cfg.Storage),
			limiter.WithKeyGenerator(func(ctx *moon.Context) (string, error) {
				remote := ctx.GetRemoteAddress()
				host, _, err := net.SplitHostPort(remote)
				if err != nil {
					return remote, nil
				}
				return prefix + ":" + host, nil
			}),
		)

		return limiter.New(options...)
	}

	mapDocs(app)
	mapHealth(app)
	mapAuth(app, rateLimiterGenerator)
	mapShortening(app, rateLimiterGenerator)
	mapRedirection(app, rateLimiterGenerator)
}
