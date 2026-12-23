package domain

import "fmt"

// ClosedError tells that the order was paid or cancelled: it changes no more.
type ClosedError struct {
	Status Status
}

func (e *ClosedError) Error() string {
	return fmt.Sprintf("The order is already %s.", e.Status)
}
