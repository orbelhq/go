package http

import orbel "github.com/orbelhq/go-framework/v2"

// Routes are the routes of the orders, for the module to declare.
//
// They are an example, open to anyone: before you put the API online, protect them with RequireSession(). Without a
// session, all the clients share the keys of Idempotency-Key: they send random ones, such as UUIDs.
func Routes(orders UseCases) orbel.Routes {
	handler := &Handler{orders: orders}

	return orbel.Routes{
		orbel.Post("/orders", handler.Create).Summary("Place an order, once per Idempotency-Key").Idempotent(),
		orbel.Get("/orders/{id:uuid}", handler.Show).Summary("Show an order"),
		orbel.Post("/orders/{id:uuid}/pay", handler.Pay).Summary("Pay an order").RequirePrecondition(),
		orbel.Post("/orders/{id:uuid}/cancel", handler.Cancel).Summary("Cancel an order").RequirePrecondition(),
	}
}
