---
name: orbel-versioning
description: Version the routes of an Orbel Go API and document them. Use when a change would break clients, when adding /v2, or when deprecating a version.
---

# Versions

- `app.Version(1, products.Routes(app))` in `bootstrap/routes.go` is version 1, served under `/v1`: the routes of each domain. A
  client can also send `Accept-Version: 1` on a path without a prefix. A rule of a proxy that matches `/v1/...` does not see
  that request: guard the routes in the API, or remove `Accept-Version` at the proxy.
- A breaking change goes in a new version: `orbel version new` copies the domains of the last one in `app.Version(2, ...)`.
  Give the domain that breaks a function `RoutesV2`, and list it there in place of `Routes`. Adding a field or a route is
  not breaking.
- Deprecate an old version: `orbel version deprecate --sunset=2027-07-01 1` writes `app.Deprecate(1, since,
  sunset)` next to it; its responses carry the `Deprecation` and `Sunset` headers.

# Documentation

- `orbel openapi --output=openapi.json` writes the OpenAPI 3.1 document; with `APP_DEBUG=true`,
  http://localhost:8000/docs shows it and lets you try the routes.
- The typed handler gives the input and the output of a route, and `.Summary("...")` names the operation.
