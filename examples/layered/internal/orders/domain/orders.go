package domain

import "context"

// Orders is where the orders are kept: a port, which infrastructure implements.
type Orders interface {
	// Find is the order of the id, or an error when there is none.
	Find(ctx context.Context, id string) (Order, error)
	Add(ctx context.Context, order Order) error
	// Change applies a rule to the stored order in one step, and gives what it became: of two calls at once, the second
	// reads what the first stored. It fails as Find and the rule do.
	Change(ctx context.Context, id string, rule func(order *Order) error) (Order, error)
}
