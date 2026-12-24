// Package bootstrap declares the API: what every domain shares in app.go, and the domains of each version in routes.go.
package bootstrap

import (
	"time"

	orbel "github.com/orbelhq/go-framework/v2"
	_ "modernc.org/sqlite" // The SQLite driver of DATABASE_URL=sqlite:...; swap it for the driver of your database.

	"app/database/seeds"
)

// API declares the API: the middlewares, the first one outermost, the seeds, then the routes.
func API(app *orbel.App) {
	// Each client, by IP address, makes 60 requests a minute at most: 429 with Retry-After beyond.
	app.Use(app.Throttle(60, time.Minute))
	app.Seeds(seeds.Users)
	routes(app)
}
