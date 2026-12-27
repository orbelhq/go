// Package bootstrap declares the API: what the project adds to Orbel in app.go, and its domains in domains_gen.go, that
// go generate writes from the folders of internal/.
package bootstrap

import (
	"time"

	orbel "github.com/orbelhq/go-framework/v3"
	_ "modernc.org/sqlite" // The SQLite driver of DATABASE_URL=sqlite:...; swap it for the driver of your database.

	"app/database/seeds"
)

//go:generate go run github.com/orbelhq/go-framework/v3/cmd/domains ..

// configure adds what the project needs to the API: its middlewares, the first one outermost, and its seeds. Orbel
// finds the domains.
func configure(app *orbel.App) {
	// Each client, by IP address, makes 60 requests a minute at most: 429 with Retry-After beyond.
	app.Use(app.Throttle(60, time.Minute))
	app.Seeds(seeds.Users)
}
