# Changelog

All notable changes are documented here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/)
and the project uses [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added

- A users domain in `internal/users/`: model, resource and a full CRUD controller, stored in
  `storage/data/users.json`, with HTTP tests.
- `routes/v1.go`, the contract of version 1, and `routes/api.go`, which declares the versions.
- `cmd/api`, the API as a single binary, and `cmd/orbel`, the project command (`list`, `routes`, `check`, `serve`).
- `AGENTS.md`, golangci-lint limits and CI on Go 1.26 and 1.27.
