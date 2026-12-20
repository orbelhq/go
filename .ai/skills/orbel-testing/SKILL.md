---
name: orbel-testing
description: Test an Orbel Go API with HTTP tests. Use when adding or changing an endpoint, or when orbel check fails.
---

# Test

One HTTP test per endpoint, next to the code, in `internal/<domain>/<domain>_test.go`:

```go
func TestAProductIsCreated(t *testing.T) {
	api := orbeltest.New(t, routes.API)

	api.Post("/v1/products", orbel.JSON{"name": "Lamp", "price": 35.5}).
		AssertCreated().
		AssertHeader("Location", "/v1/products/1").
		AssertJSONPath("data.name", "Lamp")
	api.Get("/v1/products?sort=-id").AssertOk().AssertJSONPath("meta.total", 1)
	api.Post("/v1/products", orbel.JSON{}).AssertUnprocessable().
		AssertJSONPath("errors.name", []string{"The name field is required."})
}
```

- Each test gets its own empty storage and cache.
- Headers come in pairs: `api.Get("/v1/me", "Authorization", "Bearer "+token)`.
- Reuse a value of a response: `token, _ := response.JSONPath("data.token").(string)`.
- Upload: `api.PostForm("/v1/avatars", orbeltest.Form{"name": "Ada", "avatar": orbeltest.File("ada.png", png)})`.
- `orbel check` runs gofmt, go vet, golangci-lint and the tests: the work is done when it passes.
