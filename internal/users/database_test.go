package users_test

import (
	"net/http"
	"path/filepath"
	"testing"

	"github.com/orbelhq/go-framework/database"
	"github.com/orbelhq/go-framework/orbeltest"

	"app/routes"
)

func TestTheUsersAreStoredInTheDatabase(t *testing.T) {
	t.Setenv("DATABASE_URL", "sqlite:"+filepath.Join(t.TempDir(), "database.sqlite"))
	t.Setenv("STORAGE_DRIVER", "database")

	app, err := routes.API()

	if err != nil {
		t.Fatal(err)
	}

	if _, err := database.Migrate(t.Context(), app.DB, app.Dialect, "../../database/migrations"); err != nil {
		t.Fatal(err)
	}

	api := orbeltest.New(t, routes.API)

	if created := api.Post("/v1/users", ada); created.Status != http.StatusCreated {
		t.Fatalf("POST /v1/users = %d; body: %s", created.Status, created.Body)
	}

	var list page

	api.Get("/v1/users?name=Ada").Decode(&list)

	if list.Meta.Total != 1 {
		t.Errorf("?name=Ada total = %d, want 1", list.Meta.Total)
	}

	if again := api.Post("/v1/users", ada); again.Status != http.StatusUnprocessableEntity {
		t.Errorf("a second POST with the same email = %d, want 422", again.Status)
	}
}
