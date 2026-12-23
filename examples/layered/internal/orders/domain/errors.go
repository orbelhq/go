package domain

import (
	"errors"
	"fmt"
)

// ErrStale tells that the order is no longer the one that the client saw.
var ErrStale = errors.New("the order has changed since you read it")

// ClosedError tells that the order was paid or cancelled: it changes no more.
type ClosedError struct {
	Status Status
}

func (e *ClosedError) Error() string {
	return fmt.Sprintf("The order is already %s.", e.Status)
}
