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
	Lines    []Line        `json:"lines"`
	Status   domain.Status `json:"status"`
	Version  int           `json:"version"`
}

// Line is a line of an order in the JSON of the column lines.
type Line struct {
	Product   string `json:"product"`
	Quantity  int    `json:"quantity"`
	UnitPrice int    `json:"unit_price"`
}

// newRow is the order as the table keeps it.
func newRow(order domain.Order) Order {
	lines := make([]Line, len(order.Lines))
	for i, line := range order.Lines {
		lines[i] = Line(line)
	}

	return Order{ID: order.ID, Customer: order.Customer, Lines: lines, Status: order.Status, Version: order.Version}
}

// toDomain is the order that the row keeps.
func (o Order) toDomain() domain.Order {
	lines := make([]domain.Line, len(o.Lines))
	for i, line := range o.Lines {
		lines[i] = domain.Line(line)
	}

	return domain.Order{ID: o.ID, Customer: o.Customer, Lines: lines, Status: o.Status, Version: o.Version}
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

	return row.toDomain(), err
}

// Add stores a new order.
func (s *SQLOrders) Add(ctx context.Context, order domain.Order) error {
	_, err := s.table.Create(ctx, newRow(order))

	return err
}

// Change applies the rule to the row that the transaction holds.
func (s *SQLOrders) Change(ctx context.Context, id string, rule func(*domain.Order) error) (domain.Order, error) {
	row, err := s.table.Change(ctx, id, func(stored *Order) error {
		order := stored.toDomain()
		err := rule(&order)
		*stored = newRow(order)

		return err
	})

	return row.toDomain(), err
}
