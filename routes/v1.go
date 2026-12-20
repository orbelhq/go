package routes

import orbel "github.com/orbelhq/go-framework"

// V1 is version 1 of the API: every route is served under /v1. One line per domain; the routes of each domain are
// in its own file: userRoutes in routes/users.go.
func V1(r *orbel.Router, app *orbel.App) {
	userRoutes(r, app)
}
