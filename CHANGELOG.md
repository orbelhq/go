# Changelog

All notable changes are documented here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/)
and the project uses [Semantic Versioning](https://semver.org/).

## [Unreleased]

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

[Unreleased]: https://github.com/orbelhq/go/compare/v0.5.0...HEAD
[0.5.0]: https://github.com/orbelhq/go/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/orbelhq/go/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/orbelhq/go/compare/v0.2.1...v0.3.0
[0.2.1]: https://github.com/orbelhq/go/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/orbelhq/go/releases/tag/v0.2.0
