<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset=".github/art/orbel-logotype-reverse.svg">
    <img src=".github/art/orbel-logotype.svg" alt="Orbel" width="260">
  </picture>
</p>

<p align="center"><strong>Ship APIs at the speed of thought.</strong></p>

## About

The starting point of an Orbel API in Go. Add a domain with `orbel make resource Product name:string`, create the
domains of an OpenAPI document with `orbel make api openapi.json`, or write your routes in `routes/` and your code
in `internal/`. The core lives in [orbelhq/go-framework](https://github.com/orbelhq/go-framework).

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

## License

MIT, see [LICENSE](LICENSE).
