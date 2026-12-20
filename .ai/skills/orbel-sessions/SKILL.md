---
name: orbel-sessions
description: Sign clients in and protect routes in an Orbel Go API (Bearer sessions, cookie and CSRF, rate limit). Use when adding a login, a logout or a private route.
---

# Sessions

```go
r.Post("/sessions", func(r *orbel.Request) (any, error) {
	// check the credentials first
	session, err := app.Sessions.Start(r.Context(), orbel.JSON{"user_id": user.ID})

	return SessionResponse{Token: session.Token}, err
})
r.Get("/me", me).RequireSession()
```

`SessionResponse` is a struct of the domain with a `Token string` field tagged `json:"token"`.

- Check the credentials against a stored hash, never a password in clear: `bcrypt.CompareHashAndPassword` of
  `golang.org/x/crypto/bcrypt`. A wrong email and a wrong password answer the same `401`, with the same message.

- `.RequireSession()` answers `401` without `Authorization: Bearer <token>`; the handler reads
  `r.Session().Data`. Logout: `app.Sessions.End(r.Context(), r.Session().Token)`.
- Tokens are opaque; only their SHA-256 is stored, in the cache, for `SESSION_LIFETIME` seconds.
- For a browser, `SESSION_COOKIE=true`: give the cookie with `r.SetCookie(app.Sessions.Cookie(session))` and
  return `session.CSRF()`; the browser sends it in `X-CSRF-Token` on every `POST`, `PUT`, `PATCH` and `DELETE`.
  Remove it on logout with `r.SetCookie(app.Sessions.Cookie(nil))`.
- Rate limit: `app.Use(app.Throttle(60, time.Minute))` in `routes/api.go` answers `429`. Behind a load balancer,
  `TRUSTED_PROXIES=10.0.0.0/8` in `.env` counts each client by its address from `X-Forwarded-For`.
- Browsers of other origins: `app.Use(orbel.CORS("https://app.example.com"))`.
