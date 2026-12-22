package interfaces_test

import (
	"net/http"
	"path/filepath"
	"testing"

	"github.com/orbelhq/go-framework/database"
	"github.com/orbelhq/go-framework/orbeltest"

	"app/routes"
)

func TestTheUsersAreStoredInTheDatabase(t *testing.T) {
	api := inDatabase(t)
	created := api.Post("/v1/users", ada).Status
	again := api.Post("/v1/users", ada).Status

	want(t, "POST, ?name=Ada total, the same POST again",
		[]any{created, listOf(api, "/v1/users?name=Ada").Meta.Total, again},
		[]any{http.StatusCreated, 1, http.StatusUnprocessableEntity})
}

// inDatabase is a client of an API that keeps its tables in a migrated SQLite database of the test.
func inDatabase(t *testing.T) *orbeltest.Client {
	t.Helper()

	url := "sqlite:" + filepath.Join(t.TempDir(), "database.sqlite")
	t.Setenv("DATABASE_URL", url)
	t.Setenv("STORAGE_DRIVER", "database")

	if _, err := database.MigrateURL(t.Context(), url, "../../../database/migrations"); err != nil {
		t.Fatal(err)
	}

	return orbeltest.New(t, routes.API)
}
