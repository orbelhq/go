// Package routes declares the API: its middlewares, the domains of each version, one line each, and its seeds.
package routes

import (
	"time"

	orbel "github.com/orbelhq/go-framework/v2"
	_ "modernc.org/sqlite" // The SQLite driver of DATABASE_URL=sqlite:...; swap it for the driver of your database.

	"app/database/seeds"
	"app/internal/users"
)

// API declares the API.
func API(app *orbel.App) {
	// Each client, by IP address, makes 60 requests a minute at most: 429 with Retry-After beyond.
	app.Use(app.Throttle(60, time.Minute))
	app.Version(1, users.Routes(app))
	app.Seeds(seeds.Users)
}
