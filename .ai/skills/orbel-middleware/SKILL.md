---
name: orbel-middleware
description: Add behaviour around the requests of an Orbel Go API (CORS, rate limit, cache, a middleware of your own). Use when a browser app calls the API, when limiting clients, caching a result or writing a middleware.
---

# Middlewares

| Scope | Where |
| --- | --- |
| Every route | `app.Use(...)` in `routes/api.go`, the first one outermost |
| Some routes | `r.Use(...)` on their router, where their routes are, in `internal/<domain>/interfaces/routes.go` |

- Rate limit: `app.Throttle("api", 60, time.Minute)` answers `429` with `Retry-After`; a stricter one for a sign-in:
  `app.Throttle("login", 5, time.Minute)`. Behind a load balancer, `TRUSTED_PROXIES=10.0.0.0/8` in `.env` counts each
  client by its address from `X-Forwarded-For`.
- Browsers of other origins: `orbel.CORS("https://app.example.com")`; `orbel.CORS("*")` opens the API to every site. When
  that site signs in with the cookie, `orbel.CORSWithCredentials("https://app.example.com")`.

# Write one

A middleware is a standard `func(next http.Handler) http.Handler`, in a file of `routes/`, such as
`routes/require_client.go`:

```go
// RequireClient refuses a request that does not name its client.
func RequireClient(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Client") != "" {
			next.ServeHTTP(w, r)

			return
		}

		refused := problem.New(http.StatusForbidden, "Name your client in X-Client.")
		w.Header().Set("Content-Type", "application/problem+json")
		w.WriteHeader(refused.Status)
		_ = json.NewEncoder(w).Encode(refused.Document())
	})
}
```

It keeps no state between requests. A test covers the refused and the accepted request, then `orbel check`.

# Cache

`cache.Remember(ctx, app.Cache(), "stats.total", 5*time.Minute, count)` gives the value of the key, or that of
`count(ctx)`, then kept. `orbel cache clear` empties it, the sessions and the rate limits included.
