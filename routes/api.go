// Package routes is the contract of the API: its middlewares, and the domains that each version serves. The endpoints
// of a domain are in its interface layer, internal/users/interfaces/routes.go.
package routes

import (
	"time"

	orbel "github.com/orbelhq/go-framework"
	_ "modernc.org/sqlite" // The SQLite driver of DATABASE_URL=sqlite:...; swap it for the driver of your database.

	"app/database/seeds"
	"app/internal/users"
)

// v1 is version 1 of the API, served under /v1: the routes of each domain, one line each.
var v1 = []func(r *orbel.Router, app *orbel.App){
	users.Routes,
}

// API is the application of the configuration with every version of its routes, and the seeds of orbel db seed.
func API(cfg orbel.Config) (*orbel.App, error) {
	app, err := orbel.New(cfg)
	if err != nil {
		return nil, err
	}

	// Each client, by IP address, makes 60 requests a minute at most: 429 with Retry-After beyond.
	app.Use(app.Throttle("api", 60, time.Minute))
	app.Version(1, v1...)
	app.AddSeeds(seeds.Users)

	return app, nil
}
