package bootstrap

import (
	orbel "github.com/orbelhq/go-framework/v2"

	"app/internal/orders"
)

// routes lists the module of each domain, by version, served under /v1.
func routes(app *orbel.App) {
	app.Version(1, orders.Module(app))
}
