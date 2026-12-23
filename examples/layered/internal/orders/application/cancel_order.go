package application

import (
	"context"
	"fmt"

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

// Run cancels the order, unless it is no longer in the version that the client saw.
func (c *CancelOrder) Run(ctx context.Context, id string, seen *int) (domain.Order, error) {
	return c.orders.Change(ctx, id, func(order *domain.Order) error {
		if err := order.Expect(seen); err != nil {
			return fmt.Errorf("cancel the order %s: %w", id, err)
		}

		return order.Cancel()
	})
}
