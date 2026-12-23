package application

import (
	"context"
	"fmt"

	"app/internal/orders/domain"
)

// PayOrder pays an order.
type PayOrder struct {
	orders domain.Orders
}

// NewPayOrder pays the orders kept there.
func NewPayOrder(orders domain.Orders) *PayOrder {
	return &PayOrder{orders: orders}
}

// Run pays the order, unless it is no longer in the version that the client saw.
func (p *PayOrder) Run(ctx context.Context, id string, seen *int) (domain.Order, error) {
	return p.orders.Change(ctx, id, func(order *domain.Order) error {
		if err := order.Expect(seen); err != nil {
			return fmt.Errorf("pay the order %s: %w", id, err)
		}

		return order.Pay()
	})
}
