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
framework for JSON APIs that are built to run in production. Your code is organised by business domain: the example
domain, `users`, shows the shape of one, a folder with a file per role. HTTP tests and a Docker setup come with it, so
you can run your API and add your own domains right away.

## Getting Started

You need Go 1.26.12 or later, Git, and the `orbel` command ([install it](https://github.com/orbelhq/cli)):

```bash
orbel new my-api --lang=go
cd my-api
orbel migrate      # the tables, in SQLite
orbel serve        # or orbel up, with Docker, which does both
```

Your API answers on http://localhost:8000. Try it:

```bash
curl -X POST localhost:8000/v1/users -H 'Content-Type: application/json' \
     -d '{"email": "ada@example.com", "name": "Ada"}'

curl localhost:8000/v1/users/1
```

Or open http://localhost:8000/docs to read and try every route. Without the `orbel` command, `go run ./cmd/orbel` takes
the same arguments.

## Project Structure

| Path | What it holds |
| --- | --- |
| `routes/api.go` | The middlewares of your API and its versions: one line per domain |
| `internal/users/routes.go` | The endpoints of the users |
| `internal/users/handler.go` | What answers each of them |
| `internal/users/params.go` | What a client may send, validated |
| `internal/users/response.go` | The public JSON |
| `internal/users/service.go` | The use cases |
| `internal/users/user.go` | The model, with its rules |
| `tests/feature/` | HTTP tests, run without a server: `api_test.go`, and a folder per domain |
| `database/migrations/` | The SQL migrations of `orbel migrate` |
| `database/seeds/` | The rows of development of `orbel db seed`, a file per domain |
| `cmd/api/`, `cmd/orbel/` | The API, and the command line of the project |
| `storage/` | The SQLite database, the cache and the uploaded files |
| `.env.example` | Configuration |
| `AGENTS.md`, `.ai/skills/` | Conventions and step-by-step recipes for you and your coding agent |

## Adding a Resource

```bash
orbel make resource Product name:string price:number
orbel migrate
```

This writes the domain `internal/products/`, its migration and its tests, and adds `products.Routes(app)` to the last version
of `routes/api.go`. A field is a `string`, `email`, `url`, `uuid`, `date`, `datetime`, `integer`, `number` or `boolean`.

When the API is designed first, `orbel make api openapi.json` writes the same domain for each `POST /v1/products` of its
OpenAPI document, with the fields of its JSON body. It leaves the domains that exist alone, and says what it could not
write, and why.

## Commands

| Command | What it does |
| --- | --- |
| `orbel make resource Product name:string price:number` | Create a domain, its migration and its tests |
| `orbel migrate` | Apply the migrations not applied yet |
| `orbel db seed` | Fill the tables with fake rows |
| `orbel make api openapi.json` | Create the domains of an OpenAPI document |
| `orbel routes` | List the routes |
| `orbel check` | Run the checks and the tests |
| `orbel ai install` | Copy the skills of `.ai/skills` for your coding agent |

`orbel list` shows every command, and `--json` gives any of them an output that a program reads.

## The Database

The rows live in SQLite, in `storage/database.sqlite`. For PostgreSQL or MySQL, the code of the domains stays the same:

1. Install the driver, `go get github.com/jackc/pgx/v5` or `go get github.com/go-sql-driver/mysql`.
2. Import it in `routes/api.go`, in place of that of SQLite: `_ "github.com/jackc/pgx/v5/stdlib"` or
   `_ "github.com/go-sql-driver/mysql"`.
3. Set `DATABASE_URL` in `.env`, and write the migrations in its SQL.
4. Create a database for the tests, on the same server and with the name of yours followed by `_test`: `app_test` beside
   `app`. Each test erases it.

| Database | The column `id` |
| --- | --- |
| SQLite | `id INTEGER PRIMARY KEY AUTOINCREMENT` |
| PostgreSQL | `id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY` |
| MySQL | `id BIGINT AUTO_INCREMENT PRIMARY KEY` |

## Before Going Online

The routes of `internal/users/routes.go` are an example, open to anyone: protect those that change data with
`RequireSession()`, or remove them. The skill [orbel-sessions](.ai/skills/orbel-sessions/SKILL.md) shows how. Keep
`APP_DEBUG=false` on a server, and set `APP_HOSTS`. Each client may send 60 requests a minute, as `routes/api.go` says.
Behind a proxy, set `TRUSTED_PROXIES`: otherwise every client shares the limit of the proxy address. `GET /health` answers
while the API runs, and `GET /ready` answers `503` while its database is down, for a load balancer.

## Documentation

The guide of 1.x is on [orbelhq.com](https://orbelhq.com/go/1.x/installation): start with [your first
endpoint](https://orbelhq.com/go/1.x/first-endpoint). The
[upgrade guide](https://github.com/orbelhq/go-framework/blob/main/UPGRADE.md) says what 2.0 writes another way, and the skills
of [`.ai/skills/`](.ai/skills) explain each task.

## Versions

The skeleton shares its major and minor numbers with the core: the skeleton 1.0 requires the core v1.0. The default
branch `1.x` holds the current version and `main` the next major one. See the
[release policy](https://github.com/orbelhq/go-framework/blob/1.x/RELEASES.md).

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
