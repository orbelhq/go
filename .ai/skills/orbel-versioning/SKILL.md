---
name: orbel-versioning
description: Version the routes of an Orbel Go API and document them. Use when a change would break clients, when adding /v2, or when deprecating a version.
---

# Versions

- The function `Routes` of each domain, or its `Module`, is version 1, served under `/v1` without a line to write. A
  client can also send `Accept-Version: 1` on a path without a prefix. A rule of a proxy that matches `/v1/...` does not see
  that request: guard the routes in the API, or remove `Accept-Version` at the proxy.
- A breaking change goes in a new version: `orbel version new` writes `app.Versions(2)` in `bootstrap/app.go`, and every
  domain answers under `/v2` as under `/v1`. Give the domain that breaks a function `RoutesV2`, or `ModuleV2`, with all its
  routes, then run `go generate ./...`. Adding a field or a route is not breaking.
- A domain that must leave version 2 has a `RoutesV2` that returns `nil`. `orbel routes` names an entry whose version is not
  open yet: nobody can call it.
- Deprecate an old version: `orbel version deprecate --sunset=2027-07-01 1` writes `app.Deprecate(1, since,
  sunset)` after `app.Versions(2)`; its responses carry the `Deprecation` and `Sunset` headers.

# Documentation

- `orbel openapi --output=openapi.json` writes the OpenAPI 3.1 document; with `APP_DEBUG=true`,
  http://localhost:8000/docs shows it and lets you try the routes.
- The typed handler gives the input and the output of a route, and `.Summary("...")` names the operation.
