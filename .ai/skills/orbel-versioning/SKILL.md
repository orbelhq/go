---
name: orbel-versioning
description: Version the routes of an Orbel Go API and document them. Use when a change would break clients, when adding /v2, or when deprecating a version.
---

# Versions

- `routes/v1.go` declares version 1, served under `/v1`: one line per domain in the list `v1Routes`,
  then the function of each, `productRoutes`. A client can also send `Accept-Version: 1` on a path without prefix.
- A breaking change goes in a new version: `orbel version new` writes `routes/v2.go`, whose list names the functions of
  the last version until it breaks one, and declares it in `routes/api.go` with `app.Version(2, V2)`. Adding a field or a route is not breaking.
- Deprecate an old version: `orbel version deprecate -sunset=2027-07-01 1` writes `app.Deprecate(1, since,
  sunset)` next to it; its responses carry the `Deprecation` and `Sunset` headers.

# Documentation

- `orbel openapi -output=openapi.json` writes the OpenAPI 3.1 document; with `APP_DEBUG=true`,
  http://localhost:8000/docs shows it and lets you try the routes.
- The typed handler gives the input and the output of a route. `.Summary("...")` names the operation and
  `.Returns(products.Example)` gives an example response (`.Returns([]products.Response{products.Example})`
  for a page).
