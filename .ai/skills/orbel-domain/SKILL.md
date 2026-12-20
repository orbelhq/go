---
name: orbel-domain
description: Add a business domain to an Orbel Go API (model, resource, handler, routes, test). Use when the API needs a new kind of thing, such as products or orders.
---

# Add a domain

```bash
orbel make:resource Product name:string price:float in_stock:bool
```

It writes, from the model name in PascalCase and its fields (`string`, `int`, `float`, `bool`):

| File | Holds |
| --- | --- |
| `internal/products/product.go` | `Product`, a plain struct with json tags in snake_case |
| `internal/products/resource.go` | `Resource(product)`, the public JSON contract, and `Example` |
| `internal/products/handler.go` | `Handler` with `List`, `Get`, `Create`, `Update`, `Delete` |
| `internal/products/products_test.go` | An HTTP test of the routes |
| `routes/products.go` | `productRoutes(r, app)`: one line per route, with rules and `.Returns(...)` |

Then add `productRoutes(r, app)` to `V1` in `routes/v1.go` and run `orbel check`.

- A domain never imports another domain: it receives what it needs in `NewHandler(app)`.
- Related models hold the id of the other: a post has `UserID int` with `json:"user_id"`; list the posts of a
  user with `h.posts.Paginate(r.Page(), orbel.JSON{"user_id": id})`.
- Handlers return `Resource(model)`, never the model.
