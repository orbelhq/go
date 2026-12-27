package users

import orbel "github.com/orbelhq/go-framework/v3"

// Routes are the routes of the users, that Orbel finds and serves under /v1.
//
// They are an example, open to anyone: before you put the API online, protect those that change something with
// RequireSession(), or remove them.
func Routes(app *orbel.App) orbel.Routes {
	handler := NewHandler(NewService(app.Storage()))

	return orbel.Routes{
		orbel.Get("/users", handler.List).Summary("List the users"),
		orbel.Post("/users", handler.Create).Summary("Create a user"),
		orbel.Get("/users/{id:int}", handler.Show).Summary("Show a user"),
		orbel.Patch("/users/{id:int}", handler.Update).Precondition().Summary("Change a user"),
		orbel.Delete("/users/{id:int}", handler.Delete).Precondition().Summary("Delete a user"),
		orbel.Post("/users/{id:int}/deactivate", handler.Deactivate).Summary("Deactivate a user"),
	}
}
