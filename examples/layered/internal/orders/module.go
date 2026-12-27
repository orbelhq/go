// Package orders binds the layers of the orders: their rules are in domain, and their use cases in application.
package orders

import (
	orbel "github.com/orbelhq/go-framework/v2"

	"app/internal/orders/application"
	"app/internal/orders/domain"
	"app/internal/orders/http"
	"app/internal/orders/infrastructure"
)

// Module gives the errors of the domain a status, binds its port to its adapter, and declares its routes.
func Module(app *orbel.App) orbel.Routes {
	orders := infrastructure.NewSQLOrders(app.Storage())

	app.Problems(
		orbel.ProblemOf[*domain.ClosedError](409).WithType("", "The order is closed"),
		orbel.ProblemIs(domain.ErrNotFound, 404),
		orbel.ProblemIs(domain.ErrStale, 412).WithType("", "The order has changed"),
	)

	return http.Routes(http.UseCases{
		Place:  application.NewPlaceOrder(orders),
		Show:   application.NewShowOrder(orders),
		Pay:    application.NewPayOrder(orders),
		Cancel: application.NewCancelOrder(orders),
	})
}
