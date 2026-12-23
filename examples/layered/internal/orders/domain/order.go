// Package domain holds the orders and their rules. It imports nothing but what computes.
package domain

import (
	"crypto/rand"
	"fmt"
)

// Status says where an order stands.
type Status string

// An order is placed, then paid or cancelled.
const (
	Placed    Status = "placed"
	Paid      Status = "paid"
	Cancelled Status = "cancelled"
)

// Line is what a customer orders of one product. The price of a unit is in cents.
type Line struct {
	Product   string
	Quantity  int
	UnitPrice int
}

// Order is an order, whose version grows at each change.
type Order struct {
	ID       string
	Customer string
	Lines    []Line
	Status   Status
	Version  int
}

// Place is a new order, in its first version.
func Place(customer string, lines []Line) Order {
	return Order{ID: newID(), Customer: customer, Lines: lines, Status: Placed, Version: 1}
}

// Total is what the customer pays, in cents.
func (o *Order) Total() int {
	total := 0
	for _, line := range o.Lines {
		total += line.Quantity * line.UnitPrice
	}

	return total
}

// Expect refuses the order with ErrStale unless it is in the version that the client saw. A nil version is any.
func (o *Order) Expect(seen *int) error {
	if seen != nil && *seen != o.Version {
		return ErrStale
	}

	return nil
}

// Pay pays the order, once, and never after it was cancelled.
func (o *Order) Pay() error {
	return o.close(Paid)
}

// Cancel cancels the order, until it is paid.
func (o *Order) Cancel() error {
	return o.close(Cancelled)
}

func (o *Order) close(status Status) error {
	if o.Status != Placed {
		return &ClosedError{Status: o.Status}
	}

	o.Status = status
	o.Version++

	return nil
}

// newID is a random UUID, of version 4 (RFC 9562).
func newID() string {
	var id [16]byte

	_, _ = rand.Read(id[:]) // It never fails: it stops the program instead.
	id[6] = id[6]&0x0f | 0x40
	id[8] = id[8]&0x3f | 0x80

	return fmt.Sprintf("%x-%x-%x-%x-%x", id[:4], id[4:6], id[6:8], id[8:10], id[10:])
}
