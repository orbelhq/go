---
name: orbel-data
description: Store the data of an Orbel Go API (JSON files or SQL, migrations, seeds). Use when moving to a database, writing a migration, a query or fake rows.
---

# Store data

The service of a domain opens its table: `store.NewTable[Product](storage)`, the table `products`, named after the model.
Each call takes the context first:

| Call | What it does |
| --- | --- |
| `Paginate(ctx, page, filter{Name: name}, store.SortBy("-id"))` | A page of the rows with equal values: a field tagged `omitempty` is left out when it is empty |
| `Find(ctx, id)`, `FindMany(ctx, ids)`, `First(ctx, filter)` | One row, or many at once |
| `Create(ctx, values)` | Adds a row, and gives it with its id |
| `Update(ctx, id, values, checks...)`, `Delete(ctx, id, checks...)` | Changes or removes a row, once the checks accept it |
| `Change(ctx, id, rule)` | Reads, decides and writes in one step |

The model is a struct with json tags in snake_case and an `ID int`. A field tagged `store:"unique"`, with a `UNIQUE`
constraint in the migration, answers `422` when its value is taken.

A business rule is a method of the model, in `<model>.go`. It changes the model, or returns a `domain.Refused`, answered
with `409`:

```go
func (u *User) Deactivate() error {
	if !u.Active {
		return domain.Refused("The user is already deactivated.")
	}

	u.Active = false

	return nil
}
```

The service calls `s.table.Change(ctx, id, (*User).Deactivate)`: of two requests at once, the second gets what the first
stored. Writes of several tables that hold together go in `storage.Transaction(ctx, func(ctx context.Context) error {...})`.

`DATABASE_URL` is `sqlite:storage/database.sqlite` by default, `postgres://user:password@host:5432/name` or
`mysql://user:password@host:3306/name`. For PostgreSQL or MySQL, import its driver in `bootstrap/app.go` in place of SQLite:
`github.com/jackc/pgx/v5/stdlib` or `github.com/go-sql-driver/mysql`.

## Migrations

```bash
orbel make migration create_products   # database/migrations/0002_create_products.sql
orbel migrate                          # applies the new files, in order
orbel migrate status                   # applied or pending
```

Write the SQL of your database, with an integer `id` that it gives itself. An applied migration is never edited: add one.
On PostgreSQL and MySQL, a file fails after 5 seconds behind a transaction that holds its table: run it again. On MySQL,
write one `CREATE`, `ALTER` or `DROP` per file, as those before a failure stay. On PostgreSQL, index a large table in a file
of its own, with the first line `-- orbel:no-transaction` and one `CREATE INDEX CONCURRENTLY`.

## Queries

A query that a table does not have goes through `storage.Connection(ctx)`, in the service: it joins the transaction of the
context. Values are always arguments, never in the text of a query:
`QueryContext(ctx, "SELECT ... WHERE price <= ?", highest)` (`$1` on PostgreSQL). Paginate every list; never query inside a
loop: `FindMany(ctx, ids)` reads many rows at once.

## Seeds

`orbel make seed products` writes `database/seeds/products.go` and adds it to `app.Seeds(...)` in `bootstrap/app.go`. It
creates fake rows through the service, with `seeder.Add("products", 20, ...)`. A seed comes after those whose rows it
names. `examples/flat/database/seeds/` is an example. `Fake` gives `Name()`, `Email()`, `Word()`, `Sentence(6)`,
`Number(1, 100)`, `Bool()`, `Date()` and `store.Pick(fake, []string{"draft", "published"})`. `orbel db seed` runs them
all, in the order of that call; `orbel db reset` erases the database and applies the migrations again.
