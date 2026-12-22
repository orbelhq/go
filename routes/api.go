// Package routes is the contract of the API: one file per version, v1.go, v2.go..., which holds the
// routes of every domain, one function each.
package routes

import (
	"time"

	orbel "github.com/orbelhq/go-framework"
	_ "modernc.org/sqlite" // The SQLite driver of DATABASE_URL=sqlite:...; swap it for the driver of your database.

	"app/internal/users"
)

// API is the application of the configuration with every version of its routes, and the seeds of orbel db seed.
func API(cfg orbel.Config) (*orbel.App, error) {
	app, err := orbel.New(cfg)
	if err != nil {
		return nil, err
	}

	// Each client, by IP address, makes 60 requests a minute at most: 429 with Retry-After beyond.
	app.Use(app.Throttle("api", 60, time.Minute))
	app.Version(1, V1)
	app.AddSeeds(users.Seed)

	return app, nil
}
