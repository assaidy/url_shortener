package routes

import (
	"github.com/assaidy/moon"
	"github.com/assaidy/moon/handlers/limiter"
	"github.com/assaidy/moon/handlers/pagination"
	"github.com/assaidy/url_shortener/src/handlers"
	"github.com/assaidy/url_shortener/src/specs"
)

// redirectionPagination is shared by both redirection listing routes, which use
// the same pagination and sorting policy.
var redirectionPagination = pagination.New(
	pagination.WithCursor(true),
	pagination.WithLimit(true),
	pagination.WithSort(true),
	pagination.WithAllowedSortKeys([]string{"created_at", "os", "platform"}),
	pagination.WithDefaultSort([]pagination.Sort{{Key: "created_at", Order: pagination.OrderDescending}}),
	pagination.WithMaxSortKeys(1),
)

func mapRedirection(app *moon.App, newLimiter RateLimitingGenerator) {
	app.MapGet("/r/:alias", handlers.Redirect,
		moon.WithMiddlewares(newLimiter("redirect:resolve", limiter.WithLimit(120), limiter.WithWindow(60))),
		moon.WithApiSpec(specs.Redirect),
	)
	app.MapGet("/redirections", handlers.GetRedirections,
		moon.WithMiddlewares(
			newLimiter("redirections:list", limiter.WithLimit(60), limiter.WithWindow(60)),
			handlers.HasSession,
			redirectionPagination,
		),
		moon.WithApiSpec(specs.GetRedirections),
	)
	app.MapGet("/redirections/:id", handlers.GetOneRedirection,
		moon.WithMiddlewares(
			newLimiter("redirections:get", limiter.WithLimit(60), limiter.WithWindow(60)),
			handlers.HasSession,
		),
		moon.WithApiSpec(specs.GetOneRedirection),
	)
	app.MapGet("/redirections/urls/:id", handlers.GetUrlRedirections,
		moon.WithMiddlewares(
			newLimiter("redirections:urls", limiter.WithLimit(60), limiter.WithWindow(60)),
			handlers.HasSession,
			redirectionPagination,
		),
		moon.WithApiSpec(specs.GetUrlRedirections),
	)
}
