// Package routes is the contract of the API: one file per version, v1.go, v2.go...
package routes

import (
	orbel "github.com/orbelhq/go-framework"
	_ "modernc.org/sqlite" // The SQLite driver of DB_CONNECTION=sqlite; swap it for the driver of your database.
)

// API is the application with every version of its routes.
func API() *orbel.App {
	app := orbel.New()
	app.Version(1, V1)

	return app
}
