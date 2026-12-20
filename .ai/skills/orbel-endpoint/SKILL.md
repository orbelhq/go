---
name: orbel-endpoint
description: Add or change an endpoint of an Orbel Go API. Use when adding a route, a handler method, path parameters or a status code.
---

# Add an endpoint

1. One route in `routes/<domain>.go`, chained: `r.Post("/products/{id}/publish", product.Publish).Summary("Publish
   a product").Rules(orbel.Rules{...}).Returns(products.Example)`.
2. One method on the handler: `func (h *Handler) Publish(r *orbel.Request) (any, error)`.
3. A test in `internal/<domain>/<domain>_test.go`, then `orbel check`.

| Read | With |
| --- | --- |
| `{id}` of the path | `r.ID()` |
| Another integer of the path, `{user_id}` | `r.Int("user_id")` |
| A text parameter, `{slug}` | `r.PathValue("slug")` |
| The validated body, or query of a GET | `r.Input()`, `r.Input().String("name")`, `.Int`, `.Bool`, `.File` |
| The page, `?page=2&per_page=20` | `r.Page()` |

| Return | Answer |
| --- | --- |
| `Resource(model), err` | `200`, or `201` with `Location` for a `POST` |
| `orbel.Collection(page, Resource), err` | `200` with `data` and `meta` |
| `nil, err` | `204` |
| `nil, problem.New(409, "Already published.")` | an RFC 9457 problem |

An unknown id answers `404` by itself from the repository. Never write to the response by hand.
