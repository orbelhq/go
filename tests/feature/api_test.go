package feature_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/orbelhq/go-framework/v2/orbeltest"

	orbel "github.com/orbelhq/go-framework/v2"

	"app/routes"
)

func TestTheAPIIsHealthy(t *testing.T) {
	for _, path := range []string{"/health", "/ready"} {
		want(t, orbeltest.New(t, routes.API).Get(path), `{"data":{"status":"ok"}}`)
	}
}

func TestEachClientMaySend60RequestsAMinute(t *testing.T) {
	header := orbeltest.New(t, routes.API).Get("/v1/users").Header

	if limit, left := header.Get("RateLimit-Limit"), header.Get("RateLimit-Remaining"); limit != "60" || left != "59" {
		t.Errorf("RateLimit-Limit, RateLimit-Remaining = %s, %s, want 60, 59", limit, left)
	}
}

func TestAClientMayChooseTheVersionInAHeader(t *testing.T) {
	res := orbeltest.New(t, routes.API).Get("/users/42", "Accept-Version", "1")

	if res.Status != http.StatusNotFound || !strings.Contains(string(res.Body), "Nothing in users has the id 42.") {
		t.Errorf("GET /users/42 = %d %s, want 404 and the missing id", res.Status, res.Body)
	}
}

func TestTheOpenAPIDocumentDescribesEveryRoute(t *testing.T) {
	api := orbeltest.New(t, routes.API, func(cfg *orbel.Config) { cfg.Debug, cfg.Name = true, "Shop" })

	var document struct {
		Info  struct{ Title string }
		Paths map[string]map[string]any
	}

	api.Get("/openapi.json").Decode(&document)

	for path, method := range map[string]string{
		"/v1/users": "post", "/v1/users/{id}": "patch", "/v1/users/{id}/deactivate": "post",
	} {
		if document.Info.Title != "Shop" || document.Paths[path][method] == nil {
			t.Errorf("%s: %s %s is missing", document.Info.Title, method, path)
		}
	}
}

func TestEveryRouteBelongsToAVersion(t *testing.T) {
	declared := slices.Collect(orbeltest.New(t, routes.API).App().Endpoints())

	if slices.ContainsFunc(declared, func(route *orbel.Route) bool { return route.Version == 0 }) {
		t.Errorf("routes = %v, want each of them in a version", declared)
	}
}

func TestTheSeedsAdd20UsersOnce(t *testing.T) {
	app := orbeltest.New(t, routes.API).App()

	if counts, err := app.Seed(t.Context()); err != nil || counts["users"] != 20 {
		t.Errorf("Seed = %v, %v, want 20 users", counts, err)
	}

	if _, err := app.Seed(t.Context()); err == nil {
		t.Error("Seed twice = nil, want the email already taken")
	}
}

// want fails the test unless the response is 200 with the body.
func want(t *testing.T, res *orbeltest.Response, body string) {
	t.Helper()

	if res.Status != http.StatusOK || string(res.Body) != body {
		t.Errorf("answer = %d %s, want 200 %s", res.Status, res.Body, body)
	}
}
