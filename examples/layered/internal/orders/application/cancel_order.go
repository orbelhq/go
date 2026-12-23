package application

import (
	"context"

	"app/internal/orders/domain"
)

// CancelOrder cancels an order.
type CancelOrder struct {
	orders domain.Orders
}

// NewCancelOrder cancels the orders kept there.
func NewCancelOrder(orders domain.Orders) *CancelOrder {
	return &CancelOrder{orders: orders}
}

// Run cancels the order, once check accepts the version of it that is stored.
func (c *CancelOrder) Run(ctx context.Context, id string, check func(version int) error) (domain.Order, error) {
	return c.orders.Change(ctx, id, func(order *domain.Order) error {
		if err := check(order.Version); err != nil {
			return err
		}

		return order.Cancel()
	})
}
