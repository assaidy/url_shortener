package routes

import (
	"github.com/assaidy/moon"
	"github.com/assaidy/moon/handlers/limiter"
	"github.com/assaidy/moon/handlers/pagination"
	"github.com/assaidy/url_shortener/src/handlers"
	"github.com/assaidy/url_shortener/src/specs"
)

func mapShortening(app *moon.App, newLimiter RateLimitingGenerator) {
	app.MapPost("/urls", handlers.CreateUrl,
		moon.WithMiddlewares(
			newLimiter("urls:create", limiter.WithLimit(30), limiter.WithWindow(60)),
			handlers.HasSession,
			handlers.HasCsrf,
		),
		moon.WithApiSpec(specs.CreateUrl),
	)
	app.MapGet("/urls", handlers.GetUrls,
		moon.WithMiddlewares(
			newLimiter("urls:list", limiter.WithLimit(60), limiter.WithWindow(60)),
			handlers.HasSession,
			pagination.New(
				pagination.WithCursor(true),
				pagination.WithLimit(true),
				pagination.WithSort(true),
				pagination.WithAllowedSortKeys([]string{"title", "url", "alias", "created_at", "clicks"}),
				pagination.WithDefaultSort([]pagination.Sort{{Key: "created_at", Order: pagination.OrderDescending}}),
				pagination.WithMaxSortKeys(1),
			),
		),
		moon.WithApiSpec(specs.GetUrls),
	)
	app.MapGet("/urls/:id", handlers.GetOneUrl,
		moon.WithMiddlewares(
			newLimiter("urls:get", limiter.WithLimit(60), limiter.WithWindow(60)),
			handlers.HasSession,
		),
		moon.WithApiSpec(specs.GetOneUrl),
	)
	app.MapPut("/urls/:id", handlers.EditUrl,
		moon.WithMiddlewares(
			newLimiter("urls:update", limiter.WithLimit(30), limiter.WithWindow(60)),
			handlers.HasSession,
			handlers.HasCsrf,
		),
		moon.WithApiSpec(specs.EditUrl),
	)
	app.MapDelete("/urls/:id", handlers.DeleteUrl,
		moon.WithMiddlewares(
			newLimiter("urls:delete", limiter.WithLimit(30), limiter.WithWindow(60)),
			handlers.HasSession,
			handlers.HasCsrf,
		),
		moon.WithApiSpec(specs.DeleteUrl),
	)
}
