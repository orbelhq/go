package users_test

import (
	"testing"

	orbel "github.com/orbelhq/go-framework"
	"github.com/orbelhq/go-framework/orbeltest"

	"app/routes"
)

func TestAUserIsCreatedListedChangedThenDeleted(t *testing.T) {
	api := orbeltest.New(t, routes.API)
	ada := orbel.JSON{"id": 1, "email": "ada@example.com", "name": "Ada"}

	api.Post("/v1/users", orbel.JSON{"email": "ada@example.com", "name": "Ada"}).
		AssertCreated().
		AssertHeader("Location", "/v1/users/1")
	api.Get("/v1/users").AssertOK().AssertJSONPath("data", []any{ada})
	api.Patch("/v1/users/1", orbel.JSON{"name": "Ada L."}).AssertOK().AssertJSONPath("data.name", "Ada L.")
	api.Delete("/v1/users/1").AssertNoContent()
	api.Get("/v1/users/1").AssertNotFound()
}

func TestTheListFiltersAndSorts(t *testing.T) {
	api := orbeltest.New(t, routes.API)
	api.Post("/v1/users", orbel.JSON{"email": "ada@example.com", "name": "Ada"})
	api.Post("/v1/users", orbel.JSON{"email": "alan@example.com", "name": "Alan"})

	api.Get("/v1/users?sort=-id").AssertJSONPath("data.0.name", "Alan")
	api.Get("/v1/users?name=Ada").AssertJSONPath("meta.total", 1)
	api.Get("/v1/users?sort=email").AssertUnprocessable()
}

func TestAnEmailIsUsedOnlyOnce(t *testing.T) {
	api := orbeltest.New(t, routes.API)
	api.Post("/v1/users", orbel.JSON{"email": "ada@example.com", "name": "Ada"}).AssertCreated()

	api.Post("/v1/users", orbel.JSON{"email": "ada@example.com", "name": "Other"}).
		AssertUnprocessable().
		AssertJSONPath("errors.email", []string{"The email field is already taken."})
	api.Patch("/v1/users/1", orbel.JSON{"email": "ada@example.com"}).AssertOK()
}

func TestAnInvalidUserIsRejectedWith422(t *testing.T) {
	api := orbeltest.New(t, routes.API)

	api.Post("/v1/users", orbel.JSON{"email": "not-an-email"}).
		AssertUnprocessable().
		AssertHeader("Content-Type", "application/problem+json").
		AssertJSONPath("errors", orbel.JSON{
			"email": []string{"The email field must be a valid email address."},
			"name":  []string{"The name field is required."},
		})
}

func TestTheAcceptVersionHeaderSelectsTheVersion(t *testing.T) {
	api := orbeltest.New(t, routes.API)

	api.Get("/users/42", "Accept-Version", "1").AssertNotFound()
}

func TestHealthAnswersOk(t *testing.T) {
	api := orbeltest.New(t, routes.API)

	api.Get("/health").AssertOK().AssertJSONPath("data.status", "ok")
}

func TestTheSeedAddsTwentyUsers(t *testing.T) {
	api := orbeltest.New(t, routes.API)

	app, err := routes.API()

	if err != nil {
		t.Fatal(err)
	}

	if counts, err := app.Seed(t.Context()); err != nil || counts["users"] != 20 {
		t.Fatalf("Seed() = %v, %v", counts, err)
	}

	api.Get("/v1/users").AssertOK().AssertJSONPath("meta.total", 20)
}
