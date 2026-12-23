// Package application holds the use cases of the orders, a type each.
package application

import (
	"context"

	"app/internal/orders/domain"
)

// PlaceOrder places an order for a customer.
type PlaceOrder struct {
	orders domain.Orders
}

// NewPlaceOrder places the orders there.
func NewPlaceOrder(orders domain.Orders) *PlaceOrder {
	return &PlaceOrder{orders: orders}
}

// Run stores the new order.
func (p *PlaceOrder) Run(ctx context.Context, customer string, lines []domain.Line) (domain.Order, error) {
	order := domain.Place(customer, lines)

	return order, p.orders.Add(ctx, order)
}
