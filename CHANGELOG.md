# Changelog

All notable changes are documented here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/)
and the project uses [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Changed

- **Breaking:** the core is `github.com/orbelhq/go-framework/v3`. Its [upgrade
  guide](https://github.com/orbelhq/go-framework/blob/main/UPGRADE.md) says how to move a project.
- **Breaking:** Orbel finds the domains of `internal/`: `bootstrap/routes.go` is gone, `go generate ./...` writes
  `bootstrap/domains_gen.go`, and `bootstrap/app.go` holds what the project adds, in the function `configure`.

- The skill `orbel-endpoint` publishes a product with `PUT /products/{id}/publication`, where its example had a verb in the
  path, and says that a path names a thing.

## [2.11.0] - 2026-12-26

### Changed

- The core moves to [2.11.0](https://github.com/orbelhq/go-framework/releases/tag/v2.11.0): with SQLite, the writes run in the
  order in which they came. Under many writes at once, one could wait for more than a second behind those that came later.

## [2.10.0] - 2026-12-26

### Changed

- The core moves to [2.10.0](https://github.com/orbelhq/go-framework/releases/tag/v2.10.0), whose `orbel check` holds each file to
  its role on the tables by the types of the code. The API runs as before; `orbel check` may refuse code that it let through.
- The rules and the skills say where the storage has no place, and that `http/` calls a use case, never a port.

## [2.9.1] - 2026-12-25

### Fixed

- The core moves to [2.9.1](https://github.com/orbelhq/go-framework/releases/tag/v2.9.1): on macOS, `Sessions.Rotate` with the cache
  files could give a session to several requests that rotate one token at once. A project changes nothing else.

## [2.9.0] - 2026-12-25

### Added

- `.env.example` shows `LOG_FORMAT`: `text`, or `json` for a tool that collects the logs.
- The README and the skill `orbel-data` say how a migration makes an index on a large table of PostgreSQL without stopping
  the writes, and the README names MariaDB, from 11.4.

### Changed

- The core moves to [2.9.0](https://github.com/orbelhq/go-framework/releases/tag/v2.9.0), which knows MariaDB and writes its
  log in JSON on demand. A project changes nothing.

## [2.8.0] - 2026-12-25

### Added

- `.env.example` shows `MAX_CONNECTIONS_PER_CLIENT`, optional: the most connections that a client keeps open.

### Changed

- The core moves to [2.8.0](https://github.com/orbelhq/go-framework/releases/tag/v2.8.0), which follows the main database
  to another server without a restart. A project changes nothing, unless it calls `Raw` on a `*sql.Conn`: see the
  [upgrade guide](https://github.com/orbelhq/go-framework/blob/v2.8.0/UPGRADE.md#from-27-to-28).

## [2.7.0] - 2026-12-24

### Added

- `.env.example` shows `DATABASE_READ_URL`, optional: a replica of the database, read only where the code asks for it.

### Changed

- The core moves to [2.7.0](https://github.com/orbelhq/go-framework/releases/tag/v2.7.0), which can read a replica of the
  database. A project changes nothing.

## [2.6.0] - 2026-12-24

The core moves to [2.6.0](https://github.com/orbelhq/go-framework/releases/tag/v2.6.0): its
[changelog](https://github.com/orbelhq/go-framework/blob/v2.6.0/CHANGELOG.md) lists what is new. A project changes nothing.

### Changed

- The skill `orbel-middleware` says how several machines share the limit of requests, and `orbel-versioning` what a proxy
  sees of `Accept-Version`.

## [2.5.0] - 2026-12-24

The core moves to [2.5.0](https://github.com/orbelhq/go-framework/releases/tag/v2.5.0). Its
[upgrade guide](https://github.com/orbelhq/go-framework/blob/v2.5.0/UPGRADE.md) names the three limits that a project may
meet.

### Added

- The image and `compose.yaml` check the API with `orbel ready`: Docker marks it unhealthy while its database is down.
- `DATABASE_TIMEOUT` in `.env.example`, 30 seconds.

## [2.4.0] - 2026-12-24

### Changed

- The core moves to [2.4.0](https://github.com/orbelhq/go-framework/releases/tag/v2.4.0), which brings
  `orbel make seed` and `orbel db reset`.
- The seeds concern the database, not the routes: `bootstrap/app.go` declares them, `app.Seeds(seeds.Users)`, in
  the order that they run. A project that declares them in `bootstrap/routes.go` still works.
- The rules say how a domain calls one in layers: through its service, `service.go`, which that domain has only when
  another one calls it. In layers, the call is in an adapter, behind a port.

## [2.3.0] - 2026-12-24

The core moves to [v2.3.0](https://github.com/orbelhq/go-framework/releases/tag/v2.3.0).

### Changed

- `cmd/api/main.go` calls `orbel.Serve(bootstrap.API)`: the framework reads the configuration, and stops the API on an interrupt
  or a SIGTERM.

## [2.2.0] - 2026-12-23

The core moves to [v2.2.0](https://github.com/orbelhq/go-framework/releases/tag/v2.2.0).

### Changed

- The limits no longer count what only declares: `AGENTS.md` says it, and `.golangci.yml` leaves the lines of a function to
  the strict step of `orbel check`.
- `examples/layered`: the port of the orders names its error, `domain.ErrNotFound`, which the adapter gives instead of the
  error of the table. An unknown order still answers `404`, whose detail no longer names the table.

## [2.1.0] - 2026-12-23

The core moves to [v2.1.0](https://github.com/orbelhq/go-framework/releases/tag/v2.1.0).

### Added

- `ACCESS_LOG_LEVEL` in `.env.example`: the level of the line that each request writes in the log.

### Changed

- `examples/layered` checks that a payment answers the `ETag` that the next change of the order sends.

## [2.0.0] - 2026-12-23

The [upgrade guide](https://github.com/orbelhq/go-framework/blob/2.x/UPGRADE.md) of the core says how
to move a project. The candidates of 2.0.0, `2.0.0-rc.1` and `2.0.0-rc.2`, have their notes on their releases.

### Added

- `examples/flat`, the users, a file per role, and `examples/layered`, the orders, whose rules import nothing of Orbel. The
  CI checks both as projects. An order is placed once per `Idempotency-Key`.
- `tests/unit/`, for the rules of a model without HTTP nor a database.
- `POST /v1/users/{id}/deactivate` in the first one, the example of a business rule: refused with `409` the second time.
- The container applies the migrations before the API starts, and holds the command `orbel`.
- `examples/layered` gives its errors a status with `orbel.ProblemOf` and `orbel.ProblemIs`, and compares the version of
  `If-Match` in its use cases. Its domain has no `json` tag: the API and the table each have their own form of a line.
- The guide says how a domain in layers refuses, how a client names the version that it read, and how a route answers a request
  sent twice: `orbel make migration idempotency` writes its table.
- `READ_HEADER_TIMEOUT`, `READ_TIMEOUT`, `WRITE_TIMEOUT`, `IDLE_TIMEOUT` and `SHUTDOWN_TIMEOUT` in `.env.example`.
- `IDEMPOTENCY_LIFETIME` in `.env.example`: how long a route with `.Idempotent()` keeps its answer.
- `APP_VERSION`, `DATABASE_MAX_CONNECTIONS`, `CACHE_PATH` and `UPLOAD_PATH` in `.env.example`, whose settings have the
  order and the words of the other languages of Orbel.

### Changed

- **Breaking:** `internal/` is empty: `orbel make resource` writes the first domain.
- **Breaking:** a domain is a flat package, with a file per role: `routes.go`, `handler.go`, `params.go`,
  `response.go`, `service.go` and the model. The façade is gone, and the layers are a choice.
- **Breaking:** `bootstrap/app.go` declares the API, `func API(app *orbel.App)`, with what every domain shares, and
  `bootstrap/routes.go` lists the domains of each version. `routes/` is gone.
- **Breaking:** the users are in SQLite, `storage/database.sqlite`: run `orbel migrate` first. `STORAGE_DRIVER` is gone.
- The limits of the code are 5 paths, 12 statements, 20 lines, 2 levels of nesting and 3 parameters.
- A change of a user refuses an empty name and an empty email, as its creation does.
- The tests of the API take a route without a version, such as a webhook mounted with `app.Routes`.
- Requires the core 2.0.0, `github.com/orbelhq/go-framework/v2`, whose `orbel check` refuses a Go package out of the
  folders of a project, such as `config/`, and a middleware of `bootstrap/middleware/` that uses the storage.

## [1.2.0] - 2026-12-23

### Added

- `.ai/skills/orbel-response` and `.ai/skills/orbel-middleware`: what an endpoint returns, and what runs around the requests.

### Changed

- Every test is in `tests/feature/`: `api_test.go` for the API as a whole, and a folder per domain, `users/`, whose tests
  use the names of the façade, `users.CreateParams` and `users.Response`.
- `routes/api.go` is the only file of routes: a list for each version, `v1`, with one line per domain, `users.Routes`.
  The endpoints of the users are in `internal/users/interfaces/routes.go`. `routes/v1.go` and `routes/users.go` are gone.
- The seeds are in `database/seeds/`, a file per domain, `users.go`, next to the migrations.
- The email of a user is kept in lowercase: `Ada@Example.com` and `ada@example.com` were two users.
- `.golangci.yml` is the copy of the rules of `orbel check` 1.2, which keep `problem` in the interface layer.
- Requires the core 1.2.0.

## [1.1.1] - 2026-12-23

### Fixed

- A change of a user refuses an empty name and an empty email, as its creation does: `PATCH {"name": ""}` answers `422`,
  where it stored the empty text.
  A project made before needs both: `go get github.com/orbelhq/go-framework@v1.1.1`, and
  `min=1` in the rules of `Name` in `UpdateParams`.

### Changed

- Requires the core 1.1.1.

## [1.1.0] - 2026-12-22

### Added

- `AGENTS.md` has a section `Security`: what a coding agent never does with the secrets, the data and the protections of
  the project.
- `AGENTS.md` says how to log from a service.
- `make check`, the single verification: `orbel check`, then govulncheck. `make hooks` installs the git hooks, and a
  pre-push hook runs `make check`.
- golangci-lint refuses a skipped test (`forbidigo`).

### Changed

- Requires the core 1.1.0. The domain `users` has the layout that `orbel make resource` writes: the façade
  `internal/users/users.go` and four layers, `interfaces` (handlers, `Response`, HTTP tests), `application`
  (`Service`, params, seed), `domain` (`User`) and `infrastructure` (its table).
- `routes/v1.go` lists the routes of each domain in `v1Routes`, which `V1` runs: `make resource` adds one line there,
  and a version of 50 domains stays within the limits of `orbel check`.
- `.golangci.yml` is the copy of the rules of `orbel check` 1.1, which keep HTTP out of the inner layers.
- `.env.example` says that `APP_DEBUG=true` counts only with `APP_ENV` local, development or testing, and explains
  `APP_HOSTS`, which answers `421` to another host.
- Git ignores every `.env` file, such as `.env.production`, except `.env.example`; Docker leaves them all out.
- The skill `orbel-sessions` keeps an id and a name in the session, no longer the whole account.
- `routes/users.go` says that the example routes are open to anyone, and `.env.example` gives the name of the session
  cookie, `__Host-orbel_session`.

## [1.0.0] - 2026-12-21

### Changed

- Requires the core 1.0.0, the first stable version: a minor release of 1.x never breaks the code of a project,
  and 1.x gets bug fixes until 2028-06-21 and security fixes until 2028-12-21. Nothing else changes from 0.12.
- `1.x` is the default branch, `main` prepares 2.0.

## [0.12.0] - 2026-12-21

### Changed

- Requires the core 0.12.0. The domain `users` has two layers: `internal/users` (the model, its params, its seed
  and `Service`, the façade every other package goes through) and `internal/users/usersapi` (the typed handlers,
  `Response` and the HTTP tests). `routes.API` takes the configuration; `cmd/api` reads it from `.env` and stops
  on an interrupt or a SIGTERM after the requests in flight.
- `.golangci.yml` holds the limits of AGENTS.md, tests included, without exclusion: cyclomatic complexity 3,
  8 statements and 20 lines per function; `depguard` keeps HTTP out of the application layer. `orbel check` adds
  the nesting of blocks (1), the parameters of a constructor (2), vague names and linter directives.
- AGENTS.md is the single source of rules, with a self-check before handing back; `CLAUDE.md`,
  `.github/copilot-instructions.md` and `.cursor/rules/project.mdc` point to it. The skills follow the new layout.
- CI runs `orbel check`, the same command as on a laptop and in the `pre-commit` hook of `.githooks`
  (`git config core.hooksPath .githooks`). The `Lint` job is part of it: the ruleset no longer requires it.

## [0.11.0] - 2026-12-20

### Security

- Requires the core 0.11.0, with its security headers, and Go 1.26.12, the first 1.26 release without a known
  vulnerability of the standard library. The Dockerfile pins its images by digest, from `golang:1.26.12`.
- Requires the core 0.11.1: an MCP tool call goes through the middlewares, `POST /mcp` takes JSON from its own
  origin only, a route without a file answers 415 to a form, `If-Match` reads the `GET` route with its session,
  `make:api` writes no code taken from the OpenAPI document, and an upload keeps its extension only from an
  allowlist. `AGENTS.md`, the skill `orbel-validation` and `.env.example` describe what changes for the API.
- The API limits each client to 60 requests a minute (`app.Throttle`), and the email of a user to 254 characters.
- `.env.example` and `compose.yaml` warn that `APP_DEBUG=true` is for development only; `.env.example` shows
  `sslmode=verify-full` for a remote PostgreSQL.

## [0.10.0] - 2026-12-20

### Added

- Requires the core 0.10.0: a `GET` answers an `ETag` and `304` to a matching `If-None-Match`; `If-Match` on
  `PATCH`, `PUT` or `DELETE` answers `412` when the resource changed. `AGENTS.md` and the skills describe it.
- `TRUSTED_PROXIES` in `.env.example`: behind a load balancer, the rate limit counts each client by its own
  address.

### Security

- The skill `orbel-sessions` checks credentials against a stored hash (`bcrypt`) and answers the same `401` to a
  wrong email and a wrong password.

## [0.9.1] - 2026-12-20

### Fixed

- Requires the core 0.9.1: a value that does not fit its field, such as `Inf` for a number or `["a", 1]` for a
  list of strings, answers `422`, not `500`.

## [0.9.0] - 2026-12-20

### Changed

- Requires the core 0.9.0. The users domain follows the Go way: typed inputs `CreateParams`, `UpdateParams` and
  `ListParams` with `validate` tags in `params.go`, declared with `.Input(...)` and read with `orbel.Input[T](r)`;
  a `Response` struct with `NewResponse` in `response.go` (`resource.go` is removed); `data.Store` built by
  `NewHandler(app.Storage)`; plain Go tests that compare `Status`, `Header` and the decoded body.
- `DATABASE_URL` replaces `DB_CONNECTION`, `DB_HOST`, `DB_PORT`, `DB_DATABASE`, `DB_USERNAME` and `DB_PASSWORD`
  in `.env.example`: `sqlite:storage/database.sqlite` by default.
- `AGENTS.md` and the skills describe params, responses, `validate` tags and plain tests.

## [0.8.3] - 2026-12-20

### Fixed

- Requires the core 0.8.3: a damaged cache file is read as a missing entry, so the rate limit no longer answers
  `500` to a client until its window ends.

## [0.8.2] - 2026-12-20

### Fixed

- Requires the core 0.8.2: a JSON table never gives the id of a deleted row to the next row.

## [0.8.1] - 2026-12-20

### Security

- Requires the core 0.8.1, which listens on `HOST` (`127.0.0.1` by default).
- `HOST=127.0.0.1` in `.env.example`: the API answers this computer only. The Dockerfile and `compose.yaml` set
  `HOST=0.0.0.0` inside the container, whose port stays published on `127.0.0.1` of the host.
- CI job `Security`: `govulncheck` on the code, the SQLite driver and Go.
- Dependabot updates the Go modules and the images of the Dockerfile every week.

## [0.8.0] - 2026-12-20

### Changed

- Requires the core 0.8.0. `routes.API()` returns `(*orbel.App, error)`, `cmd/api` stops with the error of
  `app.Run()` (which now shuts down gracefully on SIGTERM), `cmd/orbel` passes `routes.API` to `console.Run`.
- The handlers pass `r.Context()` to the repository, `users.Seed` takes a `context.Context`, the tests use
  `AssertOK`. `AGENTS.md` and the skills show the context first.
- `AGENTS.md` and the skill `orbel-sessions` show the rate limit as `app.Use(app.Throttle(60, time.Minute))`.
- The lint allows 5 parameters: 4, plus the `context.Context`.

## [0.7.0] - 2026-12-20

### Added

- `orbel make:api openapi.json` in `AGENTS.md`, `README.md` and the skill `orbel-domain`.

### Changed

- Requires `github.com/orbelhq/go-framework` v0.7.0: `orbel make:api`, panics answered as a 500 problem,
  server timeouts.
- `dupl` skips `routes/`: the routes of each domain share one shape on purpose.

## [0.6.0] - 2026-12-20

### Added

- `internal/users/seed.go` (`app.Seeds(users.Seed)`, 20 fake users for `orbel db:seed`) and `users.Example`,
  which documents the responses with `.Returns(...)` in the OpenAPI document and `/docs`.
- `Dockerfile` (static binary on distroless, non-root), `compose.yaml` and `.dockerignore`: `orbel up`,
  `orbel logs -f api`, `orbel down`.
- `.mcp.json` (`go run ./cmd/orbel mcp`) and the skills of `.ai/skills`: `orbel-domain`, `orbel-endpoint`,
  `orbel-validation`, `orbel-data`, `orbel-testing`, `orbel-sessions`, `orbel-mcp`, `orbel-versioning`, copied
  for the agents by `orbel ai:install`.
- `SESSION_COOKIE=false` in `.env.example`; `storage/uploads` ignored by Git.

### Changed

- Requires `github.com/orbelhq/go-framework` v0.6.0: uploads, cookie sessions with CSRF, `orbel db:seed`,
  `orbel make:resource`, `orbel mcp`, `.Returns(...)` and `orbel ai:install`.
- `routes/v1.go` holds one line per domain, `userRoutes(r, app)`; the routes of users are in `routes/users.go`, the
  file `orbel make:resource` writes for a new domain.

## [0.5.0] - 2026-12-20

### Added

- The SQLite driver (`modernc.org/sqlite`, pure Go) imported in `routes/api.go`, `DB_CONNECTION=sqlite` and
  `STORAGE_DRIVER=json` in `.env.example`, and the migration `database/migrations/0001_create_users.sql`:
  `orbel migrate`, then `STORAGE_DRIVER=database` stores the users in `storage/database.sqlite`.

### Changed

- Requires `github.com/orbelhq/go-framework` v0.5.0: the SQL database, `orbel migrate`, `orbel migrate:status`
  and `orbel make:migration`.

## [0.4.0] - 2026-12-20

### Changed

- Requires `github.com/orbelhq/go-framework` v0.4.0: deprecated versions, the cache in `storage/cache` with
  `orbel cache:clear`, Bearer sessions and the rate limit. AGENTS.md says where each goes.

## [0.3.0] - 2026-12-20

### Changed

- Requires `github.com/orbelhq/go-framework` v0.3.0: `/docs` and `orbel openapi`, middlewares with `app.Use()` and
  `orbel.CORS()`, `X-Request-Id` on every response.

## [0.2.1] - 2026-12-20

### Changed

- Start a project with `orbel new my-api --lang=go`, then `orbel serve`: README and AGENTS.md use the global
  `orbel` command.
- Requires `github.com/orbelhq/go-framework` v0.2.1, whose `list --json` gives the version the global `orbel`
  command reads.

## [0.2.0] - 2026-12-20

### Added

- A users domain in `internal/users/`: model, resource and a handler with a full CRUD (`List`, `Get`,
  `Create`, `Update`, `Delete`), stored in `storage/data/users.json`, with HTTP tests.
- `routes/v1.go`, the contract of version 1, and `routes/api.go`, which declares the versions.
- `cmd/api`, the API as a single binary, and `cmd/orbel`, the project command (`list`, `routes`, `check`, `serve`).
- Requires `github.com/orbelhq/go-framework` v0.2.0: path parameters with `r.PathValue()`.
- `AGENTS.md`, golangci-lint limits and CI on Go 1.26 and 1.27.

[Unreleased]: https://github.com/orbelhq/go/compare/v2.11.0...2.x
[2.11.0]: https://github.com/orbelhq/go/compare/v2.10.0...v2.11.0
[2.10.0]: https://github.com/orbelhq/go/compare/v2.9.1...v2.10.0
[2.9.1]: https://github.com/orbelhq/go/compare/v2.9.0...v2.9.1
[2.9.0]: https://github.com/orbelhq/go/compare/v2.8.0...v2.9.0
[2.8.0]: https://github.com/orbelhq/go/compare/v2.7.0...v2.8.0
[2.7.0]: https://github.com/orbelhq/go/compare/v2.6.0...v2.7.0
[2.6.0]: https://github.com/orbelhq/go/compare/v2.5.0...v2.6.0
[2.5.0]: https://github.com/orbelhq/go/compare/v2.4.0...v2.5.0
[2.4.0]: https://github.com/orbelhq/go/compare/v2.3.0...v2.4.0
[2.3.0]: https://github.com/orbelhq/go/compare/v2.2.0...v2.3.0
[2.2.0]: https://github.com/orbelhq/go/compare/v2.1.0...v2.2.0
[2.1.0]: https://github.com/orbelhq/go/compare/v2.0.0...v2.1.0
[2.0.0]: https://github.com/orbelhq/go/compare/v1.1.0...v2.0.0
[1.2.0]: https://github.com/orbelhq/go/compare/v1.1.1...v1.2.0
[1.1.1]: https://github.com/orbelhq/go/compare/v1.1.0...v1.1.1
[1.1.0]: https://github.com/orbelhq/go/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/orbelhq/go/compare/v0.12.0...v1.0.0
[0.12.0]: https://github.com/orbelhq/go/compare/v0.11.0...v0.12.0
[0.11.0]: https://github.com/orbelhq/go/compare/v0.10.0...v0.11.0
[0.10.0]: https://github.com/orbelhq/go/compare/v0.9.1...v0.10.0
[0.9.1]: https://github.com/orbelhq/go/compare/v0.9.0...v0.9.1
[0.9.0]: https://github.com/orbelhq/go/compare/v0.8.3...v0.9.0
[0.8.3]: https://github.com/orbelhq/go/compare/v0.8.2...v0.8.3
[0.8.2]: https://github.com/orbelhq/go/compare/v0.8.1...v0.8.2
[0.8.1]: https://github.com/orbelhq/go/compare/v0.8.0...v0.8.1
[0.8.0]: https://github.com/orbelhq/go/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/orbelhq/go/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/orbelhq/go/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/orbelhq/go/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/orbelhq/go/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/orbelhq/go/compare/v0.2.1...v0.3.0
[0.2.1]: https://github.com/orbelhq/go/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/orbelhq/go/releases/tag/v0.2.0
