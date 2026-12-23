package application

import (
	"context"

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

// Run pays the order, once check accepts the version of it that is stored.
func (p *PayOrder) Run(ctx context.Context, id string, check func(version int) error) (domain.Order, error) {
	return p.orders.Change(ctx, id, func(order *domain.Order) error {
		if err := check(order.Version); err != nil {
			return err
		}

		return order.Pay()
	})
}
