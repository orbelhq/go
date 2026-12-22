---
name: orbel-endpoint
description: Add or change an endpoint of an Orbel Go API. Use when adding a route, a handler method, path parameters or a status code.
---

# Add an endpoint

1. The input, if any, in `internal/<domain>/application/params.go`: a struct `PublishParams` with an `At string` field
   tagged `json:"at" validate:"required,date"`.
2. The rule in the `Service` of the domain, `internal/<domain>/application/service.go`: `func (s *Service)
   Publish(ctx context.Context, id int, params PublishParams) (domain.Product, error)`.
3. One typed handler in `internal/<domain>/interfaces/handler.go`:
   `func (h *Handler) Publish(r *orbel.Request, params application.PublishParams) (Response, error)`.
4. One route in the function of the domain, in `routes/v1.go`:
   `orbel.Post(r, "/products/{id}/publish", product.Publish).Summary("Publish a product").Returns(products.Example)`. The handler gives the input and the output to the OpenAPI document.
5. A test in `tests/feature/<domain>_test.go`, then `orbel check`.

| Read | With |
| --- | --- |
| `{id}` of the path | `r.ID()` (it panics on a route without `{id}`) |
| Another integer of the path, `{user_id}` | `r.Int("user_id")` |
| A text parameter, `{slug}` | `r.PathValue("slug")` |
| The validated body, or query of a `GET` | the second argument of the handler; `orbel.None` for no input |
| The page, `?page=2&per_page=20` | `r.Page()` |

| Return | Answer |
| --- | --- |
| `NewResponse(model), err` | `200` with `{"data": ...}` |
| `store.MapPage(page, NewResponse), err` (a `store.Page[Response]`) | `200` with `data` and `meta` |
| `orbel.Created(r.Location(model.ID), NewResponse(model)), nil` (a `*orbel.Response`) | `201` with `Location` |
| `orbel.None{}, err` | `204` |
| `Response{}, problem.New(409, "Already published.")` | an RFC 9457 problem |

An unknown id answers `404` by itself from the store. A `GET` answers an `ETag` (and `304` to a matching
`If-None-Match`); before a change, `r.CheckPrecondition(NewResponse(current))` answers `412` when `If-Match` names
another version. Never write to the response by hand.
