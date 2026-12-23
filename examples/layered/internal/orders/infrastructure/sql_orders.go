// Package infrastructure keeps the orders in the SQL database of the API.
package infrastructure

import (
	"context"

	"github.com/orbelhq/go-framework/v2/store"

	"app/internal/orders/domain"
)

// Order is a row of the table orders.
type Order struct {
	ID       string        `json:"id"`
	Customer string        `json:"customer"`
	Lines    []domain.Line `json:"lines"`
	Status   domain.Status `json:"status"`
	Version  int           `json:"version"`
}

// SQLOrders implements domain.Orders.
type SQLOrders struct {
	table *store.KeyedTable[Order, string]
}

// NewSQLOrders keeps the orders in the storage.
func NewSQLOrders(storage *store.Storage) *SQLOrders {
	return &SQLOrders{table: store.NewKeyedTable[Order, string](storage)}
}

// Find reads the order. An unknown id is an error of the table, which the API answers with 404.
func (s *SQLOrders) Find(ctx context.Context, id string) (domain.Order, error) {
	row, err := s.table.Find(ctx, id)

	return domain.Order(row), err
}

// Add stores a new order.
func (s *SQLOrders) Add(ctx context.Context, order domain.Order) error {
	_, err := s.table.Create(ctx, Order(order))

	return err
}

// Change applies the rule to the row that the transaction holds.
func (s *SQLOrders) Change(ctx context.Context, id string, rule func(*domain.Order) error) (domain.Order, error) {
	row, err := s.table.Change(ctx, id, func(stored *Order) error {
		return rule((*domain.Order)(stored))
	})

	return domain.Order(row), err
}
