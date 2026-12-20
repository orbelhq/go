---
name: orbel-versioning
description: Version the routes of an Orbel Go API and document them. Use when a change would break clients, when adding /v2, or when deprecating a version.
---

# Versions

- `routes/v1.go` declares version 1, served under `/v1`: one line per domain, `productRoutes(r, app)`. A client
  can also send `Accept-Version: 1` on a path without prefix.
- A breaking change goes in a new version: `routes/v2.go` with `func V2(r *orbel.Router, app *orbel.App)`, and
  `app.Version(2, V2)` in `routes/api.go`. Adding a field or a route is not breaking.
- Deprecate an old version next to it: `app.Deprecate(1, since, sunset)`, two `time.Time` such as
  `time.Date(2027, time.July, 1, 0, 0, 0, 0, time.UTC)`, adds `Deprecation` and `Sunset` headers to its responses.

# Documentation

- `orbel openapi --output=openapi.json` writes the OpenAPI 3.1 document; with `APP_DEBUG=true`,
  http://localhost:8000/docs shows it and lets you try the routes.
- `.Summary("...")` names an operation, `.Input(products.CreateParams{})` documents its input,
  `.Returns(products.Example)` its response (`.Returns([]products.Response{products.Example})` for a page).
