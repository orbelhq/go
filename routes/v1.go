package routes

import orbel "github.com/orbelhq/go-framework"

// V1 is version 1 of the API: every route is served under /v1.
func V1(r *orbel.Router, app *orbel.App) {
	for _, domainRoutes := range v1Routes {
		domainRoutes(r, app)
	}
}

// v1Routes are the routes of each domain of version 1, one line per domain; the routes of a domain are in its
// own file of routes/.
var v1Routes = []func(r *orbel.Router, app *orbel.App){
	userRoutes,
}
