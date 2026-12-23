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
domain, `users`, shows the shape of one, a façade and four layers. HTTP tests and a Docker setup come with it, so you
can run your API and add your own domains right away.

## Getting Started

You need Go 1.26.12 or later, Git, and the `orbel` command ([install it](https://github.com/orbelhq/cli)):

```bash
git clone --branch=1.x https://github.com/orbelhq/go my-api
cd my-api
rm -rf .git && git init
cp .env.example .env
orbel serve        # or orbel up, with Docker
```

Your API answers on http://localhost:8000. Try it:

```bash
curl -X POST localhost:8000/v1/users -H 'Content-Type: application/json' \
     -d '{"email": "ada@example.com", "name": "Ada"}'

curl localhost:8000/v1/users/1
```

Or open http://localhost:8000/docs to read and try every route. Without the `orbel` command, `go run ./cmd/orbel` takes
the same arguments. `orbel new my-api --lang=go` starts a project of Orbel 2.

## Project Structure

| Path | What it holds |
| --- | --- |
| `routes/api.go` | The middlewares of your API and its versions: one line per domain |
| `internal/users/` | An example domain: its façade `users.go`, and four layers: `interfaces/` (routes, handler, response), `application/` (use cases), `domain/` (model), `infrastructure/` (table) |
| `tests/feature/` | HTTP tests, run without a server: `api_test.go`, and a folder per domain |
| `database/migrations/` | The SQL migrations of `orbel migrate` |
| `database/seeds/` | The rows of development of `orbel db seed`, a file per domain |
| `cmd/api/`, `cmd/orbel/` | The API, and the command line of the project |
| `storage/` | The JSON files used to store data, and the cache |
| `.env.example` | Configuration |
| `AGENTS.md`, `.ai/skills/` | Conventions and step-by-step recipes for you and your coding agent |

## Commands

| Command | What it does |
| --- | --- |
| `orbel make resource Product name:string` | Create a domain, with its routes and its test |
| `orbel make api openapi.json` | Create the domains of an OpenAPI document |
| `orbel routes` | List the routes |
| `orbel check` | Run the checks and the tests |
| `orbel ai install` | Copy the skills of `.ai/skills` for your coding agent |

`orbel list` shows every command.

## Before Going Online

The routes of `internal/users/interfaces/routes.go` are an example, open to anyone: protect those that change data with
`RequireSession()`, or remove them. Keep `APP_DEBUG=false` on a server.

## Documentation

The guide is on [orbelhq.com](https://orbelhq.com/go/1.x/installation): start with [your first
endpoint](https://orbelhq.com/go/1.x/first-endpoint).

## Versions

The skeleton shares its major and minor numbers with the core: the skeleton 1.2 requires the core v1.2. The branch
`1.x` holds Orbel 1, which receives bug and security fixes for its support period, and the default branch `2.x` the
current version. See the [release policy](https://github.com/orbelhq/go-framework/blob/1.x/RELEASES.md).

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
