---
name: orbel-domain
description: Add a business domain to an Orbel Go API (model, params, Service, handlers, response, routes, test). Use when the API needs a new kind of thing, such as products or orders.
---

# Add a domain

```bash
orbel make resource Product name:string price:float in_stock:bool
```

It writes the façade and the four layers of the domain, from the model name in PascalCase and its fields
(`string`, `int`, `float`, `bool`):

| File | Layer | Holds |
| --- | --- | --- |
| `internal/products/products.go` | façade | `NewHandler`, `NewService`, and the names other code uses |
| `internal/products/interfaces/handler.go` | interface | `Handler`: the typed handlers of the routes |
| `internal/products/interfaces/response.go` | interface | `Response`, the public JSON, `NewResponse` and `Example` |
| `internal/products/application/service.go` | application | `Service`: `List`, `Find`, `Create`, `Update`, `Delete` |
| `internal/products/application/params.go` | application | `CreateParams` and `UpdateParams`, with their `validate` tags |
| `internal/products/domain/product.go` | domain | `Product`, a plain struct with json tags in snake_case |
| `internal/products/infrastructure/table.go` | infrastructure | `NewTable`, the table `products` |
| `routes/products.go` | contract | `productRoutes`: one line per route |
| `tests/feature/products/products_test.go` | test | The HTTP tests of the routes, with the names of the façade |

It adds `productRoutes` to the list `v1Routes` in `routes/v1.go`, one line per domain. The core that `go.mod` requires still
writes the test beside the façade: until the next one, move it to `tests/feature/products/`. Run `orbel check` after it.

Design first: `orbel make api openapi.json` does the same for each `POST /v1/products` of an OpenAPI document in
JSON, with the `validate` tags read from the schema of its body. A domain already in `internal/` is left as it is.

- The interface layer calls the `Service`; the application, domain and infrastructure layers never import
  `net/http` nor `orbel` (`depguard` refuses it).
- Another domain reaches products through `*products.Service`, received in its constructor:
  `orders.NewService(storage, catalog)`. It never imports a layer of products, nor reads the table `products`.
- Related models hold the id of the other: a post has `UserID int` with `json:"user_id"`; the `Service` of posts
  lists those of a user with `s.table.Paginate(ctx, page, filter{UserID: userID})`.
- A business rule lives in the `Service`, never in a handler: a handler reads the request, calls the `Service`
  and answers its `Response`.
