package interfaces

import orbel "github.com/orbelhq/go-framework"

// Routes declares the routes of the users: method, path and handler, then its summary and example response. The
// handler gives the input and the output.
//
// They are an example, open to anyone: before you put the API online, protect those that change something with
// RequireSession(), or remove them.
func (h *Handler) Routes(r *orbel.Router) {
	orbel.Get(r, "/users", h.List).
		Summary("List the users").
		Returns([]Response{Example})
	orbel.Get(r, "/users/{id}", h.Get).
		Summary("Show a user").
		Returns(Example)
	orbel.Post(r, "/users", h.Create).
		Summary("Create a user").
		Returns(Example)
	orbel.Patch(r, "/users/{id}", h.Update).
		Summary("Change a user").
		Returns(Example)
	orbel.Delete(r, "/users/{id}", h.Delete).
		Summary("Delete a user")
}
