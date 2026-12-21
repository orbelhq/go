<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset=".github/art/orbel-logotype-reverse.svg">
    <img src=".github/art/orbel-logotype.svg" alt="Orbel" width="260">
  </picture>
</p>

<p align="center"><strong>Ship APIs at the speed of thought.</strong></p>

<p align="center">
  <a href="https://github.com/orbelhq/go/actions/workflows/ci.yml"><img src="https://github.com/orbelhq/go/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue" alt="License"></a>
</p>

## About

The starting point of an Orbel API in Go. Add a domain with `orbel make resource Product name:string`, create the
domains of an OpenAPI document with `orbel make api openapi.json`, or write your routes in `routes/` and your code
in `internal/`. The core lives in [orbelhq/go-framework](https://github.com/orbelhq/go-framework), and the guide is
on [orbelhq.com](https://orbelhq.com/go/1.x/installation).

## Getting Started

You need Go 1.26.12 or later, Git, and the `orbel` command ([install it](https://github.com/orbelhq/cli)):

```bash
orbel new my-api --lang=go
cd my-api
orbel ai install   # copies the skills of .ai/skills for your coding agent
orbel serve        # or orbel up, with Docker
```

Then try it:

```bash
curl -X POST localhost:8000/v1/users -H 'Content-Type: application/json' \
  -d '{"email": "ada@example.com", "name": "Ada"}'
curl localhost:8000/v1/users
```

Or open http://localhost:8000/docs to read and try every route.

`orbel list` shows every command, and [AGENTS.md](AGENTS.md) explains where code goes and the limits the code
keeps. `orbel check` verifies the work; `git config core.hooksPath .githooks` runs it before each commit. Without
the `orbel` command, `go run ./cmd/orbel` takes the same arguments.

## Versions

The skeleton shares its major and minor numbers with the core: the skeleton 1.0 requires the core v1.0. The default
branch `1.x` holds the current version and `main` the next major one. See the
[release policy](https://github.com/orbelhq/go-framework/blob/1.x/RELEASES.md).

## Code of Conduct

Please read and respect the [Code of Conduct](https://github.com/orbelhq/.github/blob/main/CODE_OF_CONDUCT.md).

## Security Vulnerabilities

Please do not open a public issue for a security problem: follow the
[security policy](https://github.com/orbelhq/go-framework/security/policy).

## License

MIT, see [LICENSE](LICENSE).
