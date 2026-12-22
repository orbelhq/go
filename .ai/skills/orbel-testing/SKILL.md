---
name: orbel-testing
description: Test an Orbel Go API with HTTP tests. Use when adding or changing an endpoint, or when orbel check fails.
---

# Test

Every test lives in `tests/feature/`, a file per domain, in the package `feature_test`. It calls the API as a client
does, and names a domain through its façade only. The tests hold to the limits of AGENTS.md too: one `if` per test at most, no block inside a loop.
Gather what a test checks in one comparison:

```go
func TestAProductIsCreated(t *testing.T) {
	api := orbeltest.New(t, routes.API)
	res := api.Post("/v1/products", products.CreateParams{Name: "Lamp", Price: 35.5})

	var created struct {
		Body products.Response `json:"data"`
	}

	res.Decode(&created)
	want(t, "POST /v1/products", []any{res.Status, res.Header.Get("Location"), created.Body.Name},
		[]any{http.StatusCreated, "/v1/products/1", "Lamp"})
}
```

- `want`, in `support_test.go`, fails the test when the two lists differ.
- Each test gets its own empty storage and cache.
- A body is any value marshalled to JSON: the params of the domain, or a map to send a wrong type.
- A list decodes into `struct{ Body []products.Response `json:"data"`; Meta store.Meta }`; the errors of a
  `422` into `struct{ Errors map[string][]string }`.
- Headers come in pairs: `api.Get("/v1/me", "Authorization", "Bearer "+token)`.
- Upload: `api.PostForm("/v1/avatars", orbeltest.Form{"name": "Ada", "avatar": orbeltest.File("ada.png", png)})`.
- A setup shared by the tests is a function of `support_test.go` that starts with `t.Helper()` and returns the client: `withOneProduct(t)`.
- A test is never skipped, weakened or mocked to pass: fix the code. `orbel check` runs the tests with `-race`.
