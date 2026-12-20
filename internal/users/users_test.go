package users_test

import (
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/orbelhq/go-framework/data"
	"github.com/orbelhq/go-framework/orbeltest"
	"github.com/orbelhq/go-framework/problem"

	"app/internal/users"
	"app/routes"
)

// page is the JSON of a list of users; invalid the JSON of a 422.
type (
	page struct {
		Data []users.Response
		Meta data.Meta
	}
	invalid struct {
		Errors map[string][]string
	}
)

var ada = users.CreateParams{Email: "ada@example.com", Name: "Ada"}

func TestAUserIsCreatedListedChangedThenDeleted(t *testing.T) {
	api := orbeltest.New(t, routes.API)

	created := api.Post("/v1/users", ada)

	if created.Status != http.StatusCreated || created.Header.Get("Location") != "/v1/users/1" {
		t.Fatalf("POST /v1/users = %d, Location %q; body: %s", created.Status, created.Header.Get("Location"), created.Body)
	}

	var list page

	api.Get("/v1/users").Decode(&list)

	if want := []users.Response{{ID: 1, Email: "ada@example.com", Name: "Ada"}}; !reflect.DeepEqual(list.Data, want) {
		t.Errorf("GET /v1/users = %+v, want %+v", list.Data, want)
	}

	name := "Ada L."
	var changed struct{ Data users.Response }

	api.Patch("/v1/users/1", users.UpdateParams{Name: &name}).Decode(&changed)

	if changed.Data.Name != name || changed.Data.Email != ada.Email {
		t.Errorf("PATCH /v1/users/1 = %+v", changed.Data)
	}

	if deleted := api.Delete("/v1/users/1"); deleted.Status != http.StatusNoContent {
		t.Errorf("DELETE /v1/users/1 = %d, want 204", deleted.Status)
	}

	if missing := api.Get("/v1/users/1"); missing.Status != http.StatusNotFound {
		t.Errorf("GET of a deleted user = %d, want 404", missing.Status)
	}
}

func TestTheListFiltersAndSorts(t *testing.T) {
	api := orbeltest.New(t, routes.API)
	api.Post("/v1/users", ada)
	api.Post("/v1/users", users.CreateParams{Email: "alan@example.com", Name: "Alan"})

	var sorted, filtered page

	api.Get("/v1/users?sort=-id").Decode(&sorted)
	api.Get("/v1/users?name=Ada").Decode(&filtered)

	if len(sorted.Data) != 2 || sorted.Data[0].Name != "Alan" {
		t.Errorf("?sort=-id = %+v, want Alan first", sorted.Data)
	}

	if filtered.Meta.Total != 1 {
		t.Errorf("?name=Ada total = %d, want 1", filtered.Meta.Total)
	}

	if res := api.Get("/v1/users?sort=email"); res.Status != http.StatusUnprocessableEntity {
		t.Errorf("?sort=email = %d, want 422", res.Status)
	}
}

func TestAnEmailIsUsedOnlyOnce(t *testing.T) {
	api := orbeltest.New(t, routes.API)
	api.Post("/v1/users", ada)

	var taken invalid

	api.Post("/v1/users", users.CreateParams{Email: ada.Email, Name: "Other"}).Decode(&taken)

	if want := []string{"The email field is already taken."}; !reflect.DeepEqual(taken.Errors["email"], want) {
		t.Errorf("errors.email = %v, want %v", taken.Errors["email"], want)
	}

	if same := api.Patch("/v1/users/1", users.UpdateParams{Email: &ada.Email}); same.Status != http.StatusOK {
		t.Errorf("PATCH with its own email = %d, want 200", same.Status)
	}
}

func TestAnInvalidUserIsRejectedWith422(t *testing.T) {
	api := orbeltest.New(t, routes.API)

	res := api.Post("/v1/users", users.CreateParams{Email: "not-an-email"})

	var body invalid

	res.Decode(&body)

	want := map[string][]string{
		"email": {"The email field must be a valid email address."},
		"name":  {"The name field is required."},
	}

	if res.Status != http.StatusUnprocessableEntity || res.Header.Get("Content-Type") != "application/problem+json" ||
		!reflect.DeepEqual(body.Errors, want) {
		t.Errorf("POST of an invalid user = %d %s, errors %v", res.Status, res.Header.Get("Content-Type"), body.Errors)
	}
}

func TestTheAcceptVersionHeaderSelectsTheVersion(t *testing.T) {
	api := orbeltest.New(t, routes.API)

	var missing problem.Error

	res := api.Get("/users/42", "Accept-Version", "1")
	res.Decode(&missing)

	if res.Status != http.StatusNotFound || missing.Detail != "User 42 does not exist." {
		t.Errorf("GET /users/42 with Accept-Version: 1 = %d %q", res.Status, missing.Detail)
	}
}

func TestHealthAnswersOk(t *testing.T) {
	api := orbeltest.New(t, routes.API)

	if res := api.Get("/health"); res.Status != http.StatusOK || string(res.Body) != `{"data":{"status":"ok"}}`+"\n" {
		t.Errorf("GET /health = %d %s", res.Status, res.Body)
	}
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

	var list page

	api.Get("/v1/users").Decode(&list)

	if list.Meta.Total != 20 {
		t.Errorf("total = %d, want 20", list.Meta.Total)
	}
}

func TestALongEmailIsRejected(t *testing.T) {
	api := orbeltest.New(t, routes.API)
	long := users.CreateParams{Email: strings.Repeat("a", 250) + "@example.com", Name: "Ada"}

	var body invalid

	api.Post("/v1/users", long).Decode(&body)

	if want := []string{"The email field must be at most 254 characters."}; !reflect.DeepEqual(body.Errors["email"], want) {
		t.Errorf("errors of a long email = %v", body.Errors)
	}
}

func TestEachClientIsLimitedTo60RequestsAMinute(t *testing.T) {
	res := orbeltest.New(t, routes.API).Get("/v1/users")

	if res.Header.Get("RateLimit-Limit") != "60" || res.Header.Get("RateLimit-Remaining") != "59" {
		t.Errorf("rate limit headers = %v", res.Header)
	}
}
