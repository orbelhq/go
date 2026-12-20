package routes

import (
	orbel "github.com/orbelhq/go-framework"

	"app/internal/users"
)

// userRoutes declares the routes of users in a version: userRoutes(r, app) in V1. One line per route: method, path,
// handler, then its summary, rules and example response.
func userRoutes(r *orbel.Router, app *orbel.App) {
	user := users.NewHandler(app)

	r.Get("/users", user.List).
		Summary("List the users").
		Rules(orbel.Rules{"name": "string", "sort": "in:id,-id,name,-name"}).
		Returns([]orbel.JSON{users.Example})

	r.Get("/users/{id}", user.Get).
		Summary("Show a user").
		Returns(users.Example)

	r.Post("/users", user.Create).
		Summary("Create a user").
		Rules(orbel.Rules{"email": "required|email|unique:users", "name": "required|string|max:80"}).
		Returns(users.Example)

	r.Patch("/users/{id}", user.Update).
		Summary("Change a user").
		Rules(orbel.Rules{"email": "email|unique:users", "name": "string|max:80"}).
		Returns(users.Example)

	r.Delete("/users/{id}", user.Delete).
		Summary("Delete a user")
}
