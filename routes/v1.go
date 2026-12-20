package routes

import (
	orbel "github.com/orbelhq/go-framework"

	"app/internal/users"
)

// V1 is version 1 of the API: every route is served under /v1. One line per route: method, path, action.
func V1(r *orbel.Router, app *orbel.App) {
	user := users.NewController(app)

	r.Get("/users", user.Index).
		Summary("List the users").
		Rules(orbel.Rules{"name": "string", "sort": "in:id,-id,name,-name"})

	r.Get("/users/{id}", user.Show).
		Summary("Show a user")

	r.Post("/users", user.Store).
		Summary("Create a user").
		Rules(orbel.Rules{"email": "required|email|unique:users", "name": "required|string|max:80"})

	r.Patch("/users/{id}", user.Update).
		Summary("Change a user").
		Rules(orbel.Rules{"email": "email|unique:users", "name": "string|max:80"})

	r.Delete("/users/{id}", user.Destroy).
		Summary("Delete a user")
}
