---
name: orbel-domain
description: Add a business domain to an Orbel Go API (model, params, Service, handlers, response, routes, test). Use when the API needs a new kind of thing, such as products or orders.
---

# Add a domain

```bash
orbel make resource Product name:string price:float in_stock:bool
```

It writes the two layers of the domain, from the model name in PascalCase and its fields (`string`, `int`,
`float`, `bool`):

| File | Layer | Holds |
| --- | --- | --- |
| `internal/products/product.go` | application | `Product`, a plain struct with json tags in snake_case |
| `internal/products/params.go` | application | `CreateParams` and `UpdateParams`, with their `validate` tags |
| `internal/products/service.go` | application | `Service`, the façade: `List`, `Find`, `Create`, `Update`, `Delete` |
| `internal/products/productsapi/handler.go` | interface | `Handler`: the typed handlers of the routes |
| `internal/products/productsapi/response.go` | interface | `Response`, the public JSON, `NewResponse` and `Example` |
| `internal/products/productsapi/products_test.go` | interface | The HTTP tests of the routes |
| `routes/products.go` | contract | `productRoutes(r, app)`: one line per route |

It adds `productRoutes(r, app)` to `V1` in `routes/v1.go`. Run `orbel check` after it.

Design first: `orbel make api openapi.json` does the same for each `POST /v1/products` of an OpenAPI document in
JSON, with the `validate` tags read from the schema of its body. A domain already in `internal/` is left as it is.

- The interface layer calls the `Service`; the application layer never imports `net/http` nor `orbel`
  (`depguard` refuses it).
- Another domain reaches products through `*products.Service`, received in its constructor:
  `orders.NewService(storage, catalog)`. It never imports `productsapi`, nor reads the table `products`.
- Related models hold the id of the other: a post has `UserID int` with `json:"user_id"`; the `Service` of posts
  lists those of a user with `s.table.Paginate(ctx, page, filter{UserID: userID})`.
- A business rule lives in the `Service`, never in a handler: a handler reads the request, calls the `Service`
  and answers its `Response`.
