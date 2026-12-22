package interfaces_test

import (
	"reflect"
	"testing"

	"github.com/orbelhq/go-framework/orbeltest"
	"github.com/orbelhq/go-framework/store"

	"app/internal/users/application"
	"app/internal/users/interfaces"
	"app/routes"
)

// page is the JSON of a list of users, shown the JSON of one user and invalid the JSON of a 422.
type (
	page struct {
		Body []interfaces.Response `json:"data"`
		Meta store.Meta
	}
	shown struct {
		Body interfaces.Response `json:"data"`
	}
	invalid struct {
		Errors map[string][]string
	}
)

var ada = application.CreateParams{Email: "ada@example.com", Name: "Ada"}

// withAda is a client of an API where Ada was created, and the answer to its POST.
func withAda(t *testing.T) (*orbeltest.Client, *orbeltest.Response) {
	t.Helper()

	api := orbeltest.New(t, routes.API)

	return api, api.Post("/v1/users", ada)
}

// listOf is the page of users that GET path answers.
func listOf(api *orbeltest.Client, path string) page {
	var list page

	api.Get(path).Decode(&list)

	return list
}

// errorsOf are the errors by field of a 422.
func errorsOf(res *orbeltest.Response) map[string][]string {
	var body invalid

	res.Decode(&body)

	return body.Errors
}

// namesOf are the names of the users of the page, in its order.
func namesOf(list page) []string {
	names := make([]string, 0, len(list.Body))

	for _, user := range list.Body {
		names = append(names, user.Name)
	}

	return names
}

// want fails the test when what the action gave is not what it should.
func want(t *testing.T, action string, got, expected []any) {
	t.Helper()

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("%s = %v, want %v", action, got, expected)
	}
}
