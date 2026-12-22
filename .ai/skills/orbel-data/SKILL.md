---
name: orbel-data
description: Store the data of an Orbel Go API (JSON files or SQL, migrations, seeds). Use when moving to a database, writing a migration, a query or fake rows.
---

# Store data

The `Service` of a domain keeps its model in a `*store.Table`: `store.NewTable[Product](storage)` gives
`Paginate`, `Find`, `FindMany`, `First`, `Create`, `Update` and `Delete` on the table `products`, named after the
model. Each takes the context first: `s.table.Find(ctx, id)`. `Create` and `Update` take the params of the request;
`Paginate(ctx, page, filter, store.SortBy("-id"))` a struct whose json fields filter the rows.

| `.env` | Where rows live |
| --- | --- |
| `STORAGE_DRIVER=json` (default) | One JSON file per table: `storage/data/products.json` |
| `STORAGE_DRIVER=database` | The table `products` of the database of `DATABASE_URL` |

Tables work the same with both. `DATABASE_URL` is `sqlite:storage/database.sqlite`,
`postgres://user:password@host:5432/name` or `mysql://user:password@host:3306/name`. For PostgreSQL or MySQL,
import its driver in `routes/api.go` in place of SQLite: `github.com/jackc/pgx/v5/stdlib` or
`github.com/go-sql-driver/mysql`.

## Migrations

```bash
orbel make migration create_products   # database/migrations/0002_create_products.sql
orbel migrate                          # applies the new files, each in a transaction
orbel migrate status                   # applied or pending
```

A table has an integer `id` primary key. A migration already applied is never edited: add one.

## Queries

`app.DB()` is a `*sql.DB`, given to the `Service` that needs it. Values always go through placeholders:
`db.QueryContext(ctx, "SELECT ... WHERE price <= ?", highest)` (`$1` on PostgreSQL). Paginate every list; never
query inside a loop over rows: `FindMany(ctx, ids)` reads the rows of many ids at once.

## Seeds

The rows of a domain are in `database/seeds/products.go`, `func Products(ctx context.Context, seed *store.Seeder)
error`, added in `routes/api.go` with `app.AddSeeds(seeds.Users, seeds.Products)`. It returns `seed.Table(ctx,
"products", 20, fakeProduct)`, where `func fakeProduct(fake *store.Fake, n int) any` returns the `products.CreateParams` of
row n, made with `fake.Name()`, `fake.Email()`, `fake.Sentence(6)`, `fake.Number(1, 100)`, `fake.Bool()`, `fake.Date()` or
`store.Pick(fake, values)`. `orbel db seed` runs them.
