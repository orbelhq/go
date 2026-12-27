---
name: orbel-endpoint
description: Add or change an endpoint of an Orbel Go API. Use when adding a route, a handler method, path parameters or a status code.
---

# Add an endpoint

1. The input in `internal/<domain>/params.go`: a struct `PublishParams` with `` ID int `path:"id"` `` and
   `` At string `json:"at" validate:"required,date"` ``.
2. The use case in `service.go`: `func (s *Service) Publish(ctx context.Context, in PublishParams) (Product, error)`.
3. A method in `handler.go`: `func (h *Handler) Publish(r *orbel.Request, in PublishParams) (Response, error)`.
4. The route, in the list of `routes.go`:
   `orbel.Put("/products/{id:int}/publication", handler.Publish).Summary("Publish a product")`. The method gives its input and
   its output to the OpenAPI document.
   A path names a thing, never an action: `PUT` a `publication`, not `POST` to `publish`.
5. A test in `tests/feature/<domain>/<domain>_test.go`, then `orbel check`.

| Read | With |
| --- | --- |
| `{id:int}`, `{key:uuid}`, `{slug}` of the path | A field tagged `path:"id"` |
| `?name=Ada` | A field tagged `query:"name"` |
| A field of the JSON body or of a form | A field tagged `json:"name"` |
| The page, `?page=2&per_page=20` | `r.Page()`, on a route that answers a `store.Page` |
| The session, a header | `r.Session()`, `r.Header.Get("X-Client")` |

A `POST` or a `PATCH` that must not run twice, such as a payment, says `.Idempotent()`: the client sends an
`Idempotency-Key`, and the same key gets the same answer. `orbel make migration idempotency`, then `orbel migrate`, create the
table that it needs: the API does not start without it. Its writes go through `app.Storage()`, with the context of the
request.

A route without input takes `orbel.None`. What a handler returns is in the skill `orbel-response`. Never write to the
response by hand: only a standard `http.Handler` does, such as that of a library of metrics, mounted with
`app.Handle("GET", "/metrics", handler)`. It reads a body of 1 MiB at most, unless it says `.MaxBody(10 << 20)`.
