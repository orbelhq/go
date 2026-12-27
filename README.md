<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset=".github/art/orbel-logotype-reverse.svg">
    <img src=".github/art/orbel-logotype.svg" alt="Orbel" width="260">
  </picture>
</p>

<p align="center"><strong>Production APIs, domain by domain.</strong></p>

<p align="center">
  <a href="https://github.com/orbelhq/go/actions/workflows/ci.yml"><img src="https://github.com/orbelhq/go/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/orbelhq/go/releases"><img src="https://img.shields.io/github/v/release/orbelhq/go" alt="Latest release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue" alt="License"></a>
</p>

## About Orbel

This is the starting point of a new API with [Orbel for Go](https://github.com/orbelhq/go-framework), an open source
framework for JSON APIs that are built to run in production. Your code is organised by business domain. It
starts empty, with its tests and a Docker setup: `orbel make resource` writes your first domain, and
[`examples/`](examples) shows two.

## Getting Started

You need Go 1.26.12 or later, Git, and the `orbel` command ([install it](https://github.com/orbelhq/cli)):

```bash
orbel new my-api --lang=go
cd my-api
orbel make resource Product name:string price:number
orbel migrate      # the tables, in SQLite
orbel serve        # or orbel up, with Docker, which does both
```

Your API answers on http://localhost:8000. Try it:

```bash
curl localhost:8000/v1/products -H 'Content-Type: application/json' -d '{"name": "Lamp", "price": 35.5}'

curl localhost:8000/v1/products/1
```

Or open http://localhost:8000/docs to read and try every route. Without the `orbel` command, `go run ./cmd/orbel` takes
the same arguments.

## Project Structure

| Path | What it holds |
| --- | --- |
| `bootstrap/app.go` | What the project adds to Orbel: the middlewares, the limit of each client, the seeds, a second version |
| `bootstrap/domains_gen.go` | The domains of `internal/`, that Orbel finds: `go generate ./...` writes it, and nobody edits it |
| `internal/<domain>/` | A domain. `internal/` holds nothing else |
| ↳ `routes.go` | Its endpoints |
| ↳ `handler.go` | What answers each of them |
| ↳ `params.go` | What a client may send, validated |
| ↳ `response.go` | The public JSON |
| ↳ `service.go` | The use cases |
| ↳ `<model>.go` | The model, with its rules |
| `tests/` | `feature/` calls the API without a server, a folder per domain, `unit/` tests the rules |
| `database/migrations/` | The SQL migrations of `orbel migrate` |
| `database/seeds/` | The rows of development of `orbel db seed`, a file per domain |
| `cmd/api/`, `cmd/orbel/` | The API, and the command line of the project |
| `storage/` | The SQLite database, the cache and the uploaded files |
| `.env.example` | Configuration |
| `AGENTS.md`, `.ai/skills/` | Conventions and step-by-step recipes for you and your coding agent |

Two examples show a domain, each one with its migration and its tests. Copy one over the project to run it,
`cp -R examples/flat/. .`, or delete `examples/`:

- [`examples/flat`](examples/flat): the users, a file per role. It is the form that `orbel make resource` writes.
- [`examples/layered`](examples/layered): the orders, whose rules import nothing of Orbel, in `domain/`, `application/`,
  `infrastructure/` and `http/`.

## Rules, Versions and Retries

A domain whose rules weigh more than its storage is written in layers, and its `domain/` imports nothing of Orbel. Its errors
are those of Go, to which its `module.go` gives a status:

```go
// internal/orders/domain/errors.go
var ErrStale = errors.New("the order has changed since you read it")

// internal/orders/module.go
app.Problems(
	orbel.ProblemOf[*domain.ClosedError](409), // every error of the type
	orbel.ProblemIs(domain.ErrStale, 412),     // this error, even wrapped with %w
)
```

A client that changes an order sends `If-Match` with the `ETag` that it read. The handler reads the version and the use case
compares it. When an `If-Match` comes and the handler of a route that declares it compares nothing, the answer is a logged
`500`:

```go
orbel.Post("/orders/{id:uuid}/pay", handler.Pay).RequirePrecondition() // 428 without If-Match

seen, isSent, err := orbel.IfMatchVersion[int](r)
```

In a flat domain, the table compares: `h.service.Update(r.Context(), in, orbel.Precondition(r, NewResponse))`.

A payment that a client sends twice runs once when its route says `.Idempotent()`: the same `Idempotency-Key` gets the first
answer, with `Idempotent-Replayed: true`. Its answers are kept in a table that the project creates first, otherwise the API
does not start:

```bash
orbel make migration idempotency
orbel migrate
```

## Adding a Resource

```bash
orbel make resource Product name:string price:number
orbel migrate
```

This writes the domain `internal/products/`, its migration and its tests, and the API serves it under `/v1`. A field is a `string`,
`email`, `url`, `uuid`, `date`, `datetime`, `integer`, `number` or `boolean`.

A domain written by hand is served too: a folder of `internal/` with a function `Routes`, or `Module`. Run
`go generate ./...` once it is there; `orbel check` and the tests say so when you forget.

When the API is designed first, `orbel make api openapi.json` writes the same domain for each `POST /v1/products` of its
OpenAPI document, with the fields of its JSON body. It leaves the domains that exist alone, and says what it could not
write, and why.

## Commands

| Command | What it does |
| --- | --- |
| `orbel make resource Product name:string price:number` | Create a domain, its migration and its tests |
| `orbel make migration idempotency` | Write the table that the routes with `.Idempotent()` need |
| `orbel migrate` | Apply the migrations not applied yet |
| `orbel make seed orders` | Create a file of fake rows, and the line that runs it |
| `orbel db seed` | Fill the tables with fake rows |
| `orbel db reset` | Erase the whole database, then apply the migrations again, on a development machine only |
| `orbel make api openapi.json` | Create the domains of an OpenAPI document |
| `orbel routes` | List the routes |
| `orbel check` | Run the checks and the tests |
| `orbel ai install` | Copy the skills of `.ai/skills` for your coding agent |

`orbel list` shows every command, and `--json` gives any of them an output that a program reads.

## The Database

The rows live in SQLite, in `storage/database.sqlite`. For PostgreSQL, MySQL or MariaDB from 11.4, the code of the domains
stays the same:

1. Install the driver, `go get github.com/jackc/pgx/v5` or `go get github.com/go-sql-driver/mysql`.
2. Import it in `bootstrap/app.go`, in place of that of SQLite: `_ "github.com/jackc/pgx/v5/stdlib"` or
   `_ "github.com/go-sql-driver/mysql"`. Then run
   `go mod tidy` and `gofmt -w bootstrap/app.go`, which sorts the imports.
3. Set `DATABASE_URL` in `.env`, and write the migrations in its SQL.
4. Create a database for the tests, on the same server and with the name of yours followed by `_test`: `app_test` beside
   `app`. Each test erases it.

| Database | The column `id` |
| --- | --- |
| SQLite | `id INTEGER PRIMARY KEY AUTOINCREMENT` |
| PostgreSQL | `id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY` |
| MySQL, MariaDB | `id BIGINT AUTO_INCREMENT PRIMARY KEY` |

On PostgreSQL, an index on a large table stops the writes while it is made. Give it a migration of its own, whose first line
is `-- orbel:no-transaction` and whose only statement is `CREATE INDEX CONCURRENTLY ...`.

## Before Going Online

The routes that `orbel make resource` writes are open to anyone: protect those that change data with
`RequireSession()`. The skill [orbel-sessions](.ai/skills/orbel-sessions/SKILL.md) shows how. Keep
`APP_DEBUG=false` on a server, and set `APP_HOSTS`. Each client may send 60 requests a minute, as `bootstrap/app.go` says.
Behind a proxy, set `TRUSTED_PROXIES`: otherwise every client shares the limit of the proxy address. `GET /health` answers
while the API runs, and `GET /ready` answers `503` while its database is down, for a load balancer. When the API stops, the requests in flight get `SHUTDOWN_TIMEOUT` seconds, 10 by
default: give the orchestrator a little more. `app.Handle("GET", "/metrics", handler)` mounts a standard `http.Handler`, such as
that of your metrics: guard it, as anyone reaches it. It reads a body of 1 MiB at most, or of its `.MaxBody(10 << 20)`; with
`.Deadline()`, its context ends in time to answer when the database is frozen. `LOG_FORMAT=json` and `ACCESS_LOG_LEVEL=info`
write a line per request for the tool that collects the logs.
The image checks itself with `orbel ready`, which asks `GET /ready`: Docker marks it unhealthy while its database is down.

## Documentation

The guide is on [orbelhq.com](https://orbelhq.com/go/2.x/installation): start with [your first
endpoint](https://orbelhq.com/go/2.x/first-endpoint). The
[upgrade guide](https://github.com/orbelhq/go-framework/blob/2.x/UPGRADE.md) says how to move a project of 1.x, and the skills
of [`.ai/skills/`](.ai/skills) explain each task.

## Versions

The skeleton shares its major and minor numbers with the core: the skeleton 2.3 requires the core v2.3. The default
branch `2.x` holds the current version and `main` the next major one. See the
[release policy](https://github.com/orbelhq/go-framework/blob/2.x/RELEASES.md).

## Contributing

Thank you for considering contributing to Orbel! Read the [contribution guide](CONTRIBUTING.md). Questions, bugs and
ideas go to the [issues of php-framework](https://github.com/orbelhq/php-framework/issues), whatever the language.

## Code of Conduct

To keep the Orbel community welcoming to all, please read and respect the
[Code of Conduct](https://github.com/orbelhq/.github/blob/main/CODE_OF_CONDUCT.md).

## Security Vulnerabilities

Please do not open a public issue for a security problem: follow the
[security policy](https://github.com/orbelhq/go-framework/security/policy).

## License

Orbel is open source software licensed under the [MIT license](LICENSE).
