package feature_test

import (
	"net/http"
	"reflect"
	"testing"

	"github.com/orbelhq/go-framework/orbeltest"
	"github.com/orbelhq/go-framework/problem"
	"github.com/orbelhq/go-framework/store"

	"app/routes"
)

func TestTheAcceptVersionHeaderSelectsTheVersion(t *testing.T) {
	res := orbeltest.New(t, routes.API).Get("/users/42", "Accept-Version", "1")

	var missing problem.Error

	res.Decode(&missing)
	want(t, "GET /users/42 with Accept-Version: 1", []any{res.Status, missing.Detail},
		[]any{http.StatusNotFound, "User 42 does not exist."})
}

func TestHealthAnswersOk(t *testing.T) {
	res := orbeltest.New(t, routes.API).Get("/health")

	want(t, "GET /health", []any{res.Status, string(res.Body)},
		[]any{http.StatusOK, `{"data":{"status":"ok"}}`})
}

func TestTheSeedAddsTwentyUsers(t *testing.T) {
	api := orbeltest.New(t, routes.API)
	counts, err := api.App().Seed(t.Context())

	var list struct{ Meta store.Meta }

	api.Get("/v1/users").Decode(&list)
	want(t, "Seed, then GET /v1/users", []any{counts["users"], err, list.Meta.Total}, []any{20, nil, 20})
}

func TestEachClientIsLimitedTo60RequestsAMinute(t *testing.T) {
	res := orbeltest.New(t, routes.API).Get("/v1/users")

	want(t, "RateLimit-Limit, RateLimit-Remaining",
		[]any{res.Header.Get("RateLimit-Limit"), res.Header.Get("RateLimit-Remaining")}, []any{"60", "59"})
}

// want fails the test when what the action gave is not what it should.
func want(t *testing.T, action string, got, expected []any) {
	t.Helper()

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("%s = %v, want %v", action, got, expected)
	}
}
