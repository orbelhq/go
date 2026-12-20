---
name: orbel-domain
description: Add a business domain to an Orbel Go API (model, params, response, handler, routes, test). Use when the API needs a new kind of thing, such as products or orders.
---

# Add a domain

```bash
orbel make:resource Product name:string price:float in_stock:bool
```

It writes, from the model name in PascalCase and its fields (`string`, `int`, `float`, `bool`):

| File | Holds |
| --- | --- |
| `internal/products/product.go` | `Product`, a plain struct with json tags in snake_case |
| `internal/products/params.go` | `CreateParams` and `UpdateParams`, the bodies with their `validate` tags |
| `internal/products/response.go` | `Response`, the public JSON contract, `NewResponse(product)` and `Example` |
| `internal/products/handler.go` | `Handler` with `List`, `Get`, `Create`, `Update`, `Delete` |
| `internal/products/products_test.go` | An HTTP test of the routes |
| `routes/products.go` | `productRoutes(r, app)`: one line per route, with `.Input(...)` and `.Returns(...)` |

It adds `productRoutes(r, app)` to `V1` in `routes/v1.go`. Run `orbel check` after it.

Design first: `orbel make:api openapi.json` does the same for each `POST /v1/products` of an OpenAPI document in
JSON, with the `validate` tags read from the schema of its body (required fields, types, formats, lengths, enums).
A route of `/v2/...` gets `routes/v2.go` and its `app.Version(2, V2)` line. A domain already in `internal/` is
left as it is.

- A domain never imports another domain: it receives what it needs in its constructor,
  `NewHandler(app.Storage)`.
- Related models hold the id of the other: a post has `UserID int` with `json:"user_id"`; list the posts of a
  user with `h.posts.Paginate(r.Context(), r.Page(), ListParams{UserID: r.Int("user_id")})`.
- Handlers return `NewResponse(model)`, never the model.
