package routes

import (
	"github.com/assaidy/moon"
	"github.com/assaidy/moon/handlers/limiter"
	"github.com/assaidy/url_shortener/src/handlers"
	"github.com/assaidy/url_shortener/src/specs"
)

func mapAuth(app *moon.App, newLimiter RateLimitingGenerator) {
	app.MapPost("/auth/register", handlers.Register,
		moon.WithMiddlewares(newLimiter("auth:register", limiter.WithLimit(5), limiter.WithWindow(60))),
		moon.WithApiSpec(specs.Register),
	)
	app.MapPost("/auth/login", handlers.Login,
		moon.WithMiddlewares(newLimiter("auth:login", limiter.WithLimit(5), limiter.WithWindow(60))),
		moon.WithApiSpec(specs.Login),
	)
	app.MapPost("/auth/logout", handlers.Logout,
		moon.WithMiddlewares(
			newLimiter("auth:logout", limiter.WithLimit(30), limiter.WithWindow(60)),
			handlers.HasSession,
		),
		moon.WithApiSpec(specs.Logout),
	)
	app.MapPut("/auth/usernames", handlers.EditUsername,
		moon.WithMiddlewares(
			newLimiter("auth:usernames", limiter.WithLimit(10), limiter.WithWindow(60)),
			handlers.HasSession,
			handlers.HasCsrf,
		),
		moon.WithApiSpec(specs.EditUsername),
	)
	app.MapPut("/auth/passwords", handlers.EditPassword,
		moon.WithMiddlewares(
			newLimiter("auth:passwords", limiter.WithLimit(10), limiter.WithWindow(60)),
			handlers.HasSession,
			handlers.HasCsrf,
		),
		moon.WithApiSpec(specs.EditPassword),
	)
	app.MapGet("/auth/me", handlers.GetAccount,
		moon.WithMiddlewares(
			newLimiter("auth:me:get", limiter.WithLimit(60), limiter.WithWindow(60)),
			handlers.HasSession,
		),
		moon.WithApiSpec(specs.GetAccount),
	)
	app.MapDelete("/auth/me", handlers.DeleteAccount,
		moon.WithMiddlewares(
			newLimiter("auth:me:delete", limiter.WithLimit(5), limiter.WithWindow(60)),
			handlers.HasSession,
			handlers.HasCsrf,
		),
		moon.WithFlags(handlers.FlagDeleteAccount),
		moon.WithApiSpec(specs.DeleteAccount),
	)
}
