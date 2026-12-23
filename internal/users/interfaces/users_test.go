package interfaces_test

import (
	"net/http"
	"strings"
	"testing"

	"app/internal/users/application"
	"app/internal/users/interfaces"
)

func TestAUserIsCreatedWithItsLocation(t *testing.T) {
	_, created := withAda(t)

	want(t, "POST /v1/users: status, Location", []any{created.Status, created.Header.Get("Location")},
		[]any{http.StatusCreated, "/v1/users/1"})
}

func TestAUserIsListedThenChanged(t *testing.T) {
	api, _ := withAda(t)
	list := listOf(api, "/v1/users")
	name := "Ada L."

	var changed shown

	api.Patch("/v1/users/1", application.UpdateParams{Name: &name}).Decode(&changed)
	want(t, "GET /v1/users, then PATCH /v1/users/1", []any{list.Body, changed.Body}, []any{
		[]interfaces.Response{{ID: 1, Email: ada.Email, Name: "Ada"}},
		interfaces.Response{ID: 1, Email: ada.Email, Name: name},
	})
}

func TestADeletedUserIsGone(t *testing.T) {
	api, _ := withAda(t)
	deleted := api.Delete("/v1/users/1").Status
	missing := api.Get("/v1/users/1").Status

	want(t, "DELETE, then GET /v1/users/1", []any{deleted, missing},
		[]any{http.StatusNoContent, http.StatusNotFound})
}

func TestAChangeToAnotherVersionThanTheClientReadIsRefused(t *testing.T) {
	api, _ := withAda(t)
	name := "Ada L."
	stale := api.Patch("/v1/users/1", application.UpdateParams{Name: &name}, "If-Match", `"stale"`).Status
	kept := listOf(api, "/v1/users")

	want(t, "PATCH with a stale If-Match, then GET", []any{stale, namesOf(kept)},
		[]any{http.StatusPreconditionFailed, []string{"Ada"}})
}

func TestTheListFiltersAndSorts(t *testing.T) {
	api, _ := withAda(t)
	api.Post("/v1/users", application.CreateParams{Email: "alan@example.com", Name: "Alan"})
	sorted := listOf(api, "/v1/users?sort=-id")
	filtered := listOf(api, "/v1/users?name=Ada")
	unknown := api.Get("/v1/users?sort=email").Status

	want(t, "?sort=-id names, ?name=Ada total, ?sort=email status",
		[]any{namesOf(sorted), filtered.Meta.Total, unknown},
		[]any{[]string{"Alan", "Ada"}, 1, http.StatusUnprocessableEntity})
}

func TestAnEmailIsUsedOnlyOnce(t *testing.T) {
	api, _ := withAda(t)
	taken := errorsOf(api.Post("/v1/users", application.CreateParams{Email: ada.Email, Name: "Other"}))
	own := api.Patch("/v1/users/1", application.UpdateParams{Email: &ada.Email}).Status

	want(t, "errors.email of a taken email, PATCH with its own email", []any{taken["email"], own},
		[]any{[]string{"The email field is already taken."}, http.StatusOK})
}

func TestAnInvalidUserIsRejectedWith422(t *testing.T) {
	api, _ := withAda(t)
	res := api.Post("/v1/users", application.CreateParams{Email: "not-an-email"})

	want(t, "POST of an invalid user", []any{res.Status, res.Header.Get("Content-Type"), errorsOf(res)}, []any{
		http.StatusUnprocessableEntity, "application/problem+json", map[string][]string{
			"email": {"The email field must be a valid email address."},
			"name":  {"The name field is required."},
		},
	})
}

func TestAnEmptyTextIsRefusedInAChange(t *testing.T) {
	api, _ := withAda(t)
	empty := ""
	res := api.Patch("/v1/users/1", application.UpdateParams{Email: &empty, Name: &empty})

	want(t, "PATCH of an empty email and name", []any{res.Status, errorsOf(res)}, []any{
		http.StatusUnprocessableEntity, map[string][]string{
			"email": {"The email field must be a valid email address."},
			"name":  {"The name field must be at least 1 characters."},
		},
	})
}

func TestALongEmailIsRejected(t *testing.T) {
	api, _ := withAda(t)
	long := application.CreateParams{Email: strings.Repeat("a", 250) + "@example.com", Name: "Ada"}

	want(t, "errors.email of a long email", []any{errorsOf(api.Post("/v1/users", long))["email"]},
		[]any{[]string{"The email field must be at most 254 characters."}})
}
