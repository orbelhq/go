---
name: orbel-sessions
description: Sign clients in and protect routes in an Orbel Go API (Bearer sessions, cookie and CSRF, rate limit). Use when adding a login, a logout or a private route.
---

# Sessions

The handlers of sign-in live in the interface layer of a domain, `internal/auth/interfaces`, and check
the credentials through the `Service` of `internal/auth/application`:

```go
// Create answers POST /v1/sessions: a session for the account of the credentials, 401 otherwise.
func (h *Handler) Create(r *orbel.Request, params application.Credentials) (*orbel.Response, error) {
	account, err := h.service.SignIn(r.Context(), params)
	if err != nil {
		return nil, err
	}

	session, err := h.sessions.Start(r.Context(), application.Session{AccountID: account.ID, Name: account.Name})
	if err != nil {
		return nil, err
	}

	return &orbel.Response{Status: http.StatusCreated, Body: SessionResponse{Token: session.Token()}}, nil
}
```

`h.sessions` is `app.Sessions()`: `authRoutes` in `routes/v1.go` calls the façade, `auth.NewHandler(app.Storage(),
app.Sessions())`, which gives it to `interfaces.NewHandler` with the service.

- Check the credentials against a stored hash, never a password in clear: `bcrypt.CompareHashAndPassword` of
  `golang.org/x/crypto/bcrypt`. A wrong email and a wrong password answer the same `401`, with the same message.
- What a session holds, `application.Session`, is a struct of its own: an id and a name, never the account nor its hash.
- `.RequireSession()` on a route answers `401` without `Authorization: Bearer <token>`; the handler reads the
  session with `r.Session().Decode(&signedIn)`. Logout: `h.sessions.End(r.Context(), r.Session())`.
- Tokens are opaque; only their SHA-256 is stored, in the cache, for `SESSION_LIFETIME` seconds.
- For a browser, `SESSION_COOKIE=true`: answer with `.WithCookie(h.sessions.Cookie(session))` on the
  `*orbel.Response` and return `session.CSRFToken()`; the browser sends it in `X-CSRF-Token` on every `POST`, `PUT`,
  `PATCH` and `DELETE`. Remove it on logout with `.WithCookie(h.sessions.ExpiredCookie())`.
- Rate limit: `app.Use(app.Throttle("api", 60, time.Minute))` in `routes/api.go` answers `429`; a stricter one on
  a route: `.Use(app.Throttle("login", 5, time.Minute))`. Behind a load balancer, `TRUSTED_PROXIES=10.0.0.0/8` in
  `.env` counts each client by its address from `X-Forwarded-For`.
- Browsers of other origins: `app.Use(orbel.CORS("https://app.example.com"))`; `orbel.CORS("*")` opens the API to
  every site.
