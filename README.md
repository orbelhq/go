<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset=".github/art/orbel-logotype-reverse.svg">
    <img src=".github/art/orbel-logotype.svg" alt="Orbel" width="260">
  </picture>
</p>

<p align="center"><strong>Ship APIs at the speed of thought.</strong></p>

## About

The starting point of an Orbel API in Go. Clone it, then write your routes in `routes/v1.go` and your code in
`internal/`. The core lives in [orbelhq/go-framework](https://github.com/orbelhq/go-framework).

## Getting Started

You need Go 1.26 or later.

```bash
git clone https://github.com/orbelhq/go my-api
cd my-api
cp .env.example .env
go run ./cmd/orbel serve
```

Then try it:

```bash
curl -X POST localhost:8000/v1/users -H 'Content-Type: application/json' \
  -d '{"email": "ada@example.com", "name": "Ada"}'
curl localhost:8000/v1/users
```

`go run ./cmd/orbel list` shows every command, and [AGENTS.md](AGENTS.md) explains where code goes.

## License

MIT, see [LICENSE](LICENSE).
