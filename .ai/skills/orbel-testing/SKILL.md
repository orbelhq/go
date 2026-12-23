---
name: orbel-testing
description: Test an Orbel Go API with HTTP tests. Use when adding or changing an endpoint, or when orbel check fails.
---

# Test

`tests/feature/<domain>/<domain>_test.go` calls the routes of a domain as a client does. The API as a whole, such as
`/health`, is in `tests/feature/api_test.go`. The tests keep the limits of AGENTS.md.

```go
func TestAMissingFieldIsRefusedByName(t *testing.T) {
	res := orbeltest.New(t, bootstrap.API).Post("/v1/products", json.RawMessage(`{"name":"Lamp"}`))

	if res.Status != http.StatusUnprocessableEntity || !strings.Contains(string(res.Body), `"price":["The price field`) {
		t.Errorf("POST = %d %s, want 422 on price", res.Status, res.Body)
	}
}
```

- `orbeltest.New(t, bootstrap.API)` gives each test an API of its own: a database whose tables the migrations just
  created, an empty cache and empty uploads. With SQLite, this database is a file of the test. On PostgreSQL or MySQL, it is
  `app_test` beside the `app` of `DATABASE_URL`: create it once. Its tests then follow each other, without `t.Parallel`. It calls the API without a server: `Get`, `Post`, `Put`, `Patch`, `Delete`.
- A body is any value marshalled to JSON: the params of the domain, or a `json.RawMessage` to send exactly that text.
- `res.Decode(&created)` reads the JSON of the answer into a struct, `struct{ Body products.Response `json:"data"` }`.
- A function changes the settings: `orbeltest.New(t, bootstrap.API, func(cfg *orbel.Config) { cfg.Debug = true })`.
- Headers come in pairs: `api.Get("/v1/me", "Authorization", "Bearer "+token)`.
- Upload: `api.PostForm("/v1/avatars", orbeltest.Form{"name": "Ada", "avatar": orbeltest.File("ada.png", png)})`.
- A setup shared by tests is a function that starts with `t.Helper()` and returns the client: `apiWithAda(t)`.
- A rule with many cases is tested on the model, without HTTP, in `tests/unit/`.
- Cover the success with its whole body, each rule that refuses, and an unknown id. A test is never skipped, weakened or
  mocked to pass: fix the code. `orbel check` runs the tests with `-race`.
