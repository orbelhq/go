---
name: orbel-testing
description: Test an Orbel Go API with HTTP tests. Use when adding or changing an endpoint, or when orbel check fails.
---

# Test

One HTTP test per endpoint, next to the code, in `internal/<domain>/<domain>_test.go`, written as plain Go tests:
send a request, then compare `Status`, `Header` and the decoded body with `if` and `t.Errorf`.

```go
func TestAProductIsCreated(t *testing.T) {
	api := orbeltest.New(t, routes.API)

	res := api.Post("/v1/products", products.CreateParams{Name: "Lamp", Price: 35.5})

	if res.Status != http.StatusCreated || res.Header.Get("Location") != "/v1/products/1" {
		t.Fatalf("POST /v1/products = %d, Location %q; body: %s", res.Status, res.Header.Get("Location"), res.Body)
	}

	var created struct{ Data products.Response }

	res.Decode(&created)

	if created.Data.Name != "Lamp" {
		t.Errorf("name = %q, want Lamp", created.Data.Name)
	}

	var invalid struct{ Errors map[string][]string }

	api.Post("/v1/products", products.CreateParams{}).Decode(&invalid)

	if want := []string{"The name field is required."}; !reflect.DeepEqual(invalid.Errors["name"], want) {
		t.Errorf("errors.name = %v, want %v", invalid.Errors["name"], want)
	}
}
```

- Each test gets its own empty storage and cache.
- A body is any value marshalled to JSON: the params of the domain, or a map to send a wrong type.
- A list decodes into `struct{ Data []products.Response; Meta data.Meta }`.
- Headers come in pairs: `api.Get("/v1/me", "Authorization", "Bearer "+token)`.
- Upload: `api.PostForm("/v1/avatars", orbeltest.Form{"name": "Ada", "avatar": orbeltest.File("ada.png", png)})`.
- `orbel check` runs gofmt, go vet, golangci-lint and the tests: the work is done when it passes.
