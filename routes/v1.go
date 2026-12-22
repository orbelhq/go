package routes

import (
	orbel "github.com/orbelhq/go-framework"

	"app/internal/users"
)

// V1 is version 1 of the API: every route is served under /v1.
func V1(r *orbel.Router, app *orbel.App) {
	for _, domainRoutes := range v1Routes {
		domainRoutes(r, app)
	}
}

// v1Routes are the routes of each domain of version 1, one line per domain. The function of
// each is below.
var v1Routes = []func(r *orbel.Router, app *orbel.App){
	userRoutes,
}

// userRoutes declares the routes of the users. One line per route: method, path and handler, then its summary and
// example response; the handler gives the input and the output.
//
// They are an example, open to anyone: before you put the API online, protect those that change something with
// RequireSession(), or remove them.
func userRoutes(r *orbel.Router, app *orbel.App) {
	user := users.NewHandler(app.Storage())

	orbel.Get(r, "/users", user.List).
		Summary("List the users").
		Returns([]users.Response{users.Example})
	orbel.Get(r, "/users/{id}", user.Get).
		Summary("Show a user").
		Returns(users.Example)
	orbel.Post(r, "/users", user.Create).
		Summary("Create a user").
		Returns(users.Example)
	orbel.Patch(r, "/users/{id}", user.Update).
		Summary("Change a user").
		Returns(users.Example)
	orbel.Delete(r, "/users/{id}", user.Delete).
		Summary("Delete a user")
}
