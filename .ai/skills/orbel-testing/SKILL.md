---
name: orbel-testing
description: Test an Orbel Go API with HTTP tests. Use when adding or changing an endpoint, or when orbel check fails.
---

# Test

HTTP tests of each endpoint live beside the façade of its domain, in `internal/<domain>/<domain>_test.go`, in the
package `<domain>_test`, and use the names of the façade. The tests of the API as a whole, such as `/health` or the
`Accept-Version` header, are in `routes/api_test.go`. They hold to the limits of AGENTS.md too: one `if` per test
at most, no block inside a loop. Gather what a test checks in one comparison:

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

// want fails the test when what the action gave is not what it should.
func want(t *testing.T, action string, got, expected []any) {
	t.Helper()

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("%s = %v, want %v", action, got, expected)
	}
}
```

- Each test gets its own empty storage and cache.
- A body is any value marshalled to JSON: the params of the domain, or a map to send a wrong type.
- A list decodes into `struct{ Body []products.Response `json:"data"`; Meta store.Meta }`; the errors of a
  `422` into `struct{ Errors map[string][]string }`.
- Headers come in pairs: `api.Get("/v1/me", "Authorization", "Bearer "+token)`.
- Upload: `api.PostForm("/v1/avatars", orbeltest.Form{"name": "Ada", "avatar": orbeltest.File("ada.png", png)})`.
- A setup shared by tests goes in a helper that starts with `t.Helper()` and returns the client: `withOneProduct(t)`.
  The helpers of a domain are in `internal/<domain>/helpers_test.go`; a test package has its own `want`.
- A test is never skipped, weakened or mocked to pass: fix the code. `orbel check` runs the tests with `-race`.
