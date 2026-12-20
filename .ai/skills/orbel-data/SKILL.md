---
name: orbel-data
description: Store the data of an Orbel Go API (JSON files or SQL, migrations, seeds). Use when moving to a database, writing a migration, a query or fake rows.
---

# Store data

`data.NewStore[Product](storage)` gives `Paginate`, `Get`, `Create`, `Update` and `Delete` on the table
`products`, named after the model. Each takes the request context first: `h.products.Get(r.Context(), r.ID())`.
`Create` and `Update` take the params of the request, `Paginate` the filters of a `ListParams`.

| `.env` | Where rows live |
| --- | --- |
| `STORAGE_DRIVER=json` (default) | One JSON file per table: `storage/data/products.json` |
| `STORAGE_DRIVER=database` | The table `products` of the database of `DATABASE_URL` |

Stores work the same with both. `DATABASE_URL` is `sqlite:storage/database.sqlite`,
`postgres://user:password@host:5432/name` or `mysql://user:password@host:3306/name`. For PostgreSQL or MySQL,
import its driver in `routes/api.go` in place of SQLite: `github.com/jackc/pgx/v5/stdlib` or
`github.com/go-sql-driver/mysql`.

## Migrations

```bash
orbel make:migration create_products   # database/migrations/0002_create_products.sql
orbel migrate                          # applies the new files, each in a transaction
orbel migrate:status                   # applied or pending
```

A table of a store has an integer `id` primary key. A migration already applied is never edited: add one.

## Queries

`app.DB` is a `*sql.DB`. Values always go through placeholders: `app.DB.QueryContext(ctx, "SELECT ... WHERE
price <= ?", max)` (`$1` on PostgreSQL). Paginate every list; never query inside a loop over rows.

## Seeds

A domain has `func Seed(ctx context.Context, seed *data.Seeder)` in `internal/<domain>/seed.go`, added in
`routes/api.go` with `app.Seeds(products.Seed)`. `seed.Table(ctx, "products", 20, func(fake *data.Fake, n int) any
{ return CreateParams{...} })` with `fake.Name()`, `fake.Email()`, `fake.Sentence(6)`, `fake.Number(1, 100)`,
`fake.Bool()`, `fake.Date()`, `data.Pick(fake, values)`. `orbel db:seed` runs them.
