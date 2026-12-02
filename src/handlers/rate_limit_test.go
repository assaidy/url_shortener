package handlers_test

import (
	"net/http"
	"testing"

	"github.com/assaidy/moon"
	"github.com/assaidy/url_shortener/src/routes"
	auth_service "github.com/assaidy/url_shortener/src/services/auth"
	postgres_service "github.com/assaidy/url_shortener/src/services/postgres"
	redirection_service "github.com/assaidy/url_shortener/src/services/redirection"
	redis_service "github.com/assaidy/url_shortener/src/services/redis"
	shortening_service "github.com/assaidy/url_shortener/src/services/shortening"
	"github.com/stretchr/testify/require"
)

// setupRateLimitedTestApp mirrors setupTestAppWithDB, but keeps rate limiting
// enabled. setupTestAppWithDB cannot be reused here because it disables rate
// limiting before mapping the routes, which also skips registering the hooks
// that give the limiter its Redis client.
func setupRateLimitedTestApp(t *testing.T) *moon.App {
	t.Helper()

	postgresUrl := setupTestDB(t)
	redisAddress, redisDb := setupTestRedisDB(t)

	logs := newLogRecorder()
	app := moon.New(
		moon.WithLogger(logs.Logger()),
		moon.WithRequestLogging(false),
	)
	app.AddDependency(logs.Logger())

	app.AddService(postgres_service.New(postgresUrl))
	app.AddService(redis_service.New(redisAddress, redisDb))
	app.AddService(auth_service.New())
	app.AddService(shortening_service.New())
	app.AddService(redirection_service.New())

	routes.EnableRateLimiting = true
	routes.Map(app)

	require.NoError(t, app.StartServices())
	t.Cleanup(app.StopServices)

	return app
}

// TestRateLimitingPerRoute verifies that every rate-limited route rejects the
// first request past its limit with 429.
//
// This test is intentionally serial (it does not call t.Parallel): it toggles
// the package-level routes.EnableRateLimiting flag, which every app in this
// package observes on every request. Running it alongside parallel tests would
// enable rate limiting for their requests and make them flaky.
//
// All cases use the same client IP, so a case only reaches its limit without
// hitting 429 earlier if its limiter has a key prefix that does not overlap
// with any other route. The table therefore also guards against two routes
// sharing one counter.
func TestRateLimitingPerRoute(t *testing.T) {
	routes.EnableRateLimiting = true
	defer func() { routes.EnableRateLimiting = false }()

	app := setupRateLimitedTestApp(t)

	const dummyID = "0192f7a0-0000-7000-8000-000000000000"

	cases := []struct {
		name   string
		method string
		path   string
		body   []byte
		limit  int
	}{
		{"auth register", http.MethodPost, "/auth/register", []byte(`{}`), 5},
		{"auth login", http.MethodPost, "/auth/login", []byte(`{}`), 5},
		{"auth logout", http.MethodPost, "/auth/logout", nil, 30},
		{"auth usernames", http.MethodPut, "/auth/usernames", []byte(`{}`), 10},
		{"auth passwords", http.MethodPut, "/auth/passwords", []byte(`{}`), 10},
		{"auth me get", http.MethodGet, "/auth/me", nil, 60},
		{"auth me delete", http.MethodDelete, "/auth/me", nil, 5},
		{"urls create", http.MethodPost, "/urls", []byte(`{}`), 30},
		{"urls list", http.MethodGet, "/urls", nil, 60},
		{"urls get", http.MethodGet, "/urls/" + dummyID, nil, 60},
		{"urls update", http.MethodPut, "/urls/" + dummyID, []byte(`{}`), 30},
		{"urls delete", http.MethodDelete, "/urls/" + dummyID, nil, 30},
		{"redirect resolve", http.MethodGet, "/r/missing-alias", nil, 120},
		{"redirections list", http.MethodGet, "/redirections", nil, 60},
		{"redirections get", http.MethodGet, "/redirections/" + dummyID, nil, 60},
		{"redirections urls", http.MethodGet, "/redirections/urls/" + dummyID, nil, 60},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for i := 1; i <= tc.limit; i++ {
				resp := doRequest(t, app, tc.method, tc.path, tc.body)
				require.NotEqual(t, http.StatusTooManyRequests, resp.StatusCode,
					"request %d/%d was rate limited before the limit was reached", i, tc.limit)
			}

			resp := doRequest(t, app, tc.method, tc.path, tc.body)
			requireError(t, resp, http.StatusTooManyRequests, "too_many_requests")
		})
	}
}
