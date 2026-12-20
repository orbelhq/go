package routes

import (
	orbel "github.com/orbelhq/go-framework"

	"app/internal/users"
)

// userRoutes declares the routes of users in a version: userRoutes(r, app) in V1. One line per route: method, path,
// handler, then its summary, input and example response.
func userRoutes(r *orbel.Router, app *orbel.App) {
	user := users.NewHandler(app.Storage)

	r.Get("/users", user.List).
		Summary("List the users").
		Input(users.ListParams{}).
		Returns([]users.Response{users.Example})

	r.Get("/users/{id}", user.Get).
		Summary("Show a user").
		Returns(users.Example)

	r.Post("/users", user.Create).
		Summary("Create a user").
		Input(users.CreateParams{}).
		Returns(users.Example)

	r.Patch("/users/{id}", user.Update).
		Summary("Change a user").
		Input(users.UpdateParams{}).
		Returns(users.Example)

	r.Delete("/users/{id}", user.Delete).
		Summary("Delete a user")
}
