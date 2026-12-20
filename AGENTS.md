# AGENTS.md

This is an API built with Orbel for Go (`github.com/orbelhq/go-framework`). It only serves JSON.

## Commands

| Task | Command |
| --- | --- |
| Serve the API on http://localhost:8000 | `orbel serve` |
| List the routes | `orbel routes` (add `--json` for machines) |
| Read and try the routes in a browser | http://localhost:8000/docs (with `APP_DEBUG=true`) |
| Write the OpenAPI 3.1 document | `orbel openapi --output=openapi.json` |
| Add a domain (model, params, response, handler, test) | `orbel make:resource Product name:string price:float` |
| Create the domains of an OpenAPI document (design first) | `orbel make:api openapi.json` |
| Fill the tables with fake rows | `orbel db:seed` |
| Show the versions and settings | `orbel about` |
| Start, follow and stop with Docker | `orbel up`, `orbel logs -f api`, `orbel down` |
| Install the skills for the coding agents | `orbel ai:install` |
| MCP server for the coding agents (in `.mcp.json`) | `orbel mcp` |
| Empty the cache | `orbel cache:clear` |
| Apply the migrations of `database/migrations` | `orbel migrate` (`orbel migrate:status` lists them) |
| Write the next migration | `orbel make:migration create_posts` |
| Verify the work | `orbel check` (gofmt, go vet, golangci-lint, tests) |
| Build a single binary | `go build -o api ./cmd/api` |

`orbel` is the global command ([install it](https://github.com/orbelhq/cli)); without it, run `go run ./cmd/orbel`
with the same arguments.

A task is finished only when `orbel check` passes. Use `--json` to read results.
`golangci-lint` must be installed: https://golangci-lint.run/docs/welcome/install/.

## Where code goes

- `routes/` is the contract of the API. `routes/v1.go` declares version 1, served under `/v1`: one line per
  domain, `userRoutes(r, app)`. The routes of a domain are in its own file, `routes/users.go`: one line per route
  with its summary, `.Input(users.CreateParams{})` and `.Returns(users.Example)`. A new version is a new file,
  `routes/v2.go`, declared in `routes/api.go` with `app.Version(2, V2)`.
- One package per business domain in `internal/`: `internal/users/` holds the model, its params, its response,
  the handler, the seed and the tests of users.
- Dependencies are explicit: a constructor receives what it uses, `users.NewHandler(app.Storage)`.
- A domain never imports another domain directly; it receives what it needs through its constructor.
- Middlewares are standard `func(next http.Handler) http.Handler`, added in `routes/api.go` with `app.Use(...)`;
  `app.Use(orbel.CORS())` lets browsers call the API from other origins.
- Database: `STORAGE_DRIVER=json` keeps the tables in `storage/data/*.json`, enough to prototype; with
  `STORAGE_DRIVER=database` the same stores use the database of `DATABASE_URL` (`sqlite:storage/database.sqlite`,
  `postgres://user:password@host:5432/name` or `mysql://user:password@host:3306/name`). Each table is created by a
  migration, `database/migrations/*.sql`, applied by `orbel migrate`. The driver is imported in `routes/api.go`;
  for PostgreSQL or MySQL, import `github.com/jackc/pgx/v5/stdlib` or `github.com/go-sql-driver/mysql` there. Raw
  SQL goes through `app.DB` (`database/sql`).
- Seeds: `func Seed(ctx context.Context, seed *data.Seeder)` in `internal/<domain>/seed.go`, added with
  `app.Seeds(users.Seed)` in `routes/api.go`; `orbel db:seed` runs them.
- Uploads: a field `Avatar *multipart.FileHeader` of the params, tagged `validate:"required,image,max=2048"`,
  then `app.Upload(params.Avatar, "avatars")` stores the file in `storage/uploads/avatars`.
- Cache: `cache.Remember(ctx, app.Cache, "key", time.Hour, compute)`; `orbel cache:clear` empties `storage/cache`.
- Sign-in: `app.Sessions.Start(r.Context(), orbel.JSON{"user_id": id})` returns the session and its `Token`;
  `.RequireSession()` on a route answers 401 without `Authorization: Bearer <token>`, the handler reads
  `r.Session().Data`.
- Concurrent changes: a `GET` answers an `ETag`; a client sends it back in `If-Match` on `PATCH`, `PUT` or
  `DELETE`, and gets `412` when someone changed the resource in between. Nothing to write in the handler.
- Rate limit: `app.Use(app.Throttle(60, time.Minute))` in `routes/api.go`; behind a load balancer, set
  `TRUSTED_PROXIES` so that each client is counted by its own address. Deprecate a version with
  `app.Deprecate(1, since, sunset)` next to `app.Version(...)`, two `time.Time`.
- Tests: one HTTP test per endpoint next to the code (`internal/users/users_test.go`), with
  `orbeltest.New(t, routes.API)`: `res := api.Get("/v1/users")`, then compare `res.Status`, `res.Header` and the
  body decoded by `res.Decode(&page)` with `if` and `t.Errorf`.

## Skills

Read the skill that matches the task, in `.ai/skills/` (copied to `.claude/skills/` and `.agents/skills/` by
`orbel ai:install`): `orbel-domain`, `orbel-endpoint`, `orbel-validation`, `orbel-data`, `orbel-testing`,
`orbel-sessions`, `orbel-mcp`, `orbel-versioning`.

## How to add an endpoint

1. Declare the input in `params.go` of the domain: a struct with json and `validate` tags,
   `CreateParams`, `UpdateParams` or `ListParams`.
2. Add one line in `routes/<domain>.go` with `.Summary()`, `.Input(CreateParams{})` for any body or query and
   `.Returns()`.
3. Add a method to the handler: `func (h *Handler) Get(r *orbel.Request) (any, error)`. Read the path with
   `r.ID()` (or `r.Int("user_id")`, `r.PathValue("slug")`), the validated input with
   `orbel.Input[CreateParams](r)`, the page with `r.Page()`.
4. Return a response: `return NewResponse(user), err`, or `data.MapPage(users, NewResponse)` for a page. A `POST`
   answers `201` with `Location`, the others `200`. Return `nil, err` for `204`.
5. An unknown id answers 404 by itself (`Get`, `Update`, `Delete`). Return `problem.New(409, "...")` for other
   errors: they render as RFC 9457 problem details.
6. Add a test, then run `orbel check`.

## Models and names

| Element | Name | Example |
| --- | --- | --- |
| Package | Plural, lowercase | `internal/users/` |
| Model | Singular struct, json tags in snake_case | `User` |
| Params | `CreateParams`, `UpdateParams`, `ListParams` | `users.CreateParams` |
| Response | `Response` struct, built by `NewResponse` | `users.NewResponse(user)` |
| Handler | `Handler`, built by `NewHandler(storage)` | `users.Handler` |
| Methods | `List`, `Get`, `Create`, `Update`, `Delete` | `user.Get` |
| Table | Plural, snake_case, from the model | `users` (`storage/data/users.json` or the table `users`) |
| Migration | Numbered, snake_case | `database/migrations/0002_create_posts.sql` |
| Route | Plural, kebab-case | `/v1/users/{id}` |
| Files | snake_case | `user.go`, `params.go`, `response.go`, `handler.go` |

- A model is a plain struct with an `ID int` field tagged `json:"id"`, and no logic about storage or JSON shape.
- `data.NewStore[User](app.Storage)` stores the model and gives `Paginate`, `Get`, `Create`, `Update` and
  `Delete`, each with the request context first: `h.users.Get(r.Context(), r.ID())`.
- `UpdateParams` uses pointers, `Name *string`, with `omitempty`: only the fields sent change.
- A list filters by the fields of its `ListParams` and sorts with a `Sort` field tagged `validate:"oneof=id -id"`:
  `h.users.Paginate(r.Context(), r.Page(), orbel.Input[ListParams](r))`.
- Handlers return a response, never the model: the response is the public JSON contract.

## Validation

The `validate` tag of each field of the params; the type comes from the Go type of the field (`string`, `int`,
`float64`, `bool`, a slice, or `*multipart.FileHeader` for a file).

| Tag | Meaning |
| --- | --- |
| `required`, `nullable` | must be sent and not empty; may be `null` |
| `email`, `url`, `date`, `uuid` | format of a string (`date` is `2026-12-31`) |
| `image` | a JPEG, PNG, GIF or WebP image (`multipart/form-data`) |
| `min=3`, `max=80` | length of a string, value of a number, count of a slice, size of a file in KB |
| `oneof=draft published` | one of the values, separated by spaces |
| `unique=users` | no other row of the table holds the value; keep a `UNIQUE` constraint in the migration too |

A wrong input answers 422 with the errors of each field, before the handler runs.

## Limits

golangci-lint (`.golangci.yml`) enforces them: functions ≤ 30 lines, files ≤ 300 lines, ≤ 4 parameters,
complexity ≤ 10, nesting ≤ 3, lines ≤ 120 characters, no duplicated block. Never add `//nolint`.
