package application

import (
	"context"

	"app/internal/orders/domain"
)

// ShowOrder shows an order.
type ShowOrder struct {
	orders domain.Orders
}

// NewShowOrder shows the orders kept there.
func NewShowOrder(orders domain.Orders) *ShowOrder {
	return &ShowOrder{orders: orders}
}

// Run reads the order.
func (s *ShowOrder) Run(ctx context.Context, id string) (domain.Order, error) {
	return s.orders.Find(ctx, id)
}
