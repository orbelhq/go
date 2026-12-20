package users_test

import (
	"path/filepath"
	"testing"

	orbel "github.com/orbelhq/go-framework"
	"github.com/orbelhq/go-framework/database"
	"github.com/orbelhq/go-framework/orbeltest"

	"app/routes"
)

func TestTheUsersAreStoredInTheDatabase(t *testing.T) {
	t.Setenv("DB_CONNECTION", "sqlite")
	t.Setenv("DB_DATABASE", filepath.Join(t.TempDir(), "database.sqlite"))
	t.Setenv("STORAGE_DRIVER", "database")

	app, err := routes.API()

	if err != nil {
		t.Fatal(err)
	}

	if _, err := database.Migrate(t.Context(), app.DB, app.Dialect, "../../database/migrations"); err != nil {
		t.Fatal(err)
	}

	api := orbeltest.New(t, routes.API)

	api.Post("/v1/users", orbel.JSON{"email": "ada@example.com", "name": "Ada"}).AssertCreated()
	api.Get("/v1/users?name=Ada").AssertJSONPath("meta.total", 1)
	api.Post("/v1/users", orbel.JSON{"email": "ada@example.com", "name": "Ada"}).AssertUnprocessable()
}
