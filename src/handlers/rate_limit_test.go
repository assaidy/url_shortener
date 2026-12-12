package handlers_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestRateLimitingPerRoute verifies that every rate-limited route rejects the
// first request past its limit with 429.
//
// This test is intentionally serial (it does not call t.Parallel) because each
// case uses the same client IP and shares one app, so the counters must not be
// touched by other requests.
//
// All cases use the same client IP, so a case only reaches its limit without
// hitting 429 earlier if its limiter has a key prefix that does not overlap
// with any other route. The table therefore also guards against two routes
// sharing one counter.
func TestRateLimitingPerRoute(t *testing.T) {
	app, _, _ := setupTestAppWithDB(t, withRateLimiting())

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
