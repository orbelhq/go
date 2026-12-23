---
name: orbel-sessions
description: Sign clients in and protect routes in an Orbel Go API (Bearer sessions, cookie and CSRF, rate limit). Use when adding a login, a logout or a private route.
---

# Sessions

The handlers of sign-in live in a domain, `internal/auth`, and check the credentials through its `Service`:

```go
// Create answers POST /v1/sessions: a session for the account of the credentials, 401 otherwise.
func (h *Handler) Create(r *orbel.Request, in Credentials) (orbel.Response[SessionResponse], error) {
	account, err := h.service.SignIn(r.Context(), in)
	if err != nil {
		return orbel.Response[SessionResponse]{}, err
	}

	session, err := h.sessions.Start(r.Context(), SignedIn{AccountID: account.ID, Name: account.Name})
	if err != nil {
		return orbel.Response[SessionResponse]{}, err
	}

	answer := SessionResponse{Token: session.Token()}

	return orbel.Response[SessionResponse]{Status: http.StatusCreated, Body: answer}, nil
}
```

`h.sessions` is `app.Sessions()`, which `Routes` gives to the handler with the service:
`NewHandler(NewService(app.Storage()), app.Sessions())`.

- Check the credentials against a stored hash, never a password in clear: `bcrypt.CompareHashAndPassword` of
  `golang.org/x/crypto/bcrypt`. A wrong email and a wrong password answer the same `401`, with the same message.
- What a session holds, `SignedIn`, is a struct of its own: an id and a name, never the account nor its hash.
- `.RequireSession()` on a route or a group answers `401` without `Authorization: Bearer <token>`; the handler reads the
  session with `r.Session().Decode(&signedIn)`. Logout: `h.sessions.End(r.Context(), r.Session())`.
- Tokens are opaque; only their SHA-256 is stored, in the cache, for `SESSION_LIFETIME` seconds.
- For a browser, `SESSION_COOKIE=true`: answer with `.WithCookie(h.sessions.Cookie(session))` on the
  `orbel.Response` and return `session.CSRFToken()`; the browser sends it in `X-CSRF-Token` on every `POST`, `PUT`,
  `PATCH` and `DELETE`. Remove it on logout with `.WithCookie(h.sessions.ExpiredCookie())`.
- Rate limit of the sign-in, and browsers of other origins: skill `orbel-middleware`.
