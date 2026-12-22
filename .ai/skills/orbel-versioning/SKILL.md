---
name: orbel-versioning
description: Version the routes of an Orbel Go API and document them. Use when a change would break clients, when adding /v2, or when deprecating a version.
---

# Versions

- The list `v1` of `routes/api.go` is version 1, served under `/v1`: one line per domain, `products.Routes`. A client
  can also send `Accept-Version: 1` on a path without prefix.
- A breaking change goes in a new version: `orbel version new` copies the last list as `v2` and declares it with
  `app.Version(2, v2...)`. Give the domain that breaks a function `RoutesV2` in its façade, and list it in `v2` in place
  of `Routes`. Adding a field or a route is not breaking.
- Deprecate an old version: `orbel version deprecate -sunset=2027-07-01 1` writes `app.Deprecate(1, since,
  sunset)` next to it; its responses carry the `Deprecation` and `Sunset` headers.
- When `API` goes over 8 statements, move the lines of the versions to a function `versions(app)` that it calls.

# Documentation

- `orbel openapi -output=openapi.json` writes the OpenAPI 3.1 document; with `APP_DEBUG=true`,
  http://localhost:8000/docs shows it and lets you try the routes.
- The typed handler gives the input and the output of a route. `.Summary("...")` names the operation and
  `.Returns(Example)` gives an example response (`.Returns([]Response{Example})` for a page).
