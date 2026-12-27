---
name: orbel-domain
description: Add a business domain to an Orbel Go API (model, params, Service, handlers, response, routes, test). Use when the API needs a new kind of thing, such as products or orders.
---

# Add a domain

```bash
orbel make resource Product name:string price:number in_stock:boolean
orbel migrate
```

The first word is the name of the model in PascalCase, then come its fields: `string`, `email`, `url`, `uuid`, `date`,
`datetime`, `integer`, `number` or `boolean`. It writes a flat package, with a file per role:

| File | Holds |
| --- | --- |
| `internal/products/routes.go` | `Routes(app)`: the list of its endpoints |
| `internal/products/handler.go` | `Handler`: what answers each route |
| `internal/products/params.go` | `ListParams`, `ShowParams`, `CreateParams` and `UpdateParams`: what a client sends |
| `internal/products/response.go` | `Response`, the public JSON, and `NewResponse` |
| `internal/products/service.go` | `Service`: `List`, `Find`, `Create`, `Update`, `Delete`, on its table |
| `internal/products/product.go` | `Product`: what is stored, and its business rules |
| `database/migrations/<number>_create_products.sql` | Its table |
| `tests/feature/products/products_test.go` | The tests that call its routes as a client does |

The API serves it under `/v1`: Orbel finds each folder of `internal/`, whose list is in `bootstrap/domains_gen.go`. For a
domain that you write by hand, run `go generate ./...`, never edit that file. Then add the bounds of each field to `params.go`, a
`UNIQUE` constraint to the migration where one is needed, and run `orbel check`.

Design first: when the contract is already an OpenAPI document in JSON, `orbel make api openapi.json` writes a domain for
each `POST /v1/products` in it, with the fields and the bounds of its body. A refused path comes with the rule that the
code would not follow, such as a free `pattern`: write that domain with `make resource`, then add the rule by hand.

- The table of AGENTS.md, "Where code goes", says what each file may use: `orbel check` refuses the rest.
- Another domain reaches the products through `*products.Service`, received in its constructor:
  `orders.NewService(storage, products)`. It never reads the table `products`.
- Related models hold the id of the other: a post has `UserID int` with `json:"user_id"`, and the service of the posts
  lists those of a user with `s.table.Paginate(ctx, page, filter{UserID: userID})`.
- A business rule lives in the model or in the service, never in a handler: skill `orbel-data`.

# In layers

When the rules of a domain weigh more than its storage, write it in layers: AGENTS.md says what each one holds, and
`examples/layered/` shows the orders. In a project without the examples, they are at
https://github.com/orbelhq/go/tree/main/examples/layered.

1. `domain/`: the entity and its rules, its errors, and the port of its storage, an interface. It imports only what
   computes in the standard library, such as `errors`, `time` or `crypto/rand`, and has no `json` tag: the response and
   the row of the table have theirs.
2. `application/`: a type for each use case, `PlaceOrder`, that receives the port and has one method, `Run`.
3. `infrastructure/`: the adapter of the port, on a table or another API.
4. `http/`: the routes, the handler, the params and the response. The handler calls a use case, never the port.
5. `module.go`: `orders.Module(app)` builds them all, gives the errors a status with
   `app.Problems(orbel.ProblemOf[*domain.ClosedError](409), orbel.ProblemIs(domain.ErrStale, 412))`, for a type or for one
   error such as `var ErrStale = errors.New("...")`, and gives the routes. Orbel finds it: run
   `go generate ./...`.
6. To call another domain, a use case asks for a port, such as `domain.Prices`. Its adapter, in `infrastructure/`,
   receives `*products.Service`, and `module.go` builds it: `products.NewService(app.Storage())`.
7. `service.go`, only when another domain calls this one: `orders.NewService(storage)` builds the adapters and gives the
   use cases that the others may call. `orbel check` refuses the `infrastructure/` of another domain.
