package domain

import (
	"context"
	"errors"
)

// ErrNotFound tells that no order has the id.
var ErrNotFound = errors.New("no order has this id")

// Orders is where the orders are kept: a port, which infrastructure implements.
type Orders interface {
	// Find is the order of the id, or ErrNotFound.
	Find(ctx context.Context, id string) (Order, error)
	Add(ctx context.Context, order Order) error
	// Change applies a rule to the stored order in one step, and gives what it became: of two calls at once, the second
	// reads what the first stored. It fails with ErrNotFound, or as the rule does.
	Change(ctx context.Context, id string, rule func(order *Order) error) (Order, error)
}
