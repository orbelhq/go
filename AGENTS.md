# AGENTS.md

This is an API built with Orbel for Go (`github.com/orbelhq/go-framework`). It only serves JSON.

## Commands

| Task | Command |
| --- | --- |
| Serve the API on http://localhost:8000 | `orbel serve` |
| List the routes | `orbel routes` (add `--json` for machines) |
| Read and try the routes in a browser | http://localhost:8000/docs (with `APP_DEBUG=true`) |
| Write the OpenAPI 3.1 document | `orbel openapi --output=openapi.json` |
| Add a domain (model, resource, handler, routes, test) | `orbel make:resource Product name:string price:float` |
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
  with its summary, rules and `.Returns(users.Example)`. A new version is a new file, `routes/v2.go`, declared in
  `routes/api.go` with `app.Version(2, V2)`.
- One package per business domain in `internal/`: `internal/users/` holds the model, the resource, the handler,
  the seed and the tests of users.
- Services are wired by hand in the handler constructor: `NewHandler(app)` builds what its methods use.
- A domain never imports another domain directly; it receives what it needs through its constructor.
- Middlewares are standard `func(next http.Handler) http.Handler`, added in `routes/api.go` with `app.Use(...)`;
  `app.Use(orbel.CORS())` lets browsers call the API from other origins.
- Database: `STORAGE_DRIVER=json` keeps the tables in `storage/data/*.json`, enough to prototype; with
  `STORAGE_DRIVER=database` the same repositories use the database of `DB_CONNECTION` (SQLite in
  `storage/database.sqlite` by default). Each table is created by a migration, `database/migrations/*.sql`, applied
  by `orbel migrate`. The driver is imported in `routes/api.go`; for PostgreSQL or MySQL, import
  `github.com/jackc/pgx/v5/stdlib` or `github.com/go-sql-driver/mysql` there. Raw SQL goes through `app.DB`
  (`database/sql`).
- Seeds: `func Seed(ctx context.Context, seed *data.Seeder)` in `internal/<domain>/seed.go`, added with `app.Seeds(users.Seed)` in
  `routes/api.go`; `orbel db:seed` runs them.
- Uploads: `app.Upload(r.Input().File("avatar"), "avatars")` stores the file in `storage/uploads/avatars`.
- Cache: `cache.Remember(ctx, app.Cache, "key", time.Hour, compute)`; `orbel cache:clear` empties `storage/cache`.
- Sign-in: `app.Sessions.Start(r.Context(), orbel.JSON{"user_id": id})` returns the token; `.RequireSession()` on a route
  answers 401 without `Authorization: Bearer <token>`, the handler reads `r.Session().Data`.
- Rate limit: `app.Use(orbel.Throttle(app.Cache, 60, time.Minute))` in `routes/api.go`. Deprecate a version with
  `app.Deprecate(1, "2026-12-20", "2027-07-01")` next to `app.Version(...)`.
- Tests: one HTTP test per endpoint next to the code (`internal/users/users_test.go`), with
  `orbeltest.New(t, routes.API)`: `api.Get("/v1/users").AssertOK()`.

## Skills

Read the skill that matches the task, in `.ai/skills/` (copied to `.claude/skills/` and `.agents/skills/` by
`orbel ai:install`): `orbel-domain`, `orbel-endpoint`, `orbel-validation`, `orbel-data`, `orbel-testing`,
`orbel-sessions`, `orbel-mcp`, `orbel-versioning`.

## How to add an endpoint

1. Add one line in `routes/<domain>.go` with `.Summary()`, `.Rules()` for any input and `.Returns()`.
2. Add a method to the handler: `func (h *Handler) Get(r *orbel.Request) (any, error)`. Read the path with
   `r.ID()` (or `r.Int("user_id")`, `r.PathValue("slug")`), the validated body or query with `r.Input()`, the page
   with `r.Page()`.
3. Return a resource: `return Resource(user), err`, or `orbel.Collection(users, Resource)` for a page. A `POST`
   answers `201` with `Location`, the others `200`. Return `nil, err` for `204`.
4. An unknown id answers 404 by itself (`Get`, `Update`, `Delete`). Return `problem.New(409, "...")` for other
   errors: they render as RFC 9457 problem details.
5. Add a test, then run `orbel check`.

## Models and names

| Element | Name | Example |
| --- | --- | --- |
| Package | Plural, lowercase | `internal/users/` |
| Model | Singular struct, json tags in snake_case | `User` |
| Resource | `Resource` function of the package | `users.Resource(user)` |
| Handler | `Handler`, built by `NewHandler(app)` | `users.Handler` |
| Methods | `List`, `Get`, `Create`, `Update`, `Delete` | `user.Get` |
| Table | Plural, snake_case, from the model | `users` (`storage/data/users.json` or the table `users`) |
| Migration | Numbered, snake_case | `database/migrations/0002_create_posts.sql` |
| Route | Plural, kebab-case | `/v1/users/{id}` |
| Files | snake_case | `user.go`, `handler.go`, `resource.go` |

- A model is a plain struct with an `ID int` field tagged `json:"id"`, and no logic about storage or JSON shape.
- `data.NewRepository[User](app.Storage)` stores the model and gives `Paginate`, `Get`, `Create`, `Update` and
  `Delete`, each with the request context first: `h.users.Get(r.Context(), r.ID())`.
- A list filters and sorts with the rules of its route (`"name": "string", "sort": "in:id,-id"`) and
  `h.users.Paginate(r.Context(), r.Page(), r.Input())`.
- Handlers return a resource, never the model: the resource is the public JSON contract.

## Rules

| Rule | Meaning |
| --- | --- |
| `required`, `nullable` | must be sent and not empty; may be `null` |
| `string`, `integer`, `numeric`, `boolean`, `array` | type of the value |
| `email`, `url`, `date`, `uuid` | format of a string (`date` is `2026-12-31`) |
| `file`, `image` | an uploaded file (`multipart/form-data`); a JPEG, PNG, GIF or WebP image |
| `min:3`, `max:80` | length of a string, value of a number, count of an array, size of a file in KB |
| `in:a,b` | one of the values |
| `unique:users` | no other row of the table holds the value |

## Limits

golangci-lint (`.golangci.yml`) enforces them: functions ≤ 30 lines, files ≤ 300 lines, ≤ 4 parameters,
complexity ≤ 10, nesting ≤ 3, lines ≤ 120 characters, no duplicated block. Never add `//nolint`.
