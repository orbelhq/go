// Package http answers the routes of the orders.
package http

import (
	orbel "github.com/orbelhq/go-framework/v2"

	"app/internal/orders/application"
)

// UseCases are what the routes of the orders call.
type UseCases struct {
	Place  *application.PlaceOrder
	Show   *application.ShowOrder
	Pay    *application.PayOrder
	Cancel *application.CancelOrder
}

// Handler answers the routes of the orders. An unknown id answers 404 by itself.
type Handler struct {
	orders UseCases
}

// Create places an order, and answers 201 with its location.
func (h *Handler) Create(r *orbel.Request, in PlaceParams) (orbel.Created[Response], error) {
	order, err := h.orders.Place.Run(r.Context(), in.Customer, in.lines())

	return orbel.Created[Response]{Body: NewResponse(order)}, err
}

// Show answers an order.
func (h *Handler) Show(r *orbel.Request, in OrderParams) (Response, error) {
	order, err := h.orders.Show.Run(r.Context(), in.ID)

	return NewResponse(order), err
}

// Pay pays an order, once: the second time answers 409.
func (h *Handler) Pay(r *orbel.Request, in OrderParams) (Response, error) {
	seen, err := seenVersion(r)
	if err != nil {
		return Response{}, err
	}

	order, err := h.orders.Pay.Run(r.Context(), in.ID, seen)

	return NewResponse(order), err
}

// Cancel cancels an order that is not paid.
func (h *Handler) Cancel(r *orbel.Request, in OrderParams) (Response, error) {
	seen, err := seenVersion(r)
	if err != nil {
		return Response{}, err
	}

	order, err := h.orders.Cancel.Run(r.Context(), in.ID, seen)

	return NewResponse(order), err
}

// seenVersion is the version of the order in If-Match, nil for If-Match: *, which takes any.
func seenVersion(r *orbel.Request) (*int, error) {
	version, isSent, err := orbel.IfMatchVersion[int](r)
	if err != nil || !isSent {
		return nil, err
	}

	return &version, nil
}
