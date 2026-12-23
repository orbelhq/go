package users_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/orbelhq/go-framework/v2/orbeltest"

	"app/bootstrap"
)

const (
	// sent is what a client gives to create Ada, and ada the user that the API then shows.
	sent = `{"email":"ada@example.com","name":"Ada"}`
	ada  = `{"id":1,"email":"ada@example.com","name":"Ada","active":true}`
)

func TestTheUsersAreListedWithTheirPage(t *testing.T) {
	api := apiWithAda(t)
	api.Post("/v1/users", json.RawMessage(`{"email":"alan@example.com","name":"Alan"}`))

	want(t, api.Get("/v1/users?name=Ada&sort=-id"), answer{http.StatusOK,
		`{"data":[` + ada + `],"meta":{"page":1,"per_page":20,"total":1,"last_page":1}}`})
}

func TestAUserIsCreatedWithItsLocationActive(t *testing.T) {
	res := orbeltest.New(t, bootstrap.API).Post("/v1/users", json.RawMessage(sent))
	want(t, res, answer{http.StatusCreated, `{"data":` + ada + `}`})

	if location := res.Header.Get("Location"); location != "/v1/users/1" {
		t.Errorf("Location = %q, want /v1/users/1", location)
	}
}

func TestAUserIsShownAndChanged(t *testing.T) {
	api := apiWithAda(t)
	changed := answer{http.StatusOK, `{"data":` + strings.Replace(ada, `"Ada"`, `"Ada L"`, 1) + `}`}

	want(t, api.Patch("/v1/users/1", json.RawMessage(`{"name":"Ada L"}`)), changed)
	want(t, api.Get("/v1/users/1"), changed)
}

func TestADeletedUserIsGone(t *testing.T) {
	api := apiWithAda(t)

	want(t, api.Delete("/v1/users/1"), answer{status: http.StatusNoContent})
	refused(t, api.Get("/v1/users/1"), answer{http.StatusNotFound, "Nothing in users has the id 1."})
}

func TestAnInvalidUserIsRefusedWithEveryWrongField(t *testing.T) {
	res := apiWithAda(t).Post("/v1/users", json.RawMessage(`{"email":"ada"}`))

	refused(t, res, answer{http.StatusUnprocessableEntity, "The email field must be a valid email address."})
	refused(t, res, answer{http.StatusUnprocessableEntity, "The name field is required."})
}

func TestAChangeRefusesAnEmptyText(t *testing.T) {
	api := apiWithAda(t)

	for field, reason := range map[string]string{
		"email": "The email field must be a valid email address.", "name": "The name field must be at least 1 characters.",
	} {
		refused(t, api.Patch("/v1/users/1", json.RawMessage(`{"`+field+`":""}`)),
			answer{http.StatusUnprocessableEntity, reason})
	}

	want(t, api.Get("/v1/users/1"), answer{http.StatusOK, `{"data":` + ada + `}`})
}

func TestAnEmailIsUsedOnceWhateverItsCase(t *testing.T) {
	res := apiWithAda(t).Post("/v1/users", json.RawMessage(`{"email":"ADA@example.com","name":"Other"}`))

	refused(t, res, answer{http.StatusUnprocessableEntity, `{"email":["The email field is already taken."]}`})
}

func TestAWriteOnAVersionThatTheClientDidNotReadIsRefused(t *testing.T) {
	api := apiWithAda(t)
	read := api.Get("/v1/users/1").Header.Get("ETag")
	first := api.Patch("/v1/users/1", json.RawMessage(`{"name":"Ada L"}`), "If-Match", read)
	late := api.Delete("/v1/users/1", "If-Match", read)

	if first.Status != http.StatusOK || late.Status != http.StatusPreconditionFailed {
		t.Errorf("PATCH, DELETE with one ETag = %d, %d, want 200, 412", first.Status, late.Status)
	}
}

func TestAUserIsDeactivatedOnce(t *testing.T) {
	api := apiWithAda(t)

	want(t, api.Post("/v1/users/1/deactivate", nil),
		answer{http.StatusOK, `{"data":` + strings.Replace(ada, "true", "false", 1) + `}`})
	refused(t, api.Post("/v1/users/1/deactivate", nil),
		answer{http.StatusConflict, "The user is already deactivated."})
}

// answer is what the API must answer.
type answer struct {
	status int
	body   string
}

// want fails the test unless the response is the answer.
func want(t *testing.T, res *orbeltest.Response, expected answer) {
	t.Helper()

	if got := (answer{res.Status, string(res.Body)}); got != expected {
		t.Errorf("answer = %+v, want %+v", got, expected)
	}
}

// refused fails the test unless the response is a problem with the status, whose body holds that of the answer.
func refused(t *testing.T, res *orbeltest.Response, expected answer) {
	t.Helper()

	isProblem := res.Header.Get("Content-Type") == "application/problem+json"
	if !isProblem || res.Status != expected.status || !strings.Contains(string(res.Body), expected.body) {
		t.Errorf("answer = %d %s, want a problem %+v", res.Status, res.Body, expected)
	}
}

// apiWithAda is an API of its own, where Ada was created.
func apiWithAda(t *testing.T) *orbeltest.Client {
	t.Helper()

	api := orbeltest.New(t, bootstrap.API)
	api.Post("/v1/users", json.RawMessage(sent))

	return api
}
