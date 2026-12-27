---
name: orbel-response
description: Shape what an endpoint of an Orbel Go API returns (public JSON, status codes, RFC 9457 errors). Use when writing the return value of a handler, a response or an error.
---

# Shape a response

| Return | Answer |
| --- | --- |
| `NewResponse(model), err` | `200` with `{"data": ...}` |
| `store.MapPage(page, NewResponse), err` (a `store.Page[Response]`) | `200` with `data` and `meta` |
| `orbel.Created[Response]{Body: NewResponse(model)}, err` | `201` with `Location` |
| `orbel.Accepted[Response]{Body: ..., Location: "/v1/exports/9", RetryAfter: 5 * time.Second}, err` | `202`, for work that ends later |
| `orbel.Response[Response]{Status: 203, Body: ...}, err` | another status, or headers |
| `orbel.None{}, err` | `204` |

A handler never returns a model: `Response`, in `internal/<domain>/response.go`, is the public contract, so the
model can change without breaking the clients. `NewResponse` picks the public fields, in `snake_case`, hides the others and
adds the computed ones.

A `GET` answers an `ETag`, and `304` to a matching `If-None-Match`. For a change, the route says `.Precondition()`, and
the handler gives `orbel.Precondition(r, NewResponse)` to the service, then to `Update` or `Delete` of the table: `412`
when `If-Match` names another version. `.RequirePrecondition()` answers `428` to a write without it. A model with a
version of its own shows it with a method of the response, `ResourceVersion() string`: the `200` of an action, such as
`POST /orders/{id}/pay`, then has the new `ETag` too. The handler reads the version of
the client with `orbel.IfMatchVersion[int](r)`, and the use case compares it and refuses with its own error, as
`examples/layered` does.

A `GET` whose answer changes rarely says `.Cache(time.Hour)`: a client uses it for that long without asking again.

# Errors

| Refusal | Answer |
| --- | --- |
| An unknown id, a taken unique value | `404`, `422`, by the table itself |
| A wrong input | `422`, by its `validate` tags: never build it by hand |
| `domain.Refused("Already published.")`, in the model or the service | `409` |
| `domain.NotFound("...")`, in the model or the service | `404` |
| An error of a pure domain, listed by `app.Problems(orbel.ProblemOf[*domain.ClosedError](409), orbel.ProblemIs(domain.ErrStale, 412))` | The status given there |
| `problem.New(403, "...")`, in a handler | The status, for a refusal of HTTP |

The errors of `github.com/orbelhq/go-framework/v2/domain` know no HTTP. Every error is a problem document (RFC 9457). Any
other one answers `500`, is logged, and shows its cause only when `APP_DEBUG=true`.
