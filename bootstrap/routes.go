package bootstrap

import (
	orbel "github.com/orbelhq/go-framework/v2"
)

// routes lists the domains of each version, served under /v1, that orbel make resource adds, then the seeds.
func routes(app *orbel.App) {
	app.Version(1)
}
